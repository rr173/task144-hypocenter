package seismo

import (
	"math"
	"time"

	"task144-hypocenter/internal/domain"
)

// ArrivalObs is the observed phase-arrival input to the locator: a station's
// coordinates, the phase, the observed arrival epoch (Unix seconds), and the
// first-motion polarity (used only by the focal mechanism, carried through).
type ArrivalObs struct {
	StationLat  float64
	StationLon  float64
	StationCode string
	Phase       domain.PhaseName
	ArrivalEpoch float64 // unix seconds
	FirstMotion  domain.FirstMotion
	AmplitudeMM  float64
	PeriodS      float64
}

// LocateInput gathers everything the locator needs.
type LocateInput struct {
	Model       LayeredModel
	Arrivals    []ArrivalObs
	InitialLat  float64 // initial guess (from Wadati/centroid); 0 → auto
	InitialLon  float64
	InitialDepth float64
	InitialTimeEpoch float64 // initial origin-time guess; 0 → auto (Wadati)
	MaxIter     int
}

// LocateOutput is the located hypocenter plus diagnostics.
type LocateOutput struct {
	Lat        float64
	Lon        float64
	DepthKm    float64
	OriginEpoch float64
	RMS        float64
	Gap        float64
	NStations  int
	Method     domain.LocationMethod
	Residuals  []domain.StationResidual
	// Internal: per-station azimuth (for callers that need it).
	azimuths []float64
}

// initialLocation computes a centroid + Wadati-style initial guess.
//   - The epicentre starts at the mean station position weighted toward P arrivals.
//   - The origin time starts at the earliest P arrival minus a nominal short-P
//     travel time from the centroid-to-nearest-station distance at average P speed.
//   - Depth starts at a nominal 10 km (refined by Geiger).
func initialLocation(in LocateInput) (lat, lon, depth, t0 float64, ok bool) {
	if len(in.Arrivals) == 0 {
		return 0, 0, 0, 0, false
	}
	var sumLat, sumLon float64
	n := 0
	earliestP := math.Inf(1)
	for _, a := range in.Arrivals {
		sumLat += a.StationLat
		sumLon += a.StationLon
		n++
		if a.Phase == domain.PhaseP && a.ArrivalEpoch < earliestP {
			earliestP = a.ArrivalEpoch
		}
	}
	lat = sumLat / float64(n)
	lon = sumLon / float64(n)
	depth = 10.0
	if in.InitialLat != 0 || in.InitialLon != 0 {
		lat = in.InitialLat
		lon = in.InitialLon
	}
	if in.InitialDepth > 0 {
		depth = in.InitialDepth
	}
	if in.InitialTimeEpoch > 0 {
		t0 = in.InitialTimeEpoch
	} else {
		// Nominal origin = earliest P - small offset.
		t0 = earliestP - 5.0
	}
	return lat, lon, depth, t0, true
}

// wadatiOriginTime estimates origin time from S-P pairs at stations where both
// phases are picked. The Wadati relation: S-P = (Vs/(Vs-Vp)) * (S - origin) is
// linear in (S-P) vs S-arrival; the S-intercept gives origin. Here we use the
// simpler and standard form: (P - origin) = ((Vs-Vp)/Vs) * (S - P). With the
// vp/vs ratio from the model we can solve origin = P - (vp/(vs-vp?))... To keep
// it robust and deterministic we use the ratio approach and average per station.
func wadatiOriginTime(model LayeredModel, arrivals []ArrivalObs) (float64, bool) {
	byStation := map[string]ArrivalObs{}
	sByStation := map[string]ArrivalObs{}
	for _, a := range arrivals {
		if a.Phase == domain.PhaseP {
			byStation[a.StationCode] = a
		}
		if a.Phase == domain.PhaseS {
			sByStation[a.StationCode] = a
		}
	}
	vp := model.AverageVp()
	vs := model.AverageVs()
	if vp <= 0 || vs <= 0 || vs <= vp {
		return 0, false
	}
	// (P - t0) = (vp / (vs - vp)) * (S - P)  ... rearranged Wadati.
	// Actually standard Wadati: S-P = k*(P-t0), k = vs/(vs-vp). So P-t0 = (S-P)/k.
	k := vs / (vs - vp)
	var sum float64
	cnt := 0
	for code, p := range byStation {
		s, ok := sByStation[code]
		if !ok {
			continue
		}
		sp := s.ArrivalEpoch - p.ArrivalEpoch
		if sp <= 0 {
			continue
		}
		t0 := p.ArrivalEpoch - sp/k
		sum += t0
		cnt++
	}
	if cnt == 0 {
		return 0, false
	}
	return sum / float64(cnt), true
}

// Locate performs initial location, then refines with Geiger linearised least
// squares. It returns a LocationMethod of "geiger" when the refinement
// converged, otherwise "initial". The caller checks gap/station thresholds for
// whether the result qualifies as a definitive location.
func Locate(in LocateInput) LocateOutput {
	out := LocateOutput{Method: domain.LocInitial}
	lat, lon, depth, t0, ok := initialLocation(in)
	if !ok {
		return out
	}
	// Try to improve the origin-time guess with Wadati.
	if wt0, ok := wadatiOriginTime(in.Model, in.Arrivals); ok {
		t0 = wt0
	}
	out.Lat, out.Lon, out.DepthKm, out.OriginEpoch = lat, lon, depth, t0

	maxIter := in.MaxIter
	if maxIter <= 0 {
		maxIter = 20
	}
	vp := in.Model.AverageVp()
	vs := in.Model.AverageVs()
	if vp <= 0 {
		vp = 6.0
	}
	if vs <= 0 {
		vs = 3.5
	}

	prevRMS := math.Inf(1)
	for iter := 0; iter < maxIter; iter++ {
		// Build residuals + Jacobian.
		var A [4][4]float64
		var b [4]float64
		var perStation []domain.StationResidual
		var azimuths []float64
		// azimuths are station-level (one per distinct station); NStations
		// counts distinct stations, not phase arrivals.
		seenStation := map[string]bool{}
		rms := 0.0
		arrivalCount := 0
		for _, a := range in.Arrivals {
			distKm := haversineDistanceKm(lat, lon, a.StationLat, a.StationLon)
			az := azimuthDeg(a.StationLat, a.StationLon, lat, lon)
			if !seenStation[a.StationCode] {
				azimuths = append(azimuths, az)
				seenStation[a.StationCode] = true
			}
			var calcT float64
			speed := vp
			if a.Phase == domain.PhaseS {
				calcT = in.Model.TravelTimeS(depth, distKm)
				speed = vs
			} else {
				calcT = in.Model.TravelTimeP(depth, distKm)
			}
			calcArrival := t0 + calcT
			r := a.ArrivalEpoch - calcArrival
			rms += r * r
			arrivalCount++
			perStation = append(perStation, domain.StationResidual{
				Station: a.StationCode, Phase: a.Phase, Residual: r, Distance: distKm, Azimuth: az,
			})
			// Jacobian row: d(arrival)/d(lat), d(lon), d(depth), d(t0).
			// dT/d-horizontal ~ -cos(az)/speed * (deg→km factor ~111km/deg).
			// Use a small finite-difference-style analytic approximation:
			//   dT/dlat = -sin(az)*kmPerDeg/speed
			//   dT/dlon = +cos(az)*kmPerDeg/speed * cos(lat)
			//   dT/ddepth = +(1/speed) sign (deeper → longer path, positive)
			//   dT/dt0   = +1
			kmPerDeg := 111.0
			jLat := -math.Sin(az*math.Pi/180) * kmPerDeg / speed
			jLon := math.Cos(az*math.Pi/180) * kmPerDeg * math.Cos(lat*math.Pi/180) / speed
			jDepth := 1.0 / speed
			jT0 := 1.0
			w := 1.0
			// Normal equations: A = Jᵀ W J, b = Jᵀ W r. We minimise ||r - J·dm||.
			// Here r = obs - calc = -(calc - obs); we solve for dm to update m.
			row := [4]float64{jLat, jLon, jDepth, jT0}
			for i := 0; i < 4; i++ {
				for j := 0; j < 4; j++ {
					A[i][j] += w * row[i] * row[j]
				}
				b[i] += w * row[i] * r
			}
		}
		if arrivalCount == 0 {
			break
		}
		curRMS := math.Sqrt(rms / float64(arrivalCount))
		out.Residuals = perStation
		out.azimuths = azimuths
		out.RMS = curRMS
		out.NStations = len(seenStation)
		out.Gap = azimuthalGapDeg(azimuths)

		// Convergence: tiny step or no RMS improvement.
		if curRMS < 1e-6 || math.Abs(prevRMS-curRMS) < 1e-6 {
			out.Lat, out.Lon, out.DepthKm, out.OriginEpoch = lat, lon, depth, t0
			out.Method = domain.LocGeiger
			break
		}
		// Solve normal equations. If singular, stop refinement.
		dm, ok := solveNormal4(A, b)
		if !ok {
			out.Lat, out.Lon, out.DepthKm, out.OriginEpoch = lat, lon, depth, t0
			out.Method = domain.LocGeiger
			break
		}
		// Damping: scale the update to avoid overshoot on the first iterations.
		// Convert lat/lon deltas from degrees; lat in deg already (jLat units
		// were per-degree). Damp depth especially.
		scale := 0.6
		newLat := lat + dm[0]*scale
		newLon := lon + dm[1]*scale
		newDepth := depth + dm[2]*scale*0.5
		newT0 := t0 + dm[3]*scale
		// Clamp to sane ranges.
		if newLat > 90 {
			newLat = 90
		}
		if newLat < -90 {
			newLat = -90
		}
		if newLon > 180 {
			newLon -= 360
		}
		if newLon < -180 {
			newLon += 360
		}
		if newDepth < 0 {
			newDepth = 0.01
		}
		if newDepth > 700 {
			newDepth = 700
		}
		// Accept the step only if RMS does not worsen significantly.
		if curRMS <= prevRMS || iter == 0 {
			lat, lon, depth, t0 = newLat, newLon, newDepth, newT0
		}
		prevRMS = curRMS
	}
	// Final recompute of residuals/gap at the final hypocentre.
	out.Lat, out.Lon, out.DepthKm, out.OriginEpoch = lat, lon, depth, t0
	var perStation []domain.StationResidual
	var azimuths []float64
	seenStation := map[string]bool{}
	rms := 0.0
	arrivalCount := 0
	for _, a := range in.Arrivals {
		distKm := haversineDistanceKm(lat, lon, a.StationLat, a.StationLon)
		az := azimuthDeg(a.StationLat, a.StationLon, lat, lon)
		if !seenStation[a.StationCode] {
			azimuths = append(azimuths, az)
			seenStation[a.StationCode] = true
		}
		var calcT float64
		if a.Phase == domain.PhaseS {
			calcT = in.Model.TravelTimeS(depth, distKm)
		} else {
			calcT = in.Model.TravelTimeP(depth, distKm)
		}
		r := a.ArrivalEpoch - (t0 + calcT)
		rms += r * r
		arrivalCount++
		perStation = append(perStation, domain.StationResidual{
			Station: a.StationCode, Phase: a.Phase, Residual: r, Distance: distKm, Azimuth: az,
		})
	}
	if arrivalCount > 0 {
		out.RMS = math.Sqrt(rms / float64(arrivalCount))
	}
	out.Gap = azimuthalGapDeg(azimuths)
	out.Residuals = perStation
	out.NStations = len(seenStation)
	out.azimuths = azimuths
	out.Lat = roundTo(out.Lat, 4)
	out.Lon = roundTo(out.Lon, 4)
	out.DepthKm = roundTo(out.DepthKm, 2)
	out.RMS = roundTo(out.RMS, 3)
	out.Gap = roundTo(out.Gap, 1)
	return out
}

// EpochToTime converts a unix epoch to a time.Time (UTC).
func EpochToTime(epoch float64) time.Time {
	s := math.Floor(epoch)
	ns := int64((epoch - s) * 1e9)
	return time.Unix(int64(s), ns).UTC()
}

// TimeToEpoch converts a time.Time to a unix epoch (float, seconds).
func TimeToEpoch(t time.Time) float64 {
	return float64(t.Unix()) + float64(t.Nanosecond())/1e9
}
