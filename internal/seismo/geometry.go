// Package seismo holds the pure geophysics computations: spherical geometry,
// layered-earth travel times, Geiger hypocenter location, magnitude scales,
// focal-mechanism grid search, Gutenberg-Richter b-value and aftershock
// windowing. Everything here is deterministic and has no side effects, so the
// selfcheck can replay it against synthetic data and assert exact outcomes.
package seismo

import "math"

// EarthRadiusKm is the mean Earth radius used for great-circle distances.
const EarthRadiusKm = 6371.0

// haversineDistanceKm returns the great-circle distance between two
// lat/lon points in degrees.
func haversineDistanceKm(lat1, lon1, lat2, lon2 float64) float64 {
	rad := math.Pi / 180.0
	la1 := lat1 * rad
	la2 := lat2 * rad
	dlat := (lat2 - lat1) * rad
	dlon := (lon2 - lon1) * rad
	h := math.Sin(dlat/2)*math.Sin(dlat/2) +
		math.Cos(la1)*math.Cos(la2)*math.Sin(dlon/2)*math.Sin(dlon/2)
	c := 2 * math.Atan2(math.Sqrt(h), math.Sqrt(1-h))
	return EarthRadiusKm * c
}

// DistanceKm is the exported epicentral distance between two points.
func DistanceKm(lat1, lon1, lat2, lon2 float64) float64 {
	return haversineDistanceKm(lat1, lon1, lat2, lon2)
}

// azimuthDeg returns the initial bearing (degrees, 0=N, clockwise) from
// point 1 (the station) to point 2 (the event), i.e. the direction in which
// the event lies as seen from the station.
func azimuthDeg(lat1, lon1, lat2, lon2 float64) float64 {
	rad := math.Pi / 180.0
	la1 := lat1 * rad
	la2 := lat2 * rad
	dlon := (lon2 - lon1) * rad
	y := math.Sin(dlon) * math.Cos(la2)
	x := math.Cos(la1)*math.Sin(la2) - math.Sin(la1)*math.Cos(la2)*math.Cos(dlon)
	az := math.Atan2(y, x) / rad
	for az < 0 {
		az += 360
	}
	return az
}

// AzimuthDeg is the exported station→event bearing.
func AzimuthDeg(lat1, lon1, lat2, lon2 float64) float64 {
	return azimuthDeg(lat1, lon1, lat2, lon2)
}

// angularDistanceDeg returns the epicentral distance in degrees.
func angularDistanceDeg(lat1, lon1, lat2, lon2 float64) float64 {
	rad := math.Pi / 180.0
	la1 := lat1 * rad
	la2 := lat2 * rad
	dlat := (lat2 - lat1) * rad
	dlon := (lon2 - lon1) * rad
	a := math.Sin(dlat/2)*math.Sin(dlat/2) +
		math.Cos(la1)*math.Cos(la2)*math.Sin(dlon/2)*math.Sin(dlon/2)
	return 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a)) / (rad * 2)
}

// AngularDistanceDeg is the exported epicentral distance in degrees.
func AngularDistanceDeg(lat1, lon1, lat2, lon2 float64) float64 {
	return angularDistanceDeg(lat1, lon1, lat2, lon2)
}

// azimuthalGapDeg returns the largest angular gap between successive station
// azimuths (sorted, with wraparound). An empty or single-station set yields
// 360 (maximally unconstrained).
func azimuthalGapDeg(azimuths []float64) float64 {
	if len(azimuths) == 0 {
		return 360
	}
	if len(azimuths) == 1 {
		return 360
	}
	sorted := append([]float64(nil), azimuths...)
	// Simple insertion sort: station counts are small (tens at most).
	for i := 1; i < len(sorted); i++ {
		key := sorted[i]
		j := i - 1
		for j >= 0 && sorted[j] > key {
			sorted[j+1] = sorted[j]
			j--
		}
		sorted[j+1] = key
	}
	maxGap := 0.0
	for i := 0; i < len(sorted); i++ {
		next := sorted[(i+1)%len(sorted)]
		gap := next - sorted[i]
		if i == len(sorted)-1 {
			gap = (sorted[0] + 360) - sorted[i]
		}
		if gap > maxGap {
			maxGap = gap
		}
	}
	return maxGap
}

// AzimuthalGapDeg is the exported gap.
func AzimuthalGapDeg(azimuths []float64) float64 {
	return azimuthalGapDeg(azimuths)
}

// roundTo rounds to the given number of decimals (half away from zero),
// used for presenting magnitudes and residuals.
func roundTo(v float64, decimals int) float64 {
	pow := math.Pow(10, float64(decimals))
	return math.Round(v*pow) / pow
}

// RoundTo is the exported rounding helper.
func RoundTo(v float64, decimals int) float64 {
	return roundTo(v, decimals)
}
