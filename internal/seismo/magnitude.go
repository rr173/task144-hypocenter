package seismo

import "math"

// MagnitudeInput holds the per-station amplitude/period measurements plus the
// epicentral distances needed by the magnitude scales.
type MagnitudeInput struct {
	// Stations: code, epicentral distance km, amplitude_mm (horizontal ground
	// displacement for ML), period_s (for Ms/mb), and for mb the P-wave
	// maximum amplitude in μm (BodyAmpUm). DepthKm is the source depth (for Q).
	Stations []MagStation
	DepthKm  float64
}

// MagStation is the per-station magnitude measurement.
type MagStation struct {
	Code       string
	DistanceKm float64
	AmplitudeMM float64 // ML horizontal displacement mm
	PeriodS    float64  // Ms/mb period seconds
	BodyAmpUm  float64  // mb body-wave amplitude μm
	SurfAmpUm  float64  // Ms surface-wave amplitude μm
}

// MagResult is one magnitude estimate.
type MagResult struct {
	Type      string
	Value     float64
	NStations int
	Stddev    float64
}

// localMagnitudeML: ML = log10(A_mm) + 1.11·log10(R_km) + 0.00189·R_km − 2.09
// (Richter local magnitude). Stations with A<=0 or R<=0 are skipped.
func localMagnitudeML(in MagnitudeInput) (MagResult, bool) {
	var vals []float64
	for _, s := range in.Stations {
		if s.AmplitudeMM <= 0 || s.DistanceKm <= 0 {
			continue
		}
		ml := math.Log10(s.AmplitudeMM) +
			1.11*math.Log10(s.DistanceKm) +
			0.00189*s.DistanceKm - 2.09
		vals = append(vals, ml)
	}
	return buildResult("ML", vals)
}

// bodyWaveMagnitudeMb: mb = log10(A/T) + Q(Δ), with a simplified distance/depth
// correction Q(Δ) = 0.0 + 0.5·log10(Δ_km) (linearised). A is the body-wave
// amplitude in μm, T the period in s.
func bodyWaveMagnitudeMb(in MagnitudeInput) (MagResult, bool) {
	var vals []float64
	for _, s := range in.Stations {
		if s.BodyAmpUm <= 0 || s.PeriodS <= 0 || s.DistanceKm <= 0 {
			continue
		}
		q := 0.5 * math.Log10(s.DistanceKm)
		mb := math.Log10(s.BodyAmpUm/s.PeriodS) + q
		vals = append(vals, mb)
	}
	return buildResult("mb", vals)
}

// surfaceWaveMagnitudeMs: Ms = log10(A/T) + 1.66·log10(Δ°) + 3.3, for
// 20° ≤ Δ ≤ 160°. Δ° is the epicentral distance in degrees. A in μm, T in s.
func surfaceWaveMagnitudeMs(in MagnitudeInput) (MagResult, bool) {
	var vals []float64
	for _, s := range in.Stations {
		if s.SurfAmpUm <= 0 || s.PeriodS <= 0 {
			continue
		}
		deltaDeg := s.DistanceKm / 111.0
		if deltaDeg < 2 {
			deltaDeg = 2
		}
		if deltaDeg > 160 {
			continue // out of validity range for Ms
		}
		ms := math.Log10(s.SurfAmpUm/s.PeriodS) + 1.66*math.Log10(deltaDeg) + 3.3
		vals = append(vals, ms)
	}
	return buildResult("Ms", vals)
}

// momentMagnitudeMw: M0 = μ·S·D (μ=3.0e10 Pa, S area m², D slip m);
// Mw = (2/3)·log10(M0) − 6.07. This is a single-value estimate (not multi-
// station averaged); returns NStations=1.
func momentMagnitudeMw(faultAreaM2, slipM float64) (MagResult, bool) {
	if faultAreaM2 <= 0 || slipM <= 0 {
		return MagResult{}, false
	}
	mu := 3.0e10
	m0 := mu * faultAreaM2 * slipM
	if m0 <= 0 {
		return MagResult{}, false
	}
	mw := (2.0/3.0)*math.Log10(m0) - 6.07
	return MagResult{Type: "Mw", Value: roundTo(mw, 2), NStations: 1, Stddev: 0}, true
}

// buildResult averages the per-station values and computes the stddev.
func buildResult(typ string, vals []float64) (MagResult, bool) {
	if len(vals) == 0 {
		return MagResult{}, false
	}
	sum := 0.0
	for _, v := range vals {
		sum += v
	}
	mean := sum / float64(len(vals))
	var ssd float64
	for _, v := range vals {
		ssd += (v - mean) * (v - mean)
	}
	stddev := 0.0
	if len(vals) > 1 {
		stddev = math.Sqrt(ssd / float64(len(vals)-1))
	}
	return MagResult{
		Type:      typ,
		Value:     roundTo(mean, 2),
		NStations: len(vals),
		Stddev:    roundTo(stddev, 2),
	}, true
}

// ChoosePrimaryMagnitude applies the rule for selecting the dominant magnitude:
//   - If Mw is available and ≥ 6.0, use Mw.
//   - Else if depth ≥ 70 km and mb available, use mb.
//   - Else if Ms available and the event magnitude implied by Ms ≥ 5.5, use Ms.
//   - Else if ML available, use ML.
//   - Otherwise fall back to whatever is available in priority order Mw > Ms > mb > ML.
// Conflicts (two types qualifying differently) are flagged by the caller.
func ChoosePrimaryMagnitude(results map[string]MagResult, depthKm float64) (string, bool) {
	if mw, ok := results["Mw"]; ok && mw.NStations > 0 {
		if mw.Value >= 7.0 {
			return "Mw", true
		}
	}
	if depthKm >= 70 {
		if mb, ok := results["mb"]; ok && mb.NStations > 0 {
			return "mb", true
		}
	}
	if ms, ok := results["Ms"]; ok && ms.NStations > 0 {
		if ms.Value >= 5.5 {
			return "Ms", true
		}
	}
	if ml, ok := results["ML"]; ok && ml.NStations > 0 {
		return "ML", true
	}
	// Fallback priority.
	for _, t := range []string{"Mw", "Ms", "mb", "ML"} {
		if r, ok := results[t]; ok && r.NStations > 0 {
			return t, true
		}
	}
	return "", false
}

// ComputeMagnitudes computes every magnitude scale that has data and returns
// the map plus the chosen primary type.
func ComputeMagnitudes(in MagnitudeInput, faultAreaM2, slipM float64) (map[string]MagResult, string, bool) {
	out := map[string]MagResult{}
	if r, ok := localMagnitudeML(in); ok {
		out["ML"] = r
	}
	if r, ok := bodyWaveMagnitudeMb(in); ok {
		out["mb"] = r
	}
	if r, ok := surfaceWaveMagnitudeMs(in); ok {
		out["Ms"] = r
	}
	if r, ok := momentMagnitudeMw(faultAreaM2, slipM); ok {
		out["Mw"] = r
	}
	primary, ok := ChoosePrimaryMagnitude(out, in.DepthKm)
	return out, primary, ok
}
