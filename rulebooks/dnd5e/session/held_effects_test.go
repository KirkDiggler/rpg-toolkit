// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"encoding/json"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// Held rows (rpg-project#520, R18): a status a TARGET holds is a row on that
// target's candidate (HeldStatusRows), never on the declaration, and a
// status no candidate holds appears nowhere.

// toldSighted is one sighted beat, and who was told it.
type toldSighted struct {
	Recipient string    `json:"-"`
	Beat      witnessed `json:"-"`
	Changed   []string  `json:"changed"`
}

// marks is each cave member's last record seq, the point
// [EffectRowsSuite.sightedSince] reads after.
func (s *EffectRowsSuite) marks() map[string]uint64 {
	s.T().Helper()
	out := map[string]uint64{}
	for _, member := range []string{s.actor, erAlly, erGoblin1, erGoblin2} {
		out[member] = lastSeq(storyBeats(s.T(), s.mgr, erSession, member))
	}
	return out
}

// sightedSince is every sighted beat any cave member was told after their
// mark (all of them, for a nil map), recipient by recipient.
func (s *EffectRowsSuite) sightedSince(marks map[string]uint64) []toldSighted {
	s.T().Helper()
	members := []string{s.actor, erAlly, erGoblin1, erGoblin2}
	slices.Sort(members)
	var out []toldSighted
	for _, member := range members {
		for _, beat := range beatsNamed(storyBeatsAfter(s.T(), s.mgr, erSession, member, marks[member]), "sighted") {
			told := toldSighted{Recipient: member, Beat: beat}
			beat.decode(s.T(), &told)
			out = append(out, told)
		}
	}
	return out
}

// writeOnGoblin writes a status onto a goblin's sheet in the session record,
// as a host's own write leaves it, and tells the session nothing.
func (s *EffectRowsSuite) writeOnGoblin(goblin string, d status.Data) {
	s.T().Helper()
	data := s.sessions.byID[erSession]
	seated := false
	for i := range data.NPCs {
		if data.NPCs[i].ID == goblin {
			data.NPCs[i].Statuses = append(data.NPCs[i].Statuses, d)
			seated = true
		}
	}
	s.Require().True(seated, "no goblin %q on the session record", goblin)
}

// seatOnGoblin writes a status onto a goblin's sheet and tells the session
// the goblin changed, as a host does after its own write: watchers re-look
// and their sightings carry it.
func (s *EffectRowsSuite) seatOnGoblin(goblin string, d status.Data) {
	s.T().Helper()
	s.writeOnGoblin(goblin, d)
	_, err := s.mgr.Recheck(s.ctx, &session.RecheckInput{Session: erSession, Members: []string{goblin}})
	s.Require().NoError(err)
}

// faerieFire is Faerie Fire's outline as the ally's cast gives it.
func (s *EffectRowsSuite) faerieFire() status.Data {
	s.T().Helper()
	return session.GivenStatusesForTest(classes.StatusRef{ID: refs.Conditions.FaerieFire().ID,
		With: map[string]any{status.GiverHole: erAlly}})[0]
}

// TestCandidateCarriesFaerieFireHeldRow: the outlined goblin's candidate
// carries Faerie Fire as a held row, the goblin its holder, applying
// (advantage on attack rolls against it, now), described in the rulebook's
// words; it is the one held row there that bears. The other goblin holds
// nothing that bears, and the declaration never carries a target's status.
func (s *EffectRowsSuite) TestCandidateCarriesFaerieFireHeldRow() {
	s.cave(s.rogue())
	s.seatOnGoblin(erGoblin1, s.faerieFire())

	attack := s.mainAttack(s.afford("alice"))

	held := bearing(s.candidate(attack, erGoblin1).HeldStatusRows)
	s.Require().Len(held, 1, "only the outline bears: %+v", held)
	outline := held[0]
	s.Equal(erGoblin1, outline.Holder)
	s.Equal(status.RefOf("faerie_fire").String(), outline.Ref)
	s.Equal("Faerie Fire", outline.Title)
	s.Equal(s.rulebookStatus("faerie_fire").Detail, outline.Detail)
	s.Equal(session.EffectApplies, outline.State)
	s.Equal("advantage", outline.Does)
	s.Contains(outline.To, "attack rolls against it")
	s.Equal(session.ContributesNow, outline.Participation)
	s.NotEmpty(outline.ID)
	s.Empty(bearing(s.candidate(attack, erGoblin2).HeldStatusRows), "goblin two holds nothing that bears")
	for _, row := range attack.StatusRows {
		s.NotEqual(status.RefOf("faerie_fire").String(), row.Ref, "a target's status is never a declaration row")
	}
	s.Equal(erAlly, outline.Giver, "the ally cast the faerie fire")
}

// TestHeldRowIDsDistinctFromDeclarationRows: a prone rogue swings at a prone
// goblin. Both rows exist, the actor's own Prone on the declaration and the
// goblin's on its candidate, told apart by their holders.
func (s *EffectRowsSuite) TestHeldRowIDsDistinctFromDeclarationRows() {
	rogue := s.rogue()
	rogue.Statuses = append(rogue.Statuses, status.Data{ID: "prone"})
	s.cave(rogue)
	s.seatOnGoblin(erGoblin1, status.Data{ID: "prone"})

	attack := s.mainAttack(s.afford("alice"))

	declared := s.statusRow(attack.StatusRows, "alice", "prone")
	s.Equal(session.EffectApplies, declared.State)
	s.Equal("disadvantage", declared.Does)
	var held []session.StatusPreviewRow
	for _, row := range s.candidate(attack, erGoblin1).HeldStatusRows {
		if row.Ref == status.RefOf("prone").String() {
			held = append(held, row)
		}
	}
	s.Require().NotEmpty(held)
	applying := false
	for _, row := range held {
		s.Equal(erGoblin1, row.Holder, "the goblin's Prone is held by the goblin")
		if row.State == session.EffectApplies {
			applying = true
			s.Equal("advantage", row.Does)
		}
	}
	s.True(applying, "the goblin's Prone gives the swing beside it advantage: %+v", held)
	for _, row := range held {
		for _, own := range rowsOf(attack.StatusRows, "alice", "prone") {
			s.NotEqual(own.ID, row.ID, "the goblin's Prone and alice's are told apart by their ids")
		}
	}
}

// TestUnseenHoldingsYieldNoHeldRows: the goblin holds Faerie Fire, but the
// rogue's sighting of it predates the status and no re-look has happened,
// so its holdings as the rogue knows them hold nothing: no row, and the
// declaration still builds.
func (s *EffectRowsSuite) TestUnseenHoldingsYieldNoHeldRows() {
	s.cave(s.rogue())
	s.writeOnGoblin(erGoblin1, s.faerieFire())

	attack := s.mainAttack(s.afford("alice"))

	s.Empty(rowsOf(s.candidate(attack, erGoblin1).HeldStatusRows, erGoblin1, "faerie_fire"),
		"rows are testimony, never a live read of the sheet")
}

// TestHeldEffectsWireKey: a candidate's held rows go out under
// held_status_rows with the row's keys.
func (s *EffectRowsSuite) TestHeldEffectsWireKey() {
	s.cave(s.rogue())
	s.seatOnGoblin(erGoblin1, s.faerieFire())

	raw, err := json.Marshal(s.mainAttack(s.afford("alice")))
	s.Require().NoError(err)
	var wire struct {
		Candidates []struct {
			Member         string                       `json:"member"`
			HeldStatusRows []map[string]json.RawMessage `json:"held_status_rows"`
		} `json:"candidates"`
	}
	s.Require().NoError(json.Unmarshal(raw, &wire))
	carried := false
	for _, candidate := range wire.Candidates {
		if candidate.Member != erGoblin1 {
			continue
		}
		outline := slices.IndexFunc(candidate.HeldStatusRows, func(row map[string]json.RawMessage) bool {
			return string(row["ref"]) == `"`+status.RefOf("faerie_fire").String()+`"`
		})
		s.Require().GreaterOrEqual(outline, 0, "%s", raw)
		for _, key := range []string{"id", "holder", "ref", "title", "detail", "state", "does", "to", "participation"} {
			s.Contains(candidate.HeldStatusRows[outline], key, "a held row is a whole row: %s", raw)
		}
		carried = true
	}
	s.True(carried, "goblin one carries its held row: %s", raw)
}

// TestAStaleSightingOfAnUntouchedMemberDrawsNoRecheck: R19 is an EVENT — a
// change to a member's conditions refreshes sightings of that member — not a
// standing diff between sightings and sheets. Goblin one's sheet gains Faerie
// Fire with no verb declaring it, so the rogue's current sighting of it is
// stale; later verbs that never touch the goblin (alice dodges; the host
// re-looks at alice) must not re-look at it or send a beat naming it. Whatever
// ordinary sight refresh those verbs run may still renew the goblin's
// testimony — that is sight doing its job, not this trigger.
func (s *EffectRowsSuite) TestAStaleSightingOfAnUntouchedMemberDrawsNoRecheck() {
	s.cave(s.rogue())
	s.writeOnGoblin(erGoblin1, s.faerieFire())
	marks := s.marks()

	// Two verbs that touch alice and never the goblin: the dodge, then the
	// host's re-look at alice. A standing diff would re-look at the goblin on
	// each of them, forever.
	_, err := s.mgr.Activate(s.ctx, &session.ActivateInput{
		Session: erSession, Member: "alice", DeclarationID: activationSelector(s.T(), s.mgr, "alice", "dnd5e:combat_abilities:dodge"),
	})
	s.Require().NoError(err)
	_, err = s.mgr.Recheck(s.ctx, &session.RecheckInput{Session: erSession, Members: []string{"alice"}})
	s.Require().NoError(err)

	for _, told := range s.sightedSince(marks) {
		s.NotContains(told.Changed, erGoblin1, "no beat names the untouched goblin: %s", told.Beat.Payload)
	}
}

// TestConditionChangeRechecksWatchers: the cleric's Guiding Bolt lights goblin
// one, nobody moves, and the cleric's next spell attack against it carries the
// Guiding Bolt held row — the commit re-looked at the goblin whose statuses the
// cast changed (R19).
func (s *EffectRowsSuite) TestConditionChangeRechecksWatchers() {
	s.cave(s.blessedCleric())
	data := s.sessions.byID[erSession]
	for i := range data.NPCs {
		if data.NPCs[i].ID == erGoblin1 {
			data.NPCs[i].HitPoints, data.NPCs[i].MaxHitPoints = 100, 100 // survives the bolt
		}
	}
	bolt := s.castOf(s.afford("cleric"), spells.GuidingBolt)
	s.Require().Empty(rowsOf(s.candidate(bolt, erGoblin1).HeldStatusRows, erGoblin1, "guiding_bolt"), "precondition: nothing lit yet")

	_, err := s.mgr.Cast(s.ctx, &session.CastInput{
		Session: erSession, Member: "cleric", DeclarationID: bolt.ID, Targets: []string{erGoblin1},
	})
	s.Require().NoError(err)

	held := bearing(s.candidate(s.castOf(s.afford("cleric"), spells.GuidingBolt), erGoblin1).HeldStatusRows)
	s.Require().NotEmpty(held, "the goblin's sighting carries the light with nobody moving")
	lit := false
	for _, row := range held {
		s.Equal(status.RefOf("guiding_bolt").String(), row.Ref, "only the light bears: %+v", held)
		s.Equal(erGoblin1, row.Holder)
		s.Equal("ref", row.FromKind, "the light records the spell it came from")
		s.Equal(refs.Spells.GuidingBolt().String(), row.FromID)
		s.Equal("cleric", row.Giver, "the cleric's bolt lit it")
		if row.State == session.EffectApplies && row.Does == "advantage" {
			lit = true
		}
	}
	s.True(lit, "the light gives the next attack advantage: %+v", held)
}

// TestDeliveredPayloadsCarryNoConditions: what a sighting snapshots of a
// member's holdings is testimony for rules, never something delivered.
// Goblin one holds Faerie Fire and has been re-looked at: neither alice's
// View sightings nor any sighted beat in anybody's story carries a "conditions" key.
func (s *EffectRowsSuite) TestDeliveredPayloadsCarryNoConditions() {
	s.cave(s.rogue())
	s.seatOnGoblin(erGoblin1, s.faerieFire())
	s.Require().NotEmpty(s.candidate(s.mainAttack(s.afford("alice")), erGoblin1).HeldStatusRows,
		"precondition: the testimony does hold the status")

	seen, err := s.mgr.View(s.ctx, &session.ViewInput{Session: erSession, Member: "alice"})
	s.Require().NoError(err)
	checked := 0
	for _, sighting := range seen.Sightings {
		var payload map[string]json.RawMessage
		s.Require().NoError(json.Unmarshal(sighting.Payload, &payload))
		s.NotContains(payload, "conditions", "sighting of %s", sighting.Subject)
		checked++
	}
	s.Positive(checked, "precondition: alice holds sightings")

	beats := 0
	for _, told := range s.sightedSince(nil) {
		var payload map[string]json.RawMessage
		s.Require().NoError(json.Unmarshal(told.Beat.Payload, &payload))
		s.NotContains(payload, "conditions", "sighted beat to %s", told.Recipient)
		beats++
	}
	s.Positive(beats, "precondition: the re-look sent sighted beats")
}

// TestACorruptOwnConditionBlocksTheTurnVisibly pins what a player sees when
// their own sheet holds a status the game will not load (the rulebook's
// prone, saved with a resource prone does not declare): every action is
// unavailable for that reason and carries no rows, there is no available
// attack whose swing would then fail, and only ending the turn remains (the
// lead's ruling on EffectRows finding 3).
func (s *EffectRowsSuite) TestACorruptOwnConditionBlocksTheTurnVisibly() {
	s.cave(s.rogue())
	stored := s.characters.byID["alice"]
	stored.Statuses = append(stored.Statuses, status.Data{ID: "prone", Have: map[string]int{"no-such-resource": 1}})

	out, err := s.mgr.Afford(s.ctx, &session.AffordInput{Session: erSession, Member: "alice"})
	s.Require().NoError(err, "the panel still answers")

	for _, declaration := range out.Declarations {
		s.requireNoRows(declaration, "an unreadable sheet")
		if declaration.Verb == session.VerbEndTurn {
			s.True(declaration.Available, "ending the turn is still possible")
			continue
		}
		s.False(declaration.Available, "%s is not offered", declaration.Verb)
		s.Require().NotNil(declaration.Why, declaration.Verb)
		s.Equal(session.ShortfallUnreadable, declaration.Why.Reason, declaration.Verb)
		s.Contains(declaration.Why.Text, "no-such-resource", declaration.Verb)
		s.Nil(declaration.Attack, "no compiled attack to swing: %s", declaration.Verb)
	}
}

// TestACorruptTargetConditionFailsTheRead: a status the game will not load
// on a candidate target's sheet fails Afford itself, loudly, naming the
// target, rather than offering an attack the swing would then refuse.
func (s *EffectRowsSuite) TestACorruptTargetConditionFailsTheRead() {
	s.cave(s.rogue())
	s.writeOnGoblin(erGoblin1, status.Data{ID: "prone", Have: map[string]int{"no-such-resource": 1}})

	out, err := s.mgr.Afford(s.ctx, &session.AffordInput{Session: erSession, Member: "alice"})

	s.Require().Error(err)
	s.Nil(out)
	s.Contains(err.Error(), erGoblin1)
}

// TestAHitOnAFreshMonsterSendsNoSightedBeatAboutIt: alice wounds a goblin that has
// just arrived, and it stays on its feet. Nobody's statuses change — every
// combatant holds its opportunity attack from the moment it is a participant,
// whether or not its stored sheet has caught up, and the wound is what writes
// the goblin's sheet back with it — so no watcher is told to look again at
// the goblin. Alice turning to swing is a different fact (sneaking R13): her
// watchers are told to look again at HER, and at nobody else.
func (s *EffectRowsSuite) TestAHitOnAFreshMonsterSendsNoSightedBeatAboutIt() {
	s.cave(s.rogue())
	data := s.sessions.byID[erSession]
	for i := range data.NPCs {
		if data.NPCs[i].ID == erGoblin1 {
			data.NPCs[i].HitPoints, data.NPCs[i].MaxHitPoints = 100, 100 // wounded, still standing
		}
	}
	marks := s.marks()

	out, err := s.mgr.Attack(s.ctx, &session.AttackInput{
		Session: erSession, Attacker: "alice", Target: erGoblin1,
		DeclarationID: s.mainAttack(s.afford("alice")).ID,
	})
	s.Require().NoError(err)
	s.Require().True(out.Hit, "precondition: the swing lands")

	for _, told := range s.sightedSince(marks) {
		s.Subset([]string{"alice"}, told.Changed,
			"no condition changed, so nobody is told to look again at the goblin or anyone but "+
				"the attacker who turned: %s to %s", told.Beat.Payload, told.Recipient)
	}
}
