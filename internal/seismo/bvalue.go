package seismo

import "math"

// BValueResult holds the Gutenberg-Richter b-value fit.
type BValueResult struct {
	B      float64
	A      float64
	N      int
	Method string // "ml" (maximum likelihood) or "ls" (least squares)
}

// BValueMaximumLikelihood: b = log10(e) / (<M> - Mmin).
// Requires magnitudes sorted, at least minN entries, and Mmin.
func BValueMaximumLikelihood(magnitudes []float64, minN int) (BValueResult, bool) {
	if len(magnitudes) < minN || len(magnitudes) == 0 {
		return BValueResult{}, false
	}
	mmin := magnitudes[0]
	for _, m := range magnitudes {
		if m < mmin {
			mmin = m
		}
	}
	sum := 0.0
	for _, m := range magnitudes {
		sum += m
	}
	mean := sum / float64(len(magnitudes))
	denom := mean - mmin
	if denom <= 0 {
		return BValueResult{}, false
	}
	b := math.Log10(math.E) / denom
	// a from N: log10(N) = a - b*Mmin  =>  a = log10(N) + b*Mmin
	a := math.Log10(float64(len(magnitudes))) + b*mmin
	return BValueResult{
		B:      roundTo(b, 3),
		A:      roundTo(a, 3),
		N:      len(magnitudes),
		Method: "ml",
	}, true
}

// BValueLeastSquares fits log10(N>=M) = a - b*M by least squares over the
// cumulative counts at each distinct magnitude bin.
func BValueLeastSquares(magnitudes []float64, minN int) (BValueResult, bool) {
	if len(magnitudes) < minN || len(magnitudes) == 0 {
		return BValueResult{}, false
	}
	// Distinct magnitude bins (rounded to 0.1).
	counts := map[float64]int{}
	for _, m := range magnitudes {
		bin := math.Floor(m*10+0.5) / 10
		counts[bin]++
	}
	if len(counts) < 2 {
		return BValueResult{}, false
	}
	// Sort bins descending; cumulative count N(>=M).
	bins := make([]float64, 0, len(counts))
	for b := range counts {
		bins = append(bins, b)
	}
	for i := 1; i < len(bins); i++ {
		key := bins[i]
		j := i - 1
		for j >= 0 && bins[j] < key {
			bins[j+1] = bins[j]
			j--
		}
		bins[j+1] = key
	}
	type pt struct{ m, logN float64 }
	var pts []pt
	cum := 0
	for _, b := range bins {
		cum += counts[b]
		pts = append(pts, pt{m: b, logN: math.Log10(float64(cum))})
	}
	// Linear regression y = a - b*x  =>  y = a + (-b)*x.
	n := float64(len(pts))
	sx, sy, sxy, sxx := 0.0, 0.0, 0.0, 0.0
	for _, p := range pts {
		sx += p.m
		sy += p.logN
		sxy += p.m * p.logN
		sxx += p.m * p.m
	}
	denom := n*sxx - sx*sx
	if denom == 0 {
		return BValueResult{}, false
	}
	slope := (n*sxy - sx*sy) / denom
	intercept := (sy - slope*sx) / n
	b := -slope
	a := intercept
	return BValueResult{
		B:      roundTo(b, 3),
		A:      roundTo(a, 3),
		N:      len(magnitudes),
		Method: "ls",
	}, true
}

// AftershockInput describes the mainshock + candidate aftershocks.
type AftershockInput struct {
	MainshockLat float64
	MainshockLon float64
	MainshockMag float64
	MainshockEpoch float64
	WindowDays   int
	RadiusKm     float64
	MagOffset    float64 // a candidate qualifies if mag <= mainshock - MagOffset
	Candidates   []AftershockCandidate
}

// AftershockCandidate is one candidate event.
type AftershockCandidate struct {
	ID     int
	Lat    float64
	Lon    float64
	Mag    float64
	Epoch  float64
}

// AftershockResult is the identified sequence.
type AftershockResult struct {
	AftershockIDs []int
	Magnitudes    []float64
	BValue        BValueResult
	SeqType       string // mainshock_aftershock / swarm / isolated
}

// IdentifyAftershocks selects candidates inside the space-time window and
// classifies the sequence. A candidate qualifies when it lies inside the time
// window [0, WindowDays] relative to the mainshock, inside the radius, and
// its magnitude is at least MagOffset (the lower completeness threshold, used
// to keep tiny events out of the b-value fit) but not greater than the
// mainshock (which would make it a foreshock/mainshock twin, not an
// aftershock). Classification:
//   - isolated: < 3 aftershocks
//   - swarm: the largest aftershock is within 0.7 magnitude units of the
//     mainshock AND the aftershock count is high (>= 6) — i.e. no single
//     dominant mainshock.
//   - mainshock_aftershock: otherwise (a clear mainshock with smaller
//     aftershocks).
func IdentifyAftershocks(in AftershockInput, minNForB int) AftershockResult {
	var res AftershockResult
	res.SeqType = "isolated"
	if in.WindowDays <= 0 || in.RadiusKm <= 0 {
		return res
	}
	windowSecs := float64(in.WindowDays) * 86400
	for _, c := range in.Candidates {
		if c.ID == 0 {
			continue
		}
		dt := c.Epoch - in.MainshockEpoch
		if dt < 0 || dt > windowSecs {
			continue
		}
		dist := haversineDistanceKm(in.MainshockLat, in.MainshockLon, c.Lat, c.Lon)
		if dist > in.RadiusKm {
			continue
		}
		// Exclude anything at or above the mainshock magnitude (that would be a
		// twin/foreshock, not an aftershock) and anything below the completeness
		// threshold (MagOffset) which would bias the b-value fit.
		if c.Mag >= in.MainshockMag {
			continue
		}
		if in.MagOffset > 0 && c.Mag < in.MagOffset {
			continue
		}
		res.AftershockIDs = append(res.AftershockIDs, c.ID)
		res.Magnitudes = append(res.Magnitudes, c.Mag)
	}
	if len(res.AftershockIDs) < 3 {
		res.SeqType = "isolated"
		return res
	}
	// Largest aftershock magnitude.
	maxAft := res.Magnitudes[0]
	for _, m := range res.Magnitudes {
		if m > maxAft {
			maxAft = m
		}
	}
	if (in.MainshockMag-maxAft) < 0.7 && len(res.AftershockIDs) >= 6 {
		res.SeqType = "swarm"
	} else {
		res.SeqType = "mainshock_aftershock"
	}
	if br, ok := BValueMaximumLikelihood(res.Magnitudes, minNForB); ok {
		res.BValue = br
	}
	return res
}
