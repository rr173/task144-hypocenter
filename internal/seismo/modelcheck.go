package seismo

import (
	"fmt"
	"sort"

	"task144-hypocenter/internal/domain"
)

// ValidateVelocityLayers checks the physical and ordering invariants of a
// layered model before it is persisted and later used by the locator.
func ValidateVelocityLayers(layers []domain.VelocityLayer) error {
	if len(layers) == 0 {
		return fmt.Errorf("velocity model has no layers")
	}
	lastDepth := -1.0
	for i, layer := range layers {
		if layer.TopDepthKm < 0 || layer.TopDepthKm <= lastDepth {
			return fmt.Errorf("layer %d depth must increase from zero", i)
		}
		if layer.Vp <= 0 || layer.Vs <= 0 || layer.Vp <= layer.Vs {
			return fmt.Errorf("layer %d needs vp > vs > 0", i)
		}
		lastDepth = layer.TopDepthKm
	}
	if layers[0].TopDepthKm != 0 {
		return fmt.Errorf("first layer must start at depth zero")
	}
	return nil
}

// LayerDepths returns a sorted copy useful to reports without leaking the
// mutable model slice to callers.
func LayerDepths(layers []domain.VelocityLayer) []float64 {
	out := make([]float64, len(layers))
	for i, layer := range layers {
		out[i] = layer.TopDepthKm
	}
	sort.Float64s(out)
	return out
}
