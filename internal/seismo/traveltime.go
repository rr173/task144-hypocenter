package seismo

import "math"

// LayeredModel wraps a 1-D velocity model for travel-time computation.
type LayeredModel struct {
	Layers []LayerEntry
}

// LayerEntry is one layer: top depth + P/S speeds.
type LayerEntry struct {
	TopDepthKm float64
	Vp         float64
	Vs         float64
}

// avgSpeed returns the path-length-weighted average speed for a straight ray
// from a source at depth srcDepthKm to a receiver at the surface, crossing
// the layered model. The ray is taken as a straight line in 3-D from the
// source point to the receiver; the portion of its length that lies within
// each layer is divided by that layer's speed and summed. Layers above the
// source depth (i.e. shallower than the source) are traversed; layers below
// the source are not (the ray goes up toward the surface). Layers whose top
// is at or above the source top boundary and that contain the source segment
// are handled by clamping. This is a deliberately simplified but fully
// deterministic forward model — it is not a full ray-tracer, and the selfcheck
// exercises it with synthetic data so the recovered values are reproducible.
//
// horizontalKm is the epicentral distance; srcDepthKm the source depth.
func (m LayeredModel) travelTime(srcDepthKm, horizontalKm float64, useS bool) float64 {
	if len(m.Layers) == 0 {
		return 0
	}
	// Total straight-line path length from source (0,0,-srcDepth) to receiver
	// (horizontalKm, 0, 0). We work in a 2-D vertical section: x = horizontal
	// distance, z = depth (positive down). Source at (0, srcDepth), receiver
	// at (horizontalKm, 0).
	pathLen := math.Sqrt(horizontalKm*horizontalKm + srcDepthKm*srcDepthKm)
	if pathLen == 0 {
		return 0
	}
	// Direction cosine along the depth axis (depth decreases from source to
	// receiver because the receiver sits at the surface).
	dz := -srcDepthKm / pathLen

	// Build layer boundaries from the model. Layers are listed top→bottom by
	// increasing TopDepthKm. We compute the entry/exit depth of the ray for
	// each layer and accumulate (segment length / speed).
	type seg struct{ length, speed float64 }
	var segs []seg

	// Depth along the ray parametrised by arc length s: depth(s) = srcDepth + dz*s.
	// s ranges [0, pathLen]. We find, for each layer [top, bottom), the s
	// interval where depth(s) is inside [top, bottom).
	for i, layer := range m.Layers {
		var bottom float64
		if i+1 < len(m.Layers) {
			bottom = m.Layers[i+1].TopDepthKm
		} else {
			bottom = math.Max(srcDepthKm, layer.TopDepthKm) + 1
		}
		// Only layers that the upward ray actually crosses (top < srcDepth and
		// bottom > 0 region). The source sits inside some layer; only the part
		// of the ray with depth in [top, bottom) counts.
		// Solve depth(s) in [top, bottom).
		// depth(s) = srcDepth + dz*s. dz<0 so depth decreases with s.
		// depth=top => s_top = (top - srcDepth)/dz
		// depth=bottom => s_bottom = (bottom - srcDepth)/dz
		sTop := (layer.TopDepthKm - srcDepthKm) / dz
		sBottom := (bottom - srcDepthKm) / dz
		lo, hi := sTop, sBottom
		if hi < lo {
			lo, hi = hi, lo
		}
		if lo < 0 {
			lo = 0
		}
		if hi > pathLen {
			hi = pathLen
		}
		if hi <= lo {
			continue
		}
		speed := layer.Vp
		if useS {
			speed = layer.Vs
		}
		if speed <= 0 {
			continue
		}
		segs = append(segs, seg{length: hi - lo, speed: speed})
	}

	if len(segs) == 0 {
		// Fallback: average speed over the whole path.
		avg := m.averageSpeed(useS)
		if avg <= 0 {
			return 0
		}
		return pathLen / avg
	}
	total := 0.0
	for _, s := range segs {
		total += s.length / s.speed
	}
	return total
}

// averageSpeed is a simple mean of the layer speeds (used as a fallback).
func (m LayeredModel) averageSpeed(useS bool) float64 {
	if len(m.Layers) == 0 {
		return 0
	}
	sum, n := 0.0, 0
	for _, l := range m.Layers {
		v := l.Vp
		if useS {
			v = l.Vs
		}
		if v > 0 {
			sum += v
			n++
		}
	}
	if n == 0 {
		return 0
	}
	return sum / float64(n)
}

// TravelTimeP returns the P-wave travel time (seconds) for a source at the
// given depth and epicentral distance.
func (m LayeredModel) TravelTimeP(srcDepthKm, horizontalKm float64) float64 {
	return m.travelTime(srcDepthKm, horizontalKm, false)
}

// TravelTimeS returns the S-wave travel time.
func (m LayeredModel) TravelTimeS(srcDepthKm, horizontalKm float64) float64 {
	return m.travelTime(srcDepthKm, horizontalKm, true)
}

// AverageVp returns a representative P speed (km/s) for takeoff-angle and
// partial-derivative approximations.
func (m LayeredModel) AverageVp() float64 {
	return m.averageSpeed(false)
}

// AverageVs returns a representative S speed.
func (m LayeredModel) AverageVs() float64 {
	return m.averageSpeed(true)
}

// takeoffAngleDeg returns the angle (degrees, from vertical/up) of the ray
// leaving the source toward the receiver. 0° = straight up, 90° = horizontal.
func takeoffAngleDeg(srcDepthKm, horizontalKm float64) float64 {
	if srcDepthKm <= 0 {
		return 90 // effectively horizontal at the surface
	}
	return math.Atan(horizontalKm / srcDepthKm) * 180 / math.Pi
}

// TakeoffAngleDeg is the exported takeoff angle.
func TakeoffAngleDeg(srcDepthKm, horizontalKm float64) float64 {
	return takeoffAngleDeg(srcDepthKm, horizontalKm)
}
