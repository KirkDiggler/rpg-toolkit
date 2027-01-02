// Copyright (C) 2027 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// giving_only_test.go: a giving can say who receives it (call 27a x1,
// rpg-project#1949 comment 8298218986; the rulebook's part rpg-toolkit#3330).
// The first condition is "only the giver's allies": the giver's stance
// toward each recipient, Allied yes, Neutral or Hostile no, and a side not
// known no answer, so that recipient is left out. The giver always
// receives. Song of Rest gives only to hearers on the singer's side.

const (
	watchCamp       encounter.FactionID = "watch"
	friendsCamp     encounter.FactionID = "friends"
	earshotGuardID                      = "guard-1"
	earshotGoblinID                     = "goblin-1"
)

// camp is the rest's encounter, as a host lends it: every character id a
// player of the party, the guard of the watch (neutral to the party), a
// friend of the friends (allied to the party), every other monster id of
// the monsters' side (hostile to the party). Nobody is placed apart: the
// song's hearers are the stand-in voices', never this encounter's.
func (s *SongOfRestTestSuite) camp(players []string, npcs map[string]encounter.FactionID) LiveWorld {
	var members []encounter.MemberInput
	x := 1.0
	for _, id := range players {
		members = append(members, encounter.MemberInput{ID: encounter.MemberID(id), Kind: encounter.KindPlayer,
			Position: spatial.Position{X: x, Y: 1}})
		x++
	}
	for id, faction := range npcs {
		members = append(members, encounter.MemberInput{ID: encounter.MemberID(id), Kind: encounter.KindMonster,
			Faction: faction, Position: spatial.Position{X: x, Y: 2}})
		x++
	}
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas: hexCanvas(), Regions: []encounter.RegionInput{rectRegion("room-1", 0, 20, 4)},
			Factions: []encounter.FactionInput{{ID: watchCamp}, {ID: friendsCamp}},
			Dispositions: []encounter.DispositionInput{
				{Between: [2]encounter.FactionID{watchCamp, encounter.FactionParty}, Stance: encounter.StanceNeutral},
				{Between: [2]encounter.FactionID{friendsCamp, encounter.FactionParty}, Stance: encounter.StanceAllied},
			},
		},
		Members: members,
		Endings: []encounter.EndingInput{{Key: "done", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{},
			Sheets: standStillSheets{},
			Actors: encounter.Actors{Striker: noAttacksExpected{}, Mover: encounter.RefusingMover{}, Announcer: quietAnnouncer{}},
		},
	})
	s.Require().NoError(err)
	return enc
}

// earshot is the song's scene: the singer, her ally, a neutral guard and
// a hostile goblin all hear her; the ally, guard and goblin are handed in.
func (s *SongOfRestTestSuite) earshot() (*voices, []Participant) {
	heard := &voices{hearers: map[string][]string{
		singingBardID: {singingBardID, shortResterID, earshotGuardID, earshotGoblinID},
	}}
	others := []Participant{
		{Character: (&ShortRestTestSuite{}).rester()},
		{Monster: monsters.NewSkeleton(earshotGuardID).ToData()},
		{Monster: monsters.NewGoblin(earshotGoblinID).ToData()},
	}
	return heard, others
}

// theCamp is earshot's encounter: the guard of the watch, the goblin of the
// monsters.
func (s *SongOfRestTestSuite) theCamp() LiveWorld {
	return s.camp([]string{singingBardID, shortResterID},
		map[string]encounter.FactionID{earshotGuardID: watchCamp, earshotGoblinID: ""})
}

// unaffectedBy is every recipient out says a giving of id left out, with
// why, by recipient.
func unaffectedBy(out []UnaffectedRecipient, id string) map[string]string {
	got := map[string]string{}
	for _, u := range out {
		if u.Status == id {
			got[u.RecipientID] = u.Why
		}
	}
	return got
}

// monsterHolds is whether a dirty monster sheet of out's with id holds
// the song.
func monsterHolds(dirty []*monster.Data, id string) bool {
	for _, m := range dirty {
		if m.ID != id {
			continue
		}
		for _, st := range m.Statuses {
			if st.ID == status.RestSongID {
				return true
			}
		}
	}
	return false
}

// Door: ShortRest, lent the encounter. The bard sings with her ally, a
// neutral guard and a hostile goblin in earshot: she and her ally hold the
// song; the guard and the goblin hold nothing, nothing is told of them, no
// count is begun for them, and each is reported left out and why. Her own
// pay is unchanged (her hit die, CON, her song's die) and so is her ally's
// hour. Catches: a song given to everyone who hears (the guard of
// rpg-toolkit#3211's review 6587444357, I2); a neutral counted a friend.
func (s *SongOfRestTestSuite) TestASongReachesOnlyTheSingersSide() {
	heard, others := s.earshot()
	out, err := ShortRest(s.ctx, &ShortRestInput{
		Game: rulebookGame(), Character: s.bard(), HitDice: 1,
		Roller: &sequenceRoller{pair: []int{5, 4}}, Voices: heard, Others: others, Live: s.theCamp(),
	})
	s.Require().NoError(err)
	s.Equal([]string{singingBardID, shortResterID}, songGivenTo(out), "told: the singer and her ally, nobody else")
	s.False(monsterHolds(out.DirtyMonsters, earshotGuardID), "the neutral guard holds no song")
	s.False(monsterHolds(out.DirtyMonsters, earshotGoblinID), "the hostile goblin holds no song")
	s.Equal([]string{shortResterID}, begun(out.StatusRoundCountChanges), "an hour begun for the ally alone")
	s.Equal(map[string]string{earshotGuardID: "not on the giver's side", earshotGoblinID: "not on the giver's side"},
		unaffectedBy(out.Unaffected, status.RestSongID), "each left out, and why")
	for _, u := range out.Unaffected {
		s.Equal(singingBardID, u.GiverID, "the singer gave it")
	}
	s.Equal([]string{singingBardID}, songLines(out), "her own song paid on her roll")
	s.Equal(5+2+4, out.Result.Healing.Total, "the hit die, CON, and the song's die")
	s.Contains(out.StatusRoundCountChanges, StatusRoundCountChange{
		Member: shortResterID, ApplicationID: "song_of_rest", CountName: "song of rest", Rounds: 600,
	}, "the ally's hour, as before")
}

// Door: ShortRest, lent the encounter. A friendly NPC (the friends allied
// to the party) is on the singer's side and holds the song, a monster sheet
// like the guard's.
func (s *SongOfRestTestSuite) TestAFriendlyNPCHoldsTheSong() {
	heard, others := s.earshot()
	live := s.camp([]string{singingBardID, shortResterID},
		map[string]encounter.FactionID{earshotGuardID: friendsCamp, earshotGoblinID: ""})
	out, err := ShortRest(s.ctx, &ShortRestInput{
		Game: rulebookGame(), Character: s.bard(), HitDice: 1,
		Roller: &sequenceRoller{pair: []int{5, 4}}, Voices: heard, Others: others, Live: live,
	})
	s.Require().NoError(err)
	s.Equal([]string{singingBardID, shortResterID, earshotGuardID}, songGivenTo(out))
	s.True(monsterHolds(out.DirtyMonsters, earshotGuardID), "the friend holds the song")
}

// Door: ShortRest, lent nothing (and lent a typed nil, which is nothing:
// [lentOrNone]). Where sides are not known only the singer holds the song:
// the ally, the guard and the goblin are each left out, side not known,
// and nothing is told of them. Her own pay is unchanged.
func (s *SongOfRestTestSuite) TestWhereSidesAreNotKnownOnlyTheSingerHoldsTheSong() {
	for name, live := range map[string]LiveWorld{
		"nothing lent": nil,
		"a typed nil":  (*encounter.Encounter)(nil),
		"not a member": s.camp([]string{singingBardID}, nil),
	} {
		s.Run(name, func() {
			heard, others := s.earshot()
			out, err := ShortRest(s.ctx, &ShortRestInput{
				Game: rulebookGame(), Character: s.bard(), HitDice: 1,
				Roller: &sequenceRoller{pair: []int{5, 4}}, Voices: heard, Others: others, Live: live,
			})
			s.Require().NoError(err)
			s.Equal([]string{singingBardID}, songGivenTo(out), "the singer alone")
			s.Empty(out.DirtyCharacters, "the ally holds nothing")
			s.Empty(out.DirtyMonsters, "nor the guard, nor the goblin")
			s.Empty(begun(out.StatusRoundCountChanges), "no hour begun")
			why := "its side toward the giver is not known"
			s.Equal(map[string]string{shortResterID: why, earshotGuardID: why, earshotGoblinID: why},
				unaffectedBy(out.Unaffected, status.RestSongID))
			s.Equal([]string{singingBardID}, songLines(out))
			s.Equal(5+2+4, out.Result.Healing.Total)
		})
	}
}

// hearersHumShape gives, at its holder's short rest, to every hearer,
// with no condition.
const hearersHumShape = `{"hearers_hum": {"title": "Hearers Hum", "again": "ignore", "effects": [
  {"on": ["short_rest"], "do": [{"kind": "apply", "status": "hummed", "to": "hearers"}]}]},
 "hummed": {"title": "Hummed", "again": "ignore", "effects": []}}`

// Door: ShortRest, lent nothing. A giving with no condition goes to
// everyone its part names, whatever their side, as before: nobody is left
// out.
func (s *SongOfRestTestSuite) TestAGivingWithNoConditionGoesToEveryoneItNames() {
	shapes := map[string]json.RawMessage{}
	s.Require().NoError(json.Unmarshal([]byte(hearersHumShape), &shapes))
	game, err := shapesGame(shapes, nil)
	s.Require().NoError(err)
	hummer := s.bard()
	hummer.Statuses = []status.Data{{ID: "hearers_hum"}}
	heard, others := s.earshot()
	out, err := ShortRest(s.ctx, &ShortRestInput{Game: game, Character: hummer, Voices: heard, Others: others})
	s.Require().NoError(err)
	var got []string
	for _, g := range out.Given {
		if g.Ref != nil && g.Ref.ID == "hummed" {
			got = append(got, g.RecipientID)
		}
	}
	s.Equal([]string{singingBardID, shortResterID, earshotGuardID, earshotGoblinID}, got)
	s.Empty(out.Unaffected)
}

// TestEveryOnlyFactHasAnAnswer pins fail closed: every recipient fact the
// rulebook lets a giving's condition name ([status.OnlyFacts]) is one
// resolution answers ([onlyAnswers]). A fact the rulebook adds with no
// answer fails here, before a giving naming it is refused at run time.
func TestEveryOnlyFactHasAnAnswer(t *testing.T) {
	for fact := range status.OnlyFacts() {
		if _, ok := onlyAnswers[fact]; !ok {
			t.Errorf("status.OnlyFacts names %q and resolution has no answer for it", fact)
		}
	}
}

// TestAConditionResolutionCannotAnswerIsRefusedInWords pins the run-time
// half: a giving whose condition names a fact resolution has no answer for
// (built here past the rulebook's Decode, which refuses it there) is
// refused in words, and nobody receives it.
func TestAConditionResolutionCannotAnswerIsRefusedInWords(t *testing.T) {
	c := &courier{}
	step := status.Apply{Status: "song", To: "hearers", Only: generic.When{"recipient_type": {"undead"}}}
	whom, err := c.recipients(context.Background(), sourced{Holder: "bard", Status: "singer"}, step,
		map[string][]string{"hearers": {"bard", "ally"}})
	if err == nil {
		t.Fatalf("a condition with no answer gave to %v", whom)
	}
	for _, want := range []string{"bard's singer", `"recipient_type"`, "resolution has no answer"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("refusal %q lacks %q", err, want)
		}
	}
}

// TestLentOrNoneTurnsATypedNilIntoNothing pins the guard (review
// 6587590768): a typed nil encounter is no world lent, never a world whose
// every read dereferences nil.
func TestLentOrNoneTurnsATypedNilIntoNothing(t *testing.T) {
	if got := lentOrNone((*encounter.Encounter)(nil)); got != nil {
		t.Fatalf("a typed nil was lent as %#v", got)
	}
	live := &encounter.Encounter{}
	if got := lentOrNone(live); got != LiveWorld(live) {
		t.Fatalf("a lent encounter came back as %#v", got)
	}
}

// TestEveryGivingExpandsThroughItsCondition guards the one expansion site:
// a status's giving ([status.Apply]) becomes ids only through
// [courier.recipients], which judges its condition ([status.Apply.Only])
// per recipient before anyone is given anything. In resolution's own code:
//   - resolveTo is called only from functions that handle no giving, or
//     from recipients;
//   - an Apply resolution rebuilds never takes its To from another
//     giving's To (it would drop the condition with a part still named);
//   - Only is never written: the filled step's map is the rulebook's own.
func TestEveryGivingExpandsThroughItsCondition(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		f, err := parser.ParseFile(fset, name, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			handlesApply := takesApply(fn)
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.CallExpr:
					if sel, ok := x.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "resolveTo" &&
						handlesApply && fn.Name.Name != "recipients" {
						t.Errorf("%s: %s expands a giving with resolveTo; give through recipients",
							fset.Position(x.Pos()), fn.Name.Name)
					}
				case *ast.CompositeLit:
					if !isApplyType(x.Type) {
						return true
					}
					for _, el := range x.Elts {
						kv, ok := el.(*ast.KeyValueExpr)
						if !ok {
							continue
						}
						key, _ := kv.Key.(*ast.Ident)
						if key == nil {
							continue
						}
						if key.Name == "Only" {
							t.Errorf("%s: %s writes a giving's Only", fset.Position(kv.Pos()), fn.Name.Name)
						}
						if sel, ok := kv.Value.(*ast.SelectorExpr); ok && key.Name == "To" && sel.Sel.Name == "To" {
							t.Errorf("%s: %s rebuilds a giving from another's To, dropping its condition",
								fset.Position(kv.Pos()), fn.Name.Name)
						}
					}
				case *ast.AssignStmt:
					for _, lhs := range x.Lhs {
						if sel, ok := lhs.(*ast.SelectorExpr); ok && sel.Sel.Name == "Only" {
							t.Errorf("%s: %s writes a giving's Only", fset.Position(lhs.Pos()), fn.Name.Name)
						}
						if idx, ok := lhs.(*ast.IndexExpr); ok {
							if sel, ok := idx.X.(*ast.SelectorExpr); ok && sel.Sel.Name == "Only" {
								t.Errorf("%s: %s writes into a giving's Only", fset.Position(lhs.Pos()), fn.Name.Name)
							}
						}
					}
				}
				return true
			})
		}
	}
}

// takesApply is whether fn has a parameter of type status.Apply.
func takesApply(fn *ast.FuncDecl) bool {
	for _, p := range fn.Type.Params.List {
		if isApplyType(p.Type) {
			return true
		}
	}
	return false
}

// isApplyType is whether e spells status.Apply.
func isApplyType(e ast.Expr) bool {
	sel, ok := e.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Apply" {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	return ok && pkg.Name == "status"
}
