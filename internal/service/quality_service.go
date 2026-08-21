package service

import (
	"context"
	"fmt"
	"math"

	"task144-hypocenter/internal/domain"
	"task144-hypocenter/internal/seismo"
)

// AssessEventQuality evaluates the currently persisted location residuals and
// station availability, then saves the evidence used by rapid-report policy.
func (s *Services) AssessEventQuality(ctx context.Context, eventID int) (domain.EventQuality, error) {
	s.mu.forEvent(eventID).Lock()
	defer s.mu.forEvent(eventID).Unlock()
	var result domain.EventQuality
	err := s.st.InTx(func(tx *sqlTx) error {
		location, err := s.st.GetLocation(tx, eventID)
		if err != nil {
			return fmt.Errorf("%w: locate event before quality assessment", domain.ErrInvalid)
		}
		stations, err := s.st.AllStationsTx(tx)
		if err != nil {
			return err
		}
		byStation := map[string][]float64{}
		for _, residual := range location.Residuals {
			byStation[residual.Station] = append(byStation[residual.Station], math.Abs(residual.Residual))
		}
		coverage := seismo.CoverageScore(location.Gap)
		items := make([]domain.StationQuality, 0, len(stations))
		for code, station := range stations {
			residuals := byStation[code]
			mean := 0.0
			for _, residual := range residuals {
				mean += residual
			}
			if len(residuals) > 0 {
				mean /= float64(len(residuals))
			}
			residualScore := seismo.ResidualScore(mean)
			pickScore := seismo.ClampScore(float64(len(residuals)) * 50)
			weighted := seismo.WeightedQuality(residualScore, pickScore, coverage)
			stability := seismo.StabilityScore(residuals)
			medianScore := seismo.ResidualScore(seismo.Median(residuals))
			health := seismo.ClampScore(0.75*weighted + 0.15*stability + 0.10*medianScore)
			band := seismo.QualityBandFor(health, station.Online)
			items = append(items, domain.StationQuality{EventID: eventID, StationCode: code, PickCount: len(residuals), MeanResidual: mean, CoverageScore: coverage, HealthScore: health, Band: band, Reason: seismo.QualityReason(station.Online, len(residuals), mean, coverage), AssessedAt: s.clk.Now().Format("2006-01-02T15:04:05Z07:00")})
		}
		if err := s.st.ReplaceStationQuality(tx, eventID, items); err != nil {
			return err
		}
		result = aggregateEventQuality(eventID, coverage, items)
		return nil
	})
	return result, err
}

// GetEventQuality returns a saved assessment; it deliberately does not
// recompute so historical reports use the same evidence seen by an operator.
func (s *Services) GetEventQuality(ctx context.Context, eventID int) (domain.EventQuality, error) {
	var items []domain.StationQuality
	var location domain.LocationResult
	err := s.st.InTx(func(tx *sqlTx) error {
		var err error
		location, err = s.st.GetLocation(tx, eventID)
		if err != nil {
			return err
		}
		items, err = s.st.ListStationQuality(tx, eventID)
		return err
	})
	if err != nil {
		return domain.EventQuality{}, err
	}
	if len(items) == 0 {
		return domain.EventQuality{}, domain.ErrNotFound
	}
	return aggregateEventQuality(eventID, seismo.CoverageScore(location.Gap), items), nil
}

func aggregateEventQuality(eventID int, coverage float64, items []domain.StationQuality) domain.EventQuality {
	result := domain.EventQuality{EventID: eventID, CoverageScore: coverage, StationCount: len(items), Stations: items, Reasons: []string{}}
	for _, item := range items {
		result.Score += item.HealthScore
		if seismo.IsUsable(item.Band) {
			result.UsableCount++
		}
	}
	if len(items) > 0 {
		result.Score = seismo.ClampScore(result.Score / float64(len(items)))
		result.AssessedAt = items[0].AssessedAt
	}
	result.Band = seismo.QualityBandFor(result.Score, result.UsableCount > 0)
	_, policyReasons := CanAutoBulletin(result)
	result.Reasons = append(result.Reasons, policyReasons...)
	if result.Band == domain.QualityDegraded {
		result.Reasons = append(result.Reasons, "aggregate station timing quality is degraded")
	}
	return result
}
