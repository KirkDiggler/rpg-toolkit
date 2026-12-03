package session

import (
	"context"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// TablesInput is the input to Manager.Tables.
type TablesInput struct {
	// Session is the run.
	Session string
	// Member is the member asking; they must be in the run. THE HOST MUST BIND
	// Member TO THE AUTHENTICATED CALLER: it decides whose cup is visible, so
	// a Member that was not bound would show one seat another's faces.
	Member string
}

// TablesOutput is the result of Manager.Tables.
type TablesOutput struct {
	// Tables is every table of the run, in the order the site authored them.
	Tables []tableplay.View
}

// Tables reads every game table of the run, as anyone in the run sees them.
//
// Returns ErrNilInput, ErrNoMemberID, a member refusal when the asker is not
// in the run, and ErrInvalidSession for a stored table no verb could have made.
func (m *Manager) Tables(ctx context.Context, in *TablesInput) (*TablesOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("tables: %w", ErrNilInput)
	}
	release, lockErr := m.acquireSession(ctx, in.Session)
	if lockErr != nil {
		return nil, lockErr
	}
	defer release()
	if in.Member == "" {
		return nil, fmt.Errorf("tables: %w", ErrNoMemberID)
	}
	data, err := m.loadSessionData(ctx, in.Session)
	if err != nil {
		return nil, fmt.Errorf("tables: %w", err)
	}
	enc, err := m.loadWorld(ctx, data)
	if err != nil {
		return nil, fmt.Errorf("tables: %w", err)
	}
	if _, err := enc.View(&encounter.ViewInput{Member: encounter.MemberID(in.Member)}); err != nil {
		return nil, translate(err)
	}
	views := make([]tableplay.View, 0, len(data.Tables))
	for _, sitting := range data.Tables {
		view, err := tableplay.ViewFor(sitting, in.Member)
		if err != nil {
			return nil, fmt.Errorf("tables: %w: %v", ErrInvalidSession, err)
		}
		views = append(views, view)
	}
	return &TablesOutput{Tables: views}, nil
}
