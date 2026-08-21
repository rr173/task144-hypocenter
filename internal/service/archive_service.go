package service

import (
	"context"
	"fmt"

	"task144-hypocenter/internal/domain"
)

// ArchiveEvent removes a finalized event from active catalog operations while
// preserving its prior lifecycle state for a later, auditable restore.
func (s *Services) ArchiveEvent(ctx context.Context, eventID int, reason string) (domain.ArchiveRecord, error) {
	if reason == "" {
		return domain.ArchiveRecord{}, fmt.Errorf("%w: archive reason required", domain.ErrInvalid)
	}
	s.mu.forEvent(eventID).Lock()
	defer s.mu.forEvent(eventID).Unlock()
	var record domain.ArchiveRecord
	err := s.st.InTx(func(tx *sqlTx) error {
		event, err := s.st.GetEvent(tx, eventID)
		if err != nil {
			return err
		}
		if event.Status == domain.EventArchived {
			return domain.ErrConflict
		}
		if event.Status != domain.EventFinalized {
			return fmt.Errorf("%w: only finalized events may be archived", domain.ErrInvalid)
		}
		record = domain.ArchiveRecord{EventID: eventID, PriorStatus: event.Status, Reason: reason, ArchivedAt: s.clk.Now().Format("2006-01-02T15:04:05Z07:00")}
		if err := s.st.SaveArchive(tx, record); err != nil {
			return err
		}
		return s.st.SetEventStatus(tx, eventID, domain.EventArchived)
	})
	return record, err
}

// RestoreEvent restores exactly the status captured when the event was
// archived, instead of guessing a lifecycle state from derived artifacts.
func (s *Services) RestoreEvent(ctx context.Context, eventID int) (domain.SeismicEvent, error) {
	s.mu.forEvent(eventID).Lock()
	defer s.mu.forEvent(eventID).Unlock()
	var event domain.SeismicEvent
	err := s.st.InTx(func(tx *sqlTx) error {
		current, err := s.st.GetEvent(tx, eventID)
		if err != nil {
			return err
		}
		if current.Status != domain.EventArchived {
			return fmt.Errorf("%w: event is not archived", domain.ErrConflict)
		}
		record, err := s.st.GetArchive(tx, eventID)
		if err != nil {
			return err
		}
		if err := s.st.SetEventStatus(tx, eventID, record.PriorStatus); err != nil {
			return err
		}
		if err := s.st.MarkArchiveRestored(tx, eventID, s.clk.Now().Format("2006-01-02T15:04:05Z07:00")); err != nil {
			return err
		}
		event, err = s.st.GetEvent(tx, eventID)
		return err
	})
	return event, err
}

// GetArchive returns archive provenance for report consumers.
func (s *Services) GetArchive(ctx context.Context, eventID int) (domain.ArchiveRecord, error) {
	var record domain.ArchiveRecord
	err := s.st.InTx(func(tx *sqlTx) error {
		var err error
		record, err = s.st.GetArchive(tx, eventID)
		return err
	})
	return record, err
}
