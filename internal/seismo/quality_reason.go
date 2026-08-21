package seismo

import "fmt"

// QualityReason turns the numerical assessment into a compact explanation
// suitable for persisted audit records and API clients.
func QualityReason(online bool, picks int, residual, coverage float64) string {
	if !online {
		return "station is marked offline"
	}
	if picks == 0 {
		return "no phase picks contributed to the location"
	}
	if residual > 1.0 {
		return fmt.Sprintf("mean timing residual %.2fs exceeds rapid-location tolerance", residual)
	}
	if coverage < 50 {
		return fmt.Sprintf("network azimuth coverage score %.1f is limited", coverage)
	}
	return fmt.Sprintf("%d picks with mean timing residual %.2fs", picks, residual)
}
