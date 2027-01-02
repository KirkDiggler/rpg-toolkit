package session_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// cutting_words_window_test.go is Cutting Words through the session
// (rpg-toolkit#3316): a College of Lore bard the skeleton swings at is asked,
// after its d20 and before its outcome, whether to subtract her Bardic
// Inspiration die. Resolution asks with the face only (Ask.FaceOnly: the d20
// as rolled, never the total); the session must open that window for her
// player, route it to her, and never hand a client the pause's frozen state,
// which carries the skeleton's pending total.

// loreBard is the casting bard holding Cutting Words, as the college's
// level-3 row gives it, with her turn's reaction.
func loreBard(id string) *character.Data {
	bard := castingBard(id)
	bard.Statuses = append(bard.Statuses, session.GivenStatusesForTest(classes.StatusRef{ID: "cutting_words"})...)
	bard.ActionEconomy = &character.ActionEconomyData{ActionsRemaining: 1, BonusActionsRemaining: 1, ReactionsRemaining: 1}
	return bard
}

// cutScene is the bard's fight with the skeleton one cell off, driven to
// swing at her when she ends her turn: it stops on the bard's window.
func (s *CastSuite) cutScene() {
	s.T().Helper()
	// 15 is the skeleton's d20; 4 the bard's die if she cuts; then damage.
	s.scene(loreBard("bard"), 1, 15, 4, 5, 5, 5)
	var err error
	s.mgr, err = newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(s.stream), Seats: s.seats,
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: s.dice,
		TurnDriver: reachlessAttacker{}, Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters})
	s.Require().NoError(err)
	_, err = s.mgr.EndTurn(context.Background(), &session.EndTurnInput{Session: "sess", Member: "bard", DeclarationID: currentEndTurnID(s.T(), s.mgr, "sess", "bard")})
	s.Require().NoError(err)
}

// cutRow is the bard's one react declaration.
func (s *CastSuite) cutRow() session.Declaration {
	s.T().Helper()
	offered, err := s.mgr.Afford(context.Background(), &session.AffordInput{Session: "sess", Member: "bard"})
	s.Require().NoError(err)
	row := declarationsByVerb(offered.Declarations)[session.VerbReact]
	s.Require().NotEmpty(row.ID, "the bard is asked")
	return row
}

// TestCuttingWordsOpensAFaceOnlyWindowForTheBard: the skeleton's swing stops
// on the bard's window. It is hers (her React row, Cutting Words named by the
// held status), it shows the d20's face and no total, and nothing a client
// reads carries the pause's frozen state.
func (s *CastSuite) TestCuttingWordsOpensAFaceOnlyWindowForTheBard() {
	s.cutScene()
	row := s.cutRow()
	s.Equal("Cutting Words", row.Reaction.Name)

	// The stored window is resolution's face-only ask, frozen state and all.
	windows := s.sessions.byID["sess"].Windows.Windows
	s.Require().Len(windows, 1)
	s.Equal("bard", string(windows[0].Audience), "routed to the bard")
	var stored struct {
		Pause struct {
			Frozen []byte `json:"frozen"`
			Ask    struct {
				FaceOnly bool `json:"face_only"`
				Total    int  `json:"total"`
			} `json:"ask"`
		} `json:"pause"`
	}
	s.Require().NoError(json.Unmarshal(windows[0].Payload, &stored))
	s.True(stored.Pause.Ask.FaceOnly, "precondition: resolution asked with the face only")
	s.Zero(stored.Pause.Ask.Total)
	s.Require().NotEmpty(stored.Pause.Frozen)

	// What the bard's player is told: one roll window, hers, the face alone.
	var windowsTold int
	for _, act := range s.stream.published {
		if act.Recipient != "bard" {
			continue
		}
		raw, err := json.Marshal(act)
		s.Require().NoError(err)
		if !strings.Contains(string(raw), `"roll_window_opened"`) {
			continue
		}
		windowsTold++
		var told struct {
			Body struct {
				RollWindow struct {
					Audience struct{ ID string }
					Roll     struct {
						Dice      []int
						Total     int
						Modifiers []json.RawMessage
					}
				}
			}
		}
		s.Require().NoError(json.Unmarshal(raw, &told))
		s.Equal("bard", told.Body.RollWindow.Audience.ID)
		s.Equal([]int{15}, told.Body.RollWindow.Roll.Dice, "the d20's face")
		s.Zero(told.Body.RollWindow.Roll.Total, "never the total")
		s.Empty(told.Body.RollWindow.Roll.Modifiers, "nor what makes it")
	}
	s.Equal(1, windowsTold, "the bard is told her own window, and no other")

	// Pause.Frozen reaches no client: not in a published act to anyone, not
	// in the bard's acts read back, not in her offers.
	frozen := base64.StdEncoding.EncodeToString(stored.Pause.Frozen)
	reads := []any{s.stream.published, s.cutRow()}
	acts, err := s.mgr.Acts(context.Background(), &session.ActsInput{Session: "sess", Member: "bard"})
	s.Require().NoError(err)
	reads = append(reads, acts)
	for _, read := range reads {
		raw, err := json.Marshal(read)
		s.Require().NoError(err)
		s.NotContains(string(raw), frozen, "the frozen state reaches no client")
		s.NotContains(string(raw), string(stored.Pause.Frozen), "in any form")
		s.NotContains(string(raw), `"frozen"`)
	}
}

// TestTakingCuttingWordsSpendsHerReactionAndAUse: the take spends her
// reaction and one Bardic Inspiration use, and the swing goes on.
func (s *CastSuite) TestTakingCuttingWordsSpendsHerReactionAndAUse() {
	s.cutScene()
	uses := s.characters.byID["bard"].Resources[resources.Inspiration].Current
	_, err := s.mgr.React(context.Background(), &session.ReactInput{
		Session: "sess", Member: "bard", DeclarationID: s.cutRow().ID, Answer: session.Take(""),
	})
	s.Require().NoError(err)
	s.Equal(uses-1, s.characters.byID["bard"].Resources[resources.Inspiration].Current, "one use spent")
	s.Empty(s.sessions.byID["sess"].Windows.Windows, "the window is closed")
	s.Len(s.flareBeats(swung...), 1, "the swing is told once, after her answer")
}
