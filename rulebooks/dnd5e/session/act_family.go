// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"encoding/json"
	"fmt"
	"sort"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// act_family.go is R16's TABLE: every beat the encounter writes has exactly
// one family, or is one of R9's record-only beats (Law 8). The beat decides,
// never the verb: a struck beat carrying a reaction ref is a reaction under
// whatever act it sits in.
//
// TestEveryBeatHasAFamily reads every exported beat name out of the
// encounter's source and fails for one in neither list, so a new beat cannot
// reach a recipient unfolded.

// recordOnly are R9's beats: written to the record, folded into no act —
// trading's beats and prop interaction, until trading's use case brings
// their act (Law 8) — and a creature's described table (rpg-project#674),
// which is the record's debug symbols and never anything a player is shown.
//
// A sneak declaration (BeatSneaking, the-world-runs R11, rpg-project#768) is
// record-only too: it is how a replay knows when a sneak began and ended,
// and the player already reads the mode off the view, so it folds into no
// act and puts nothing on any panel.
var recordOnly = map[string]bool{
	encounter.BeatTable:            true,
	encounter.BeatBehaviorConfig:   true,
	encounter.BeatBehaviorDecision: true,
	encounter.BeatBehaviorWork:     true,
	// A creature's role beside its body stepping its machine
	// (rpg-project#1001): told to the creature alone, for the run's record
	// the studio watches; no act and no panel.
	encounter.BeatRoleState: true,
	// What a run is a run of, and where each member began (rpg-project#1001):
	// told to nobody, for the run's record.
	encounter.BeatSceneContent:      true,
	encounter.BeatJoinedAt:          true,
	string(encounter.OutcomeBought): true,
	string(encounter.OutcomeSold):   true,
	encounter.BeatSneaking:          true,
	// A status given while a landing's answer was carried out and so not landed
	// in its verb (rpg-project#1656): a trace for the author, told to nobody.
	encounter.BeatStatusLandingCut: true,
	// The host's half of a stand (Kirk's ruling 26a, rpg-toolkit#3331): what
	// went wrong with a creature's turn in the engine's own words, told to
	// nobody. The host reads it in its log ([Manager.logStands]); no act, no
	// panel, no player's story.
	encounter.BeatStandDiagnostic: true,
	// A holder coming to hold a topic about people (rpg-project#928, #932):
	// the guard recognising whom he admitted, or whom he turned away — the
	// beat names its topic. The panel reads what it changes off the offer (a
	// line offered or withdrawn by what he holds) and the walk (a post that
	// lets the recognised by); the beat is the record's, told to each witness
	// only about whom they perceive.
	encounter.BeatRecognized: true,
	// A line's own record (rpg-project#934): what the speaker said, with
	// its check and its deed. The speaker is told it in their own `speech`
	// version — words, option, skill and the roll with its arithmetic — and
	// nobody else is ever told it; the beat is the record's.
	encounter.BeatSpoke: true,
	// A roll window ending (rpg-project#989): answered, taken or declined, or
	// withdrawn with the reason it could no longer land. The record's own
	// statement that the question was closed; no panel reads it, because the
	// panel reads the window off the ledger.
	encounter.BeatRollWindowClosed: true,
	// What a looter took off a body (rpg-project#850): told to the looter
	// alone, as their own record of the take. A line on the screen for it
	// needs a typed piece on the wire and waits for the take verb; it is never
	// an undecoded piece on the act stream.
	encounter.BeatTaken: true,
	// What a landed row gave (rpg-project#1448): told to the receiver alone,
	// as their own record of the give. The words a player sees are the `shown`
	// act the session tells beside it, never an undecoded piece.
	encounter.BeatGiven: true,
	// What a landed row took (rpg-project#1448): told to the one who handed it
	// over alone, as their own record of the take. The words a player sees are
	// the `shown` act the session tells beside it, never an undecoded piece.
	encounter.BeatHandedOver: true,
}

// familyOf is a beat name's family, and false for a beat with none — a
// record-only beat or one this build does not know.
func familyOf(beat string) (Family, bool) {
	switch beat {
	case encounter.BeatMoved, encounter.BeatCast, encounter.BeatCastMissed, encounter.BeatCastWarded,
		encounter.BeatSaved, encounter.BeatActivated, encounter.BeatChecked, encounter.BeatActivationResult,
		string(encounter.OutcomeDeathSave), encounter.BeatLooted,
		encounter.BeatHeld, encounter.BeatDropped, encounter.BeatDoor, encounter.BeatEquipmentChanged,
		encounter.BeatStayed, encounter.BeatSnuck, encounter.BeatRested, encounter.BeatBarred,
		encounter.BeatRelocated, encounter.BeatShown, encounter.BeatInteracted,
		encounter.BeatTableStep:
		// A world NPC's `interacted` (no `view`) folds to nothing, as it
		// always did ([interactPieces]).
		return FamilyAct, true
	case string(encounter.OutcomeStruck), string(encounter.OutcomeMissed), string(encounter.OutcomeWarded):
		return FamilyAct, true // FamilyReaction when the beat carries a reaction ref
	case encounter.BeatAnswered, encounter.BeatTempered:
		return FamilyTableAnswer, true // a line's answer stands as its own table answer
	case string(encounter.OutcomeDown), encounter.BeatStance, encounter.BeatConcentrationEnded,
		string(encounter.OutcomeExperienceGained), encounter.BeatState:
		return FamilyState, true
	case encounter.BeatSpeech:
		// One member's version of something said (rpg-project#933): a line,
		// an answer's words, or a voice — whichever its parts make it.
		return FamilyPerception, true
	case encounter.BeatSighted, encounter.BeatHeard, encounter.BeatDiscoveryChecked,
		encounter.BeatConcealmentRevealed, encounter.BeatCellsRevealed,
		encounter.BeatRoomRevealed: //nolint:staticcheck // SA1019: stored stories still name it
		return FamilyPerception, true
	case encounter.BeatTick, encounter.BeatTurnEnded, encounter.BeatFightStarted, encounter.BeatFightEnded,
		encounter.BeatJoined, encounter.BeatExited, encounter.BeatArrived, encounter.BeatSceneOpened,
		encounter.BeatEnded, encounter.BeatWindowOpened, encounter.BeatRollWindowOpened,
		encounter.BeatWakeCut, encounter.BeatTransferred:
		return FamilyClock, true
	default:
		return "", false
	}
}

// piecesOf is what one entry contributes to its recipient's acts: usually one
// piece, none for a record-only beat, and one more state piece per
// concentration or status a rest, a departure or an ending ended.
func piecesOf(recipient, tag string, payload []byte) []piece {
	beat := peekBeat(payload)
	if recordOnly[beat] {
		return nil
	}
	family, ok := familyOf(beat)
	if !ok {
		return []piece{{family: FamilyClock, undecoded: fmt.Sprintf("beat %q has no family", beat)}}
	}
	pieces, err := decodePieces(recipient, tag, beat, payload)
	if err != nil {
		return []piece{{family: family, undecoded: fmt.Sprintf("%s: %v", beat, err)}}
	}
	return pieces
}

// one is a single-piece answer.
func one(p piece) ([]piece, error) { return []piece{p}, nil }

// decodePieces reads one beat's payload into its pieces.
//
//nolint:gocyclo // one arm per beat is the table, and splitting it hides it
func decodePieces(recipient, tag, beat string, payload []byte) ([]piece, error) {
	switch beat {
	case encounter.BeatMoved:
		return walkPiece(payload)
	case string(encounter.OutcomeStruck), string(encounter.OutcomeMissed):
		return attackPiece(beat, payload)
	case string(encounter.OutcomeWarded):
		return wardedPiece(payload)
	case encounter.BeatCast:
		return castPiece(payload)
	case encounter.BeatCastMissed, encounter.BeatCastWarded:
		return castResultPiece(beat, payload)
	case encounter.BeatSaved:
		return savedPiece(payload)
	case encounter.BeatActivated:
		return activatedPiece(payload)
	case encounter.BeatChecked:
		return checkedPiece(payload)
	case encounter.BeatActivationResult:
		return activationResultPiece(payload)
	case encounter.BeatSpeech:
		return speechPieces(payload)
	case encounter.BeatAnswered:
		return answeredPiece(payload)
	case encounter.BeatTempered:
		return temperedPiece(payload)
	case string(encounter.OutcomeDeathSave):
		return deathSavePiece(payload)
	case encounter.BeatTableStep:
		body, err := TableStepOfRecord(payload)
		if err != nil {
			return nil, err
		}
		return one(actPiece(body))
	case encounter.BeatLooted:
		var p struct {
			Member string `json:"member"`
			Target string `json:"target"`
			Prop   string `json:"prop"`
		}
		if err := json.Unmarshal(payload, &p); err != nil {
			return nil, err
		}
		from := member(p.Target)
		if p.Prop != "" {
			from = prop(p.Prop)
		}
		return one(actPiece(LootAct{By: member(p.Member), From: from}))
	case encounter.BeatHeld:
		var p struct {
			Holder string `json:"holder"`
			Prop   string `json:"prop"`
			// From is who handed it over (rpg-project#1448): present on a
			// hand-over, absent on a pick-up.
			From string `json:"from"`
		}
		if err := json.Unmarshal(payload, &p); err != nil {
			return nil, err
		}
		act := HoldAct{By: member(p.Holder), Prop: prop(p.Prop)}
		if p.From != "" {
			act.From = member(p.From)
		}
		return one(actPiece(act))
	case encounter.BeatDropped:
		var p struct {
			Member   string           `json:"member"`
			Prop     string           `json:"prop"`
			Position spatial.Position `json:"position"`
		}
		if err := json.Unmarshal(payload, &p); err != nil {
			return nil, err
		}
		return one(actPiece(DropAct{By: member(p.Member), Prop: prop(p.Prop), Cell: p.Position}))
	case encounter.BeatDoor:
		return doorPiece(payload)
	case encounter.BeatBarred:
		return barredPiece(payload)
	case encounter.BeatShown:
		p, err := showPiece(payload)
		if err != nil {
			return nil, err
		}
		return one(p)
	case encounter.BeatRelocated:
		p, err := relocatePiece(payload)
		if err != nil {
			return nil, err
		}
		return one(p)
	case encounter.BeatInteracted:
		return interactPieces(payload)
	case encounter.BeatEquipmentChanged:
		var p struct {
			Member string `json:"member"`
			Slot   string `json:"slot"`
			Item   string `json:"item"`
			Change string `json:"change"`
		}
		if err := json.Unmarshal(payload, &p); err != nil {
			return nil, err
		}
		return one(actPiece(EquipAct{By: member(p.Member), Slot: p.Slot, Item: p.Item, Change: p.Change}))
	case encounter.BeatStayed:
		var p struct {
			Member string `json:"member"`
			Cause  string `json:"cause"`
			Why    string `json:"why"`
			Dodged bool   `json:"dodged"`
		}
		if err := json.Unmarshal(payload, &p); err != nil {
			return nil, err
		}
		return one(actPiece(StayAct{Member: member(p.Member), Cause: p.Cause, Why: p.Why, Dodged: p.Dodged}))
	case encounter.BeatSnuck:
		return snuckPiece(payload)
	case encounter.BeatRested:
		return restedPieces(payload)
	case string(encounter.OutcomeDown):
		var p struct {
			Member string `json:"member"`
			Kind   string `json:"kind"`
		}
		if err := json.Unmarshal(payload, &p); err != nil {
			return nil, err
		}
		return one(statePiece(StateChange{Party: member(p.Member), Change: StateDowned, Downed: &Downed{Kind: p.Kind}}))
	case encounter.BeatStance:
		return stancePiece(payload)
	case encounter.BeatConcentrationEnded:
		state, err := concentrationState(payload)
		if err != nil {
			return nil, err
		}
		return one(statePiece(state))
	case string(encounter.OutcomeExperienceGained):
		return experiencePiece(payload)
	case encounter.BeatState:
		return machinePiece(payload)
	case encounter.BeatSighted, encounter.BeatHeard, encounter.BeatDiscoveryChecked,
		encounter.BeatConcealmentRevealed, encounter.BeatCellsRevealed,
		encounter.BeatRoomRevealed: //nolint:staticcheck // SA1019: stored stories still name it
		return perceptionPiece(recipient, beat, payload)
	default:
		return clockPieces(beat, payload)
	}
}

// actPiece is a FamilyAct piece that stands alone.
func actPiece(body ActBody) piece { return piece{family: FamilyAct, body: body} }

// statePiece is a FamilyState piece.
func statePiece(body StateChange) piece { return piece{family: FamilyState, body: body} }

// barredPiece is a bump (barred): one act naming the mover, the barrier, and
// the refused cell for a step or the door and verb for a door verb. A beat
// naming no mover or no barrier, or neither a cell nor a door, is
// unreadable, never a blank line: the writer names both parties and one of
// the two places every time.
func barredPiece(payload []byte) ([]piece, error) {
	var p struct {
		Mover   string            `json:"mover"`
		Barrier string            `json:"barrier"`
		Cell    *spatial.Position `json:"cell"`
		Door    string            `json:"door"`
		Verb    string            `json:"verb"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, err
	}
	if p.Mover == "" || p.Barrier == "" {
		return nil, fmt.Errorf("names no mover or no barrier")
	}
	if p.Cell == nil && p.Door == "" {
		return nil, fmt.Errorf("names neither a cell nor a door")
	}
	return one(actPiece(BarredAct{
		Mover: member(p.Mover), Barrier: member(p.Barrier), Cell: p.Cell, Door: p.Door, Verb: p.Verb,
	}))
}

// machinePiece is a creature's machine entering a state (state): one state
// piece naming the creature, the state it left, the state it entered and
// why. A beat naming no creature, no state left or no state entered is
// unreadable, never a blank line on the panel: the writer steps only a
// machine that leaves one state for another.
func machinePiece(payload []byte) ([]piece, error) {
	var p struct {
		Member string `json:"member"`
		From   string `json:"from"`
		To     string `json:"to"`
		Reason string `json:"reason"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, err
	}
	if p.Member == "" || p.From == "" || p.To == "" {
		return nil, fmt.Errorf("names no member, no state left or no state entered")
	}
	return one(statePiece(StateChange{
		Party: member(p.Member), Change: StateMachine,
		Machine: &MachineChange{From: p.From, To: p.To, Reason: p.Reason},
	}))
}

// walkPiece is one step. It extends an open walk only when mover, cause and
// kind match and the step is one cell from where the walk last stood; a new
// segment starts where the last one left the mover, again only when the
// step is one cell from there.
//
// A STEP A WITNESS MISSED BREAKS THE WALK. A step is told only to those whose
// sight reaches it where it lands (rpg-toolkit#3267), so a recipient can see
// a walk, lose it and see it again. Joined across the gap, the path would
// draw a straight line through cells the mover was never seen to cross; so
// a step that is not a neighbour of the last cell starts its own piece,
// from itself. Cells are the encounter's axial hex cells, so one cell apart
// is a cube distance of 1 ([oneStepApart]), whichever way the hexes point.
//
// A beat from before the kind (rpg-project#825) derives it from `forced`
// alone: true is displaced, anything else own. A cause never derives a kind:
// a Dash and a table walk carry a cause and are own.
func walkPiece(payload []byte) ([]piece, error) {
	var p struct {
		Member   string           `json:"member"`
		Position spatial.Position `json:"position"`
		Doors    []string         `json:"doors"`
		Cause    string           `json:"cause"`
		Kind     string           `json:"kind"`
		Forced   bool             `json:"forced"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, err
	}
	kind := beatMoveKind(p.Kind, p.Forced)
	step := WalkStep{Cell: p.Position, Doors: p.Doors}
	walk := WalkAct{
		Mover: member(p.Member), Path: []WalkStep{step}, Cause: p.Cause,
		Kind: kind, Forced: kind == MoveDisplaced,
	}
	return one(piece{
		family: FamilyAct, body: walk,
		absorb: func(open ActBody) (ActBody, bool) {
			w, ok := open.(WalkAct)
			if !ok || w.Mover != walk.Mover || w.Cause != walk.Cause || w.Kind != walk.Kind ||
				len(w.Path) == 0 || !oneStepApart(w.Path[len(w.Path)-1].Cell, step.Cell) {
				return nil, false
			}
			w.Path = append(append([]WalkStep(nil), w.Path...), step)
			return w, true
		},
		continues: func(prior ActBody) ActBody {
			w, ok := prior.(WalkAct)
			if !ok || w.Mover != walk.Mover || len(w.Path) == 0 || !oneStepApart(w.Path[len(w.Path)-1].Cell, step.Cell) {
				return walk
			}
			from := WalkStep{Cell: w.Path[len(w.Path)-1].Cell}
			return WalkAct{
				Mover: walk.Mover, Path: []WalkStep{from, step}, Cause: walk.Cause,
				Kind: walk.Kind, Forced: walk.Forced,
			}
		},
	})
}

// oneStepApart is whether two of the encounter's axial hex cells are
// neighbours ([encounter.HexCellAt] hands out axial cells).
func oneStepApart(from, to spatial.Position) bool {
	return spatial.AxialToCube(from).Distance(spatial.AxialToCube(to)) == 1
}

// beatMoveKind reads a moved beat's kind: the stored word when there is one,
// else `forced` alone (true is displaced, else own). Absent is own. A word
// this package does not know reads as own — the record is a story, and a
// reader that cannot place a word tells the least permissive one.
func beatMoveKind(word string, forced bool) MoveKind {
	switch k := MoveKind(word); k {
	case MoveCompelled, MoveDisplaced:
		return k
	case "":
		if forced {
			return MoveDisplaced
		}
	}
	return MoveOwn
}

// outcomeFields are the keys every attack outcome beat shares.
type outcomeFields struct {
	Actor          string          `json:"actor"`
	Targets        []string        `json:"targets"`
	Roll           int             `json:"roll"`
	Total          int             `json:"total"`
	Against        int             `json:"against"`
	Amount         int             `json:"amount"`
	Critical       bool            `json:"critical"`
	Attack         beatAttack      `json:"attack"`
	Reaction       *beatReaction   `json:"reaction"`
	Sequence       *beatReaction   `json:"sequence"`
	PresentationID string          `json:"presentation_id"`
	Calculation    json.RawMessage `json:"calculation"`
	Components     json.RawMessage `json:"damage_components"`
	// AdvantageSources and DisadvantageSources are the attack fold's own
	// ordered sources (encounter.AttackModifierSource). RETIRED by the dice
	// keep (rpg-project#462 R1): read only for a beat with no keep.
	AdvantageSources    []modifierSource `json:"advantage_sources"`
	DisadvantageSources []modifierSource `json:"disadvantage_sources"`
}

// modifierSource is one advantage or disadvantage source a swing names.
type modifierSource struct {
	SourceRef string `json:"source_ref"`
	SourceID  string `json:"source_id"`
	Origin    string `json:"origin"`
}

// influence is src as a roll influence of kind.
//
// Errors: a present origin that is not an origin's text ([recordedOrigin]).
func (src modifierSource) influence(kind InfluenceKind) (RollInfluence, error) {
	originKind, originID, err := recordedOrigin(src.Origin)
	if err != nil {
		return RollInfluence{}, err
	}
	return RollInfluence{Kind: kind, SourceRef: src.SourceRef, SourceID: src.SourceID, OriginKind: originKind, OriginID: originID}, nil
}

// attackInfluences are a swing's retired advantage and disadvantage source
// keys, in that order, for a beat with no keep; nil when it named none.
func attackInfluences(p outcomeFields) ([]RollInfluence, error) {
	var out []RollInfluence
	for _, src := range p.AdvantageSources {
		in, err := src.influence(InfluenceAdvantage)
		if err != nil {
			return nil, err
		}
		out = append(out, in)
	}
	for _, src := range p.DisadvantageSources {
		in, err := src.influence(InfluenceDisadvantage)
		if err != nil {
			return nil, err
		}
		out = append(out, in)
	}
	return out, nil
}

// attackBase is the AttackAct the shared keys fill, and the piece's family:
// a reaction when the beat carries a reaction ref (R16).
func attackBase(p outcomeFields) (AttackAct, Family, error) {
	if len(p.Targets) == 0 {
		return AttackAct{}, "", fmt.Errorf("names no target")
	}
	reaction, ok := p.Reaction.toRef()
	if !ok {
		return AttackAct{}, "", fmt.Errorf("reaction names no ref")
	}
	sequence, ok := p.Sequence.toSequence()
	if !ok {
		return AttackAct{}, "", fmt.Errorf("sequence names no ref")
	}
	family := FamilyAct
	if reaction != nil {
		family = FamilyReaction
	}
	return AttackAct{
		By: member(p.Actor), To: member(p.Targets[0]), Attack: p.Attack.toRef(),
		Sequence: sequence, Reaction: reaction, PresentationID: p.PresentationID,
	}, family, nil
}

// attackPiece is a struck or missed swing, its outcome named by the beat.
func attackPiece(beat string, payload []byte) ([]piece, error) {
	var p outcomeFields
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, err
	}
	act, family, err := attackBase(p)
	if err != nil {
		return nil, err
	}
	hit := beat == string(encounter.OutcomeStruck)
	act.Outcome = AttackMiss
	if hit {
		act.Outcome, act.Critical, act.Damage = AttackHit, p.Critical, p.Amount
		components, ok := decodeDamageComponents(p.Components)
		if !ok {
			return nil, fmt.Errorf("damage components do not replay")
		}
		act.DamageComponents = components
	}
	roll, err := rollOf(p.Calculation, facesOf(p.Roll), p.Total, intp(p.Against), boolp(hit))
	if err != nil {
		return nil, err
	}
	// THE KEEP IS THE RECORD (rpg-project#462 R1). The swing's
	// advantage_sources/disadvantage_sources keys are retired; they are read
	// only for a beat whose calculation recorded no keep.
	if len(roll.Influences) == 0 {
		if roll.Influences, err = attackInfluences(p); err != nil {
			return nil, err
		}
	}
	act.Roll = roll
	return one(piece{family: family, body: act})
}

// wardedPiece is a swing a ward stopped, and the save it forced.
func wardedPiece(payload []byte) ([]piece, error) {
	var p struct {
		outcomeFields
		Warded struct {
			Source string `json:"source"`
			Save   struct {
				Ability     string          `json:"ability"`
				Roll        int             `json:"roll"`
				Total       int             `json:"total"`
				DC          int             `json:"dc"`
				Succeeded   bool            `json:"succeeded"`
				Calculation json.RawMessage `json:"calculation"`
			} `json:"save"`
		} `json:"warded"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, err
	}
	act, family, err := attackBase(p.outcomeFields)
	if err != nil {
		return nil, err
	}
	save := p.Warded.Save
	roll, err := rollOf(save.Calculation, facesOf(save.Roll), save.Total, intp(save.DC), boolp(save.Succeeded))
	if err != nil {
		return nil, err
	}
	act.Outcome = AttackWarded
	act.Ward = &WardSave{Source: member(p.Warded.Source), Ability: save.Ability, Roll: *roll}
	return one(piece{family: family, body: act})
}

// castPiece opens a cast its result beats fold into.
func castPiece(payload []byte) ([]piece, error) {
	var p struct {
		Actor   string   `json:"actor"`
		Spell   SpellRef `json:"spell"`
		Target  string   `json:"target"`
		Targets []string `json:"targets"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, err
	}
	targets := p.Targets
	if p.Target != "" {
		targets = append([]string{p.Target}, targets...)
	}
	cast := CastAct{By: member(p.Actor), Spell: p.Spell}
	for _, t := range targets {
		cast.Targets = append(cast.Targets, member(t))
	}
	return one(piece{family: FamilyAct, body: cast, opens: true, continues: restartCast})
}

// restartCast carries the previous cast's header, or declines a prior body
// that is not a cast.
func restartCast(prior ActBody) ActBody {
	c, ok := prior.(CastAct)
	if !ok {
		return nil
	}
	return CastAct{By: c.By, Spell: c.Spell, Targets: c.Targets}
}

// castResultPiece is a cast's miss or ward against one target.
func castResultPiece(beat string, payload []byte) ([]piece, error) {
	var p struct {
		Actor       string          `json:"actor"`
		Target      string          `json:"target"`
		Source      string          `json:"source"`
		Spell       SpellRef        `json:"spell"`
		Ability     string          `json:"ability"`
		Roll        int             `json:"roll"`
		Total       int             `json:"total"`
		DC          int             `json:"dc"`
		Calculation json.RawMessage `json:"calculation"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, err
	}
	result := CastResult{Target: member(p.Target), Outcome: CastMissed}
	if beat == encounter.BeatCastWarded {
		// The ward's save is the caster's, and the beat writes only a failed
		// one: a caster who saved would have cast.
		roll, err := rollOf(p.Calculation, facesOf(p.Roll), p.Total, intp(p.DC), boolp(false))
		if err != nil {
			return nil, err
		}
		result = CastResult{Target: member(p.Target), Outcome: CastWarded, Ability: p.Ability, Save: roll, Source: member(p.Source)}
	}
	alone := CastAct{By: member(p.Actor), Spell: p.Spell, Results: []CastResult{result}}
	return one(castResult(alone, result))
}

// castResult is a result piece: folded into the open cast, or a cast of its
// own when none is open.
func castResult(alone CastAct, result CastResult) piece {
	return piece{
		family: FamilyAct, body: alone, opens: true,
		absorb: func(open ActBody) (ActBody, bool) {
			c, ok := open.(CastAct)
			if !ok {
				return nil, false
			}
			c.Results = append(append([]CastResult(nil), c.Results...), result)
			return c, true
		},
		continues: func(prior ActBody) ActBody {
			c, ok := restartCast(prior).(CastAct)
			if !ok || c.By.ID == "" {
				return alone
			}
			c.Results = []CastResult{result}
			return c
		},
	}
}

// sameSaveSource identifies the spell or ability that asked for a save.
// Two refs compare as-is; when either is absent, only an exact match of
// non-empty names identifies the same source.
func sameSaveSource(source SpellRef, ref, name string) bool {
	if source.Ref != "" && ref != "" {
		return source.Ref == ref
	}
	return source.Name != "" && source.Name == name
}

// savedPiece joins an open cast or activation only if it asked for the save.
// Otherwise the save is its own row under the beat's act id.
func savedPiece(payload []byte) ([]piece, error) {
	var p struct {
		Saver       string          `json:"saver"`
		Ability     string          `json:"ability"`
		Roll        int             `json:"roll"`
		Total       int             `json:"total"`
		DC          int             `json:"dc"`
		Succeeded   bool            `json:"succeeded"`
		Calculation json.RawMessage `json:"calculation"`
		Source      SpellRef        `json:"source"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, err
	}
	roll, err := rollOf(p.Calculation, facesOf(p.Roll), p.Total, intp(p.DC), boolp(p.Succeeded))
	if err != nil {
		return nil, err
	}
	outcome := CastFailed
	if p.Succeeded {
		outcome = CastSaved
	}
	result := CastResult{Target: member(p.Saver), Outcome: outcome, Ability: p.Ability, Save: roll}
	save := SaveResult{Saver: member(p.Saver), Ability: p.Ability, Source: p.Source, Roll: *roll}
	row := actPiece(save)
	row.absorb = func(open ActBody) (ActBody, bool) {
		switch a := open.(type) {
		case ActivateAct:
			if sameSaveSource(save.Source, a.Ability.Ref, a.Ability.Name) {
				a.Saves = append(append([]SaveResult(nil), a.Saves...), save)
				return a, true
			}
		case CastAct:
			if sameSaveSource(save.Source, a.Spell.Ref, a.Spell.Name) {
				a.Results = append(append([]CastResult(nil), a.Results...), result)
				return a, true
			}
		}
		return nil, false
	}
	return one(row)
}

// activatedPiece opens an activation its results fold into.
func activatedPiece(payload []byte) ([]piece, error) {
	var p struct {
		Actor   string     `json:"actor"`
		Ability AbilityRef `json:"ability"`
		Target  string     `json:"target"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, err
	}
	act := ActivateAct{By: member(p.Actor), Ability: p.Ability, Target: member(p.Target)}
	return one(piece{family: FamilyAct, body: act, opens: true, continues: func(prior ActBody) ActBody {
		return restartSameActivation(prior, act)
	}})
}

// checkedPiece is a check an activation made (rpg-project#2028), folded into
// the checker's open activation, or the checker's activation of its own when
// none is open. It is told exactly as the encounter told it: the audience the
// beat stated (the checker alone, or the table) decided who holds this entry,
// and the verdicts are the ones the checker was allowed to read. Nothing here
// derives an audience, a verdict or a pass.
func checkedPiece(payload []byte) ([]piece, error) {
	var p struct {
		Checker     string          `json:"checker"`
		Skill       string          `json:"skill"`
		Roll        int             `json:"roll"`
		Total       int             `json:"total"`
		Calculation json.RawMessage `json:"calculation"`
		DC          int             `json:"dc"`
		Verdicts    []struct {
			Watcher string `json:"watcher"`
			DC      int    `json:"dc"`
			Beaten  bool   `json:"beaten"`
		} `json:"verdicts"`
		Passed bool `json:"passed"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, err
	}
	var against *int
	if p.DC != 0 {
		against = intp(p.DC)
	}
	roll, err := rollOf(p.Calculation, facesOf(p.Roll), p.Total, against, boolp(p.Passed))
	if err != nil {
		return nil, err
	}
	check := &ActivationCheck{By: member(p.Checker), Skill: p.Skill, Roll: roll, Passed: p.Passed}
	for _, v := range p.Verdicts {
		check.Verdicts = append(check.Verdicts, CheckVerdict{Watcher: member(v.Watcher), DC: v.DC, Beaten: v.Beaten})
	}
	alone := ActivateAct{By: check.By, Check: check}
	return one(piece{
		family: FamilyAct, body: alone, opens: true,
		absorb: func(open ActBody) (ActBody, bool) {
			a, ok := open.(ActivateAct)
			if !ok || a.By != check.By {
				return nil, false
			}
			a.Check = check
			return a, true
		},
	})
}

// restartSameActivation carries the previous activation's header into a
// later activated beat of the same act only when that beat restates the
// same activation (the same actor and ability). A different activation
// under the same act (a check that takes a second offered die: Guidance,
// then Bardic Inspiration) keeps its own header, so it is never told under
// the first one's name.
func restartSameActivation(prior ActBody, header ActivateAct) ActBody {
	a, ok := prior.(ActivateAct)
	if !ok || a.By != header.By || a.Ability.Ref != header.Ability.Ref {
		return nil
	}
	return restartActivation(prior)
}

// restartActivation carries the previous activation's header, or declines a
// prior body that is not an activation.
func restartActivation(prior ActBody) ActBody {
	a, ok := prior.(ActivateAct)
	if !ok {
		return nil
	}
	return ActivateAct{By: a.By, Ability: a.Ability, Target: a.Target}
}

// resultFields are an activation result's keys (activation-result `result`,
// and the removals a rest, a departure or an ending carries).
type resultFields struct {
	Kind        string          `json:"kind"`
	Target      string          `json:"target"`
	Ref         string          `json:"ref"`
	Name        string          `json:"name"`
	Link        string          `json:"link"`
	Giver       string          `json:"giver"`
	Amount      int             `json:"amount"`
	Requested   int             `json:"requested"`
	Before      json.RawMessage `json:"before"`
	After       json.RawMessage `json:"after"`
	Calculation json.RawMessage `json:"calculation"`
	DamageType  string          `json:"damage_type"`
	Detail      string          `json:"detail"`
	Description string          `json:"description"`
	Reason      string          `json:"reason"`
	Moved       int             `json:"moved"`
	StoppedBy   string          `json:"stopped_by"`
	Origin      *struct {
		Kind string `json:"kind"`
		ID   string `json:"id"`
		Link string `json:"link"`
	} `json:"origin"`
	Deepened *struct {
		Resource string `json:"resource"`
		Before   int    `json:"before"`
		After    int    `json:"after"`
	} `json:"deepened"`
	Stabilization *struct {
		Before            string `json:"before"`
		After             string `json:"after"`
		HitPoints         int    `json:"hit_points"`
		Successes         int    `json:"successes"`
		Failures          int    `json:"failures"`
		SuccessesNeeded   int    `json:"successes_needed"`
		FailuresRemaining int    `json:"failures_remaining"`
		Stabilized        bool   `json:"stabilized"`
		Dead              bool   `json:"dead"`
	} `json:"stabilization"`
}

// removal is a status-ended result as a state entry.
func (r resultFields) removal() StateChange {
	return StateChange{
		Party: member(r.Target), Change: StateStatusEnded,
		Status: &StatusEnded{Ref: r.Ref, Name: r.Name, Giver: r.Giver, Link: r.Link, Reason: r.Reason, Description: r.Description},
	}
}

// activationResultPiece is one result. An ended status is a state entry;
// every other result folds into the open activation.
func activationResultPiece(payload []byte) ([]piece, error) {
	var p struct {
		Actor  string       `json:"actor"`
		Result resultFields `json:"result"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, err
	}
	r := p.Result
	if r.Kind == string(encounter.ResultStatusEnded) {
		return one(statePiece(r.removal()))
	}
	result := ActivationResult{
		Kind: r.Kind, Target: member(r.Target), Ref: r.Ref, Name: r.Name, Giver: r.Giver, Link: r.Link,
		Amount: r.Amount, Requested: r.Requested, DamageType: r.DamageType, Detail: r.Detail,
		Description: r.Description, Moved: r.Moved, StoppedBy: r.StoppedBy,
	}
	// before and after are numbers on a healing or a damage; a stabilization
	// writes its own inside its detail.
	_ = json.Unmarshal(r.Before, &result.Before)
	_ = json.Unmarshal(r.After, &result.After)
	if len(r.Calculation) > 0 {
		roll, err := rollOf(r.Calculation, nil, r.Requested, nil, nil)
		if err != nil {
			return nil, err
		}
		result.Roll = roll
	}
	if o := r.Origin; o != nil {
		result.Origin = &ResultOrigin{Kind: o.Kind, ID: o.ID, Link: o.Link}
	}
	if d := r.Deepened; d != nil {
		result.Deepened = &ResultDeepened{Resource: d.Resource, Before: d.Before, After: d.After}
	}
	if s := r.Stabilization; s != nil {
		result.Stabilization = &Stabilization{
			Before: s.Before, After: s.After, HitPoints: s.HitPoints,
			Successes: s.Successes, Failures: s.Failures,
			SuccessesNeeded: s.SuccessesNeeded, FailuresRemaining: s.FailuresRemaining,
			Stabilized: s.Stabilized, Dead: s.Dead,
		}
	}
	alone := ActivateAct{By: member(p.Actor), Results: []ActivationResult{result}}
	return one(piece{
		family: FamilyAct, body: alone, opens: true,
		absorb: func(open ActBody) (ActBody, bool) {
			a, ok := open.(ActivateAct)
			if !ok {
				return nil, false
			}
			a.Results = append(append([]ActivationResult(nil), a.Results...), result)
			return a, true
		},
		continues: func(prior ActBody) ActBody {
			// A cast's results (Bane's Baned) follow its cast under the cast's
			// act id: the activation is the spell's (#643 F, rpg-toolkit#2100).
			if c, ok := prior.(CastAct); ok {
				return ActivateAct{
					By: c.By, Ability: AbilityRef{Ref: c.Spell.Ref, Name: c.Spell.Name},
					Results: []ActivationResult{result},
				}
			}
			a, ok := restartActivation(prior).(ActivateAct)
			if !ok || a.By.ID == "" {
				return alone
			}
			a.Results = []ActivationResult{result}
			return a
		},
	})
}

// answeredPiece is a table's answer: the pick, its die and every candidate's
// arithmetic, and the cue the creature is seen performing. Under a line's
// `speak:` tag it is that line's answer and stands as its own table answer:
// the words it said, and whom to, ride each reader's [SpeechAct]
// (rpg-project#934).
func answeredPiece(payload []byte) ([]piece, error) {
	var p struct {
		Creature   string          `json:"creature"`
		Prop       string          `json:"prop"`
		Option     string          `json:"option"`
		Say        string          `json:"say"`
		Key        string          `json:"key"`
		Word       string          `json:"word"`
		Selector   string          `json:"selector"`
		Activity   json.RawMessage `json:"activity"`
		Temper     string          `json:"temper"`
		Roll       int             `json:"roll"`
		Of         int             `json:"of"`
		Entry      int             `json:"entry"`
		Candidates []struct {
			Entry   int `json:"entry"`
			Weight  int `json:"weight"`
			Percent int `json:"percent"`
			Loaded  int `json:"loaded"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, err
	}
	who := member(p.Creature)
	narration := ""
	if p.Prop != "" {
		// A PROP'S ANSWER IS NARRATION and keeps its words on the pick; a
		// creature's never does (its words ride each hearer's speech).
		who, narration = prop(p.Prop), p.Say
	}
	answer := TableAnswer{
		Who: who, Option: p.Option, Key: p.Key, Word: p.Word, Selector: p.Selector,
		Temperament: p.Temper, Entry: p.Entry, Narration: narration,
	}
	if len(p.Activity) != 0 {
		cue, valid := decodeActivityCue(p.Activity)
		// The cue is what the creature is seen doing; the words it says
		// arrive in the reader's own speech version (rpg-project#933).
		if !valid {
			return nil, fmt.Errorf("answered activity: malformed cue")
		}
		answer.Activity = cue
	}
	if p.Of > 0 {
		answer.Roll = &Roll{Dice: facesOf(p.Roll), Total: p.Roll, Of: p.Of}
	}
	for _, c := range p.Candidates {
		answer.Candidates = append(answer.Candidates, TableCandidate{
			Entry: c.Entry, Weight: c.Weight, Percent: c.Percent, Loaded: c.Loaded,
		})
	}
	return one(piece{family: FamilyTableAnswer, body: answer})
}

// speechPieces is one member's version of something said: the [SpeechAct]
// that carries every part of it they perceived (rpg-project#934, R6), and
// nothing else — the retired SpeakAct, a table answer's words and the voice
// sound are no longer sent.
func speechPieces(payload []byte) ([]piece, error) {
	speech, err := speechActPiece(payload)
	if err != nil {
		return nil, err
	}
	return one(speech)
}

// speechActPiece is the [SpeechAct] one perceiver is shown of one spoken
// thing (rpg-project#934, R6): every part their version holds, and nothing it
// does not, beside the act the line or the answer folds into.
func speechActPiece(payload []byte) (piece, error) {
	var p struct {
		Utterance string           `json:"utterance"`
		Speaker   string           `json:"speaker"`
		To        string           `json:"to"`
		Prop      string           `json:"prop"`
		Words     *string          `json:"words"`
		Option    string           `json:"option"`
		Place     spatial.Position `json:"place"`
		Hops      *int             `json:"hops"`
		Loudness  string           `json:"loudness"`
		Fact      string           `json:"fact"`
		Check     *struct {
			Skill       string          `json:"skill"`
			DC          int             `json:"dc"`
			Total       int             `json:"total"`
			Beaten      bool            `json:"beaten"`
			Calculation json.RawMessage `json:"calculation"`
		} `json:"check"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return piece{}, err
	}
	// FAIL CLOSED, NOT SILENT: a version that did not see its speaker says
	// how many rooms off the voice was, and a prop is named as spoken to only
	// beside the words that were said to it. Read any other way, a missing
	// distance would become "in your room" and a prop a guess.
	if p.Speaker == "" && p.Hops == nil {
		return piece{}, fmt.Errorf("speech %q: the speaker was not seen and the version names no hops", p.Utterance)
	}
	if p.Prop != "" && p.Words == nil {
		return piece{}, fmt.Errorf("speech %q: a prop is named as spoken to without the words", p.Utterance)
	}
	act := SpeechAct{Utterance: p.Utterance, Speaker: member(p.Speaker), Place: p.Place, Loudness: p.Loudness}
	switch {
	case p.Prop != "":
		act.SpokenTo = prop(p.Prop)
	case p.To != "":
		act.SpokenTo = member(p.To)
	}
	if p.Speaker == "" {
		hops := *p.Hops
		act.Hops = &hops
	}
	var senses []Sense
	if p.Speaker != "" {
		senses = append(senses, SenseSight)
	}
	if p.Words != nil {
		words := *p.Words
		act.Words, act.Option, act.Fact = &words, p.Option, p.Fact
		if c := p.Check; c != nil {
			roll, err := rollOf(c.Calculation, nil, c.Total, intp(c.DC), boolp(c.Beaten))
			if err != nil {
				return piece{}, err
			}
			act.Skill, act.Roll = c.Skill, roll
		}
	}
	if p.Words != nil || p.Speaker == "" {
		senses = append(senses, SenseHearing)
	}
	return piece{
		family: FamilyAct, body: act, aside: true,
		perceived: &Perceived{Senses: senses},
	}, nil
}

// temperedPiece is a temperament deal: a table roll of its own, dealt when
// the creature entered the run.
func temperedPiece(payload []byte) ([]piece, error) {
	var p struct {
		Member  string `json:"member"`
		Faction string `json:"faction"`
		Temper  string `json:"temper"`
		Roll    int    `json:"roll"`
		Of      int    `json:"of"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, err
	}
	faction := Party{}
	if p.Faction != "" {
		faction = Party{Kind: PartyFaction, ID: p.Faction}
	}
	return one(piece{family: FamilyTableAnswer, body: TableAnswer{
		Who: member(p.Member),
		Dealt: &Temper{
			Faction: faction, Temper: p.Temper,
			Roll: Roll{Dice: facesOf(p.Roll), Total: p.Roll, Of: p.Of},
		},
	}})
}

// deathSavePiece is one death save.
func deathSavePiece(payload []byte) ([]piece, error) {
	var p struct {
		Actor     string `json:"actor"`
		DeathSave struct {
			Roll              int             `json:"roll"`
			Outcome           string          `json:"outcome"`
			SuccessesAdded    int             `json:"successes_added"`
			FailuresAdded     int             `json:"failures_added"`
			Successes         int             `json:"successes"`
			Failures          int             `json:"failures"`
			SuccessesNeeded   int             `json:"successes_needed"`
			FailuresRemaining int             `json:"failures_remaining"`
			Stabilized        bool            `json:"stabilized"`
			Dead              bool            `json:"dead"`
			Recovered         bool            `json:"recovered"`
			HPRestored        int             `json:"hp_restored"`
			Continuation      string          `json:"continuation"`
			PresentationID    string          `json:"presentation_id"`
			Calculation       json.RawMessage `json:"calculation"`
		} `json:"death_save"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, err
	}
	d := p.DeathSave
	roll, err := rollOf(d.Calculation, facesOf(d.Roll), d.Roll, nil, nil)
	if err != nil {
		return nil, err
	}
	return one(actPiece(DeathSaveAct{
		By: member(p.Actor), Roll: roll, Outcome: d.Outcome,
		SuccessesAdded: d.SuccessesAdded, FailuresAdded: d.FailuresAdded,
		Successes: d.Successes, Failures: d.Failures,
		SuccessesNeeded: d.SuccessesNeeded, FailuresRemaining: d.FailuresRemaining,
		Stabilized: d.Stabilized, Dead: d.Dead, Recovered: d.Recovered,
		HPRestored: d.HPRestored, Continuation: d.Continuation, PresentationID: d.PresentationID,
	}))
}

// doorPiece is a door changing, by whoever the beat names.
func doorPiece(payload []byte) ([]piece, error) {
	var p struct {
		Door        string          `json:"door"`
		State       string          `json:"state"`
		Actor       string          `json:"actor"`
		DC          *int            `json:"dc"`
		Total       int             `json:"total"`
		Beaten      bool            `json:"beaten"`
		Calculation json.RawMessage `json:"calculation"`
		Applied     *struct {
			Key string `json:"key"`
		} `json:"applied"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, err
	}
	act := DoorAct{By: member(p.Actor), Door: p.Door, State: p.State}
	// A KEY'S BEAT carries `"dc": 0` beside `applied.key` (rpg-project#1448):
	// the way was a key, not a check against zero, so it folds no roll and
	// carries the key through.
	if p.Applied != nil && p.Applied.Key != "" {
		act.Key = p.Applied.Key
		return one(actPiece(act))
	}
	if p.DC != nil {
		roll, err := rollOf(p.Calculation, nil, p.Total, p.DC, boolp(p.Beaten))
		if err != nil {
			return nil, err
		}
		act.Roll = roll
	}
	return one(actPiece(act))
}

// snuckPiece is a Stealth roll against one watcher.
func snuckPiece(payload []byte) ([]piece, error) {
	var p struct {
		Member      string          `json:"member"`
		Watcher     string          `json:"watcher"`
		DC          int             `json:"dc"`
		Total       int             `json:"total"`
		Beaten      bool            `json:"beaten"`
		Calculation json.RawMessage `json:"calculation"`
		Dimmed      *dimmedKeys     `json:"dimmed"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, err
	}
	roll, err := rollOf(p.Calculation, nil, p.Total, intp(p.DC), boolp(p.Beaten))
	if err != nil {
		return nil, err
	}
	return one(actPiece(SneakAct{By: member(p.Member), Watcher: member(p.Watcher), Roll: roll, Dimmed: p.Dimmed.dimmed()}))
}

// dimmedKeys is a beat's `dimmed`, as the encounter writes it.
type dimmedKeys struct {
	Source       string `json:"source"`
	Disadvantage bool   `json:"disadvantage"`
	PassiveShift int    `json:"passive_shift"`
}

// dimmed is the keys as the act states them; nil stays nil.
func (k *dimmedKeys) dimmed() *Dimmed {
	if k == nil {
		return nil
	}
	return &Dimmed{Source: k.Source, Disadvantage: k.Disadvantage, PassiveShift: k.PassiveShift}
}

// restedPieces is a rest, then a state entry for each concentration it ended
// and each status it ended.
func restedPieces(payload []byte) ([]piece, error) {
	var p struct {
		Member             string            `json:"member"`
		Kind               string            `json:"kind"`
		HitPointsRestored  int               `json:"hit_points_restored"`
		HitPoints          int               `json:"hit_points"`
		HitDiceSpent       int               `json:"hit_dice_spent"`
		HitDiceReturned    int               `json:"hit_dice_returned"`
		HitDiceRemaining   int               `json:"hit_dice_remaining"`
		ResourcesRefilled  []string          `json:"resources_refilled"`
		Calculation        json.RawMessage   `json:"calculation"`
		ConcentrationEnded []json.RawMessage `json:"concentration_ended"`
		Ended              []resultFields    `json:"ended"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, err
	}
	rest := RestAct{
		By: member(p.Member), Kind: p.Kind,
		HitPointsRestored: p.HitPointsRestored, HitPoints: p.HitPoints,
		HitDiceSpent: p.HitDiceSpent, HitDiceReturned: p.HitDiceReturned, HitDiceRemaining: p.HitDiceRemaining,
		ResourcesRefilled: p.ResourcesRefilled,
	}
	if len(p.Calculation) > 0 {
		roll, err := rollOf(p.Calculation, nil, p.HitPointsRestored, nil, nil)
		if err != nil {
			return nil, err
		}
		rest.Roll = roll
	}
	pieces := []piece{actPiece(rest)}
	for _, raw := range p.ConcentrationEnded {
		state, err := concentrationState(raw)
		if err != nil {
			return nil, err
		}
		pieces = append(pieces, statePiece(state))
		var held struct {
			Removed []resultFields `json:"removed"`
		}
		if err := json.Unmarshal(raw, &held); err != nil {
			return nil, err
		}
		for _, r := range held.Removed {
			pieces = append(pieces, statePiece(r.removal()))
		}
	}
	for _, r := range p.Ended {
		if r.Target == "" {
			r.Target = p.Member
		}
		pieces = append(pieces, statePiece(r.removal()))
	}
	return pieces, nil
}

// concentrationState is a concentration's end (concentration_ended, and each
// of a rest's `concentration_ended`).
func concentrationState(payload []byte) (StateChange, error) {
	var p struct {
		Caster      string   `json:"caster"`
		Spell       SpellRef `json:"spell"`
		Reason      string   `json:"reason"`
		Description string   `json:"description"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return StateChange{}, err
	}
	return StateChange{
		Party: member(p.Caster), Change: StateConcentrationEnded,
		Concentration: &ConcentrationEnded{Spell: p.Spell, Reason: p.Reason, Description: p.Description},
	}, nil
}

// stancePiece is two factions' stance turning.
func stancePiece(payload []byte) ([]piece, error) {
	var p struct {
		Between []string `json:"between"`
		Stance  string   `json:"stance"`
		Cause   string   `json:"cause"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, err
	}
	turn := &StanceTurn{Stance: p.Stance, Cause: p.Cause}
	for _, f := range p.Between {
		turn.Between = append(turn.Between, Party{Kind: PartyFaction, ID: f})
	}
	return one(statePiece(StateChange{Change: StateStance, Stance: turn}))
}

// experiencePiece is experience paid out, named by the grant's source.
func experiencePiece(payload []byte) ([]piece, error) {
	var p struct {
		Experience struct {
			Member string `json:"member"`
			Grants []struct {
				Character string `json:"character"`
				Amount    int    `json:"amount"`
				Total     int    `json:"total"`
			} `json:"grants"`
		} `json:"experience"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, err
	}
	state := StateChange{Party: member(p.Experience.Member), Change: StateExperience}
	for _, g := range p.Experience.Grants {
		state.Experience = append(state.Experience, ExperienceGrant{Character: g.Character, Amount: g.Amount, Total: g.Total})
	}
	return one(statePiece(state))
}

// perceptionPiece is what the observer — the recipient — perceived.
func perceptionPiece(recipient, beat string, payload []byte) ([]piece, error) {
	out := Perception{Observer: member(recipient)}
	switch beat {
	case encounter.BeatSighted:
		var p SightChange
		var keys struct {
			Gained           []string `json:"gained"`
			Lost             []string `json:"lost"`
			Changed          []string `json:"changed"`
			KnowledgeChanged bool     `json:"knowledge_changed"`
		}
		if err := json.Unmarshal(payload, &keys); err != nil {
			return nil, err
		}
		p = SightChange{Gained: keys.Gained, Lost: keys.Lost, Changed: keys.Changed, KnowledgeChanged: keys.KnowledgeChanged}
		out.Sense, out.Sighted = SenseSight, &p
	case encounter.BeatHeard:
		var p struct {
			Kind     string           `json:"kind"`
			Position spatial.Position `json:"position"`
			Hops     int              `json:"hops"`
		}
		if err := json.Unmarshal(payload, &p); err != nil {
			return nil, err
		}
		out.Sense, out.Heard = SenseHearing, &Sound{Kind: p.Kind, Cell: p.Position, Hops: p.Hops}
	case encounter.BeatDiscoveryChecked:
		var p struct {
			Ability     string          `json:"ability"`
			Beaten      bool            `json:"beaten"`
			Total       int             `json:"total"`
			Calculation json.RawMessage `json:"calculation"`
			Dimmed      *dimmedKeys     `json:"dimmed"`
		}
		if err := json.Unmarshal(payload, &p); err != nil {
			return nil, err
		}
		roll, err := rollOf(p.Calculation, nil, p.Total, nil, nil)
		if err != nil {
			return nil, err
		}
		// The check is against the secrets' DCs, which the beat does not
		// name; whether it found anything is its own `beaten`.
		roll.Beaten = boolp(p.Beaten)
		out.Sense, out.Discovery = SenseDiscovery, &DiscoveryCheck{Ability: p.Ability, Roll: roll, Dimmed: p.Dimmed.dimmed()}
	case encounter.BeatConcealmentRevealed:
		revealed, err := secretRevealed(payload)
		if err != nil {
			return nil, err
		}
		out.Sense, out.Revealed = SenseReveal, revealed
	default:
		cells, err := cellsLearned(payload)
		if err != nil {
			return nil, err
		}
		out.Sense, out.Cells = SenseCells, cells
	}
	// HOW IT REACHED THEM (rpg-project#935): the sense, on every perception,
	// so an entry a friend's story carried ([marked]) and one the recipient
	// perceived themself read the same way, Via empty for their own.
	return one(piece{family: FamilyPerception, body: out, perceived: &Perceived{Senses: []Sense{out.Sense}}})
}

// secretRevealed reads a concealment's contents.
func secretRevealed(payload []byte) (*SecretRevealed, error) {
	var p struct {
		Concealment string             `json:"concealment"`
		Cells       []spatial.Position `json:"cells"`
		Props       []AtlasProp        `json:"props"`
		Doors       []RevealedDoor     `json:"doors"`
		Regions     []AtlasRegion      `json:"regions"`
		Boundaries  []AtlasBoundary    `json:"boundaries"`
		Segments    []AtlasSegment     `json:"segments"`
		Sealed      []spatial.Position `json:"sealed"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, err
	}
	rows, ok := structuralRowsFromPayload(payload)
	if !ok {
		return nil, fmt.Errorf("structural rows do not read")
	}
	presentations, ok := propPresentationsFromPayload(payload)
	if !ok {
		return nil, fmt.Errorf("prop presentations do not read")
	}
	// The beat hangs each door's doorways under the door and names only the
	// crossing; the act names the door on every doorway, as v1's projection
	// did (#643 E). A doorway that names its own door keeps it.
	for i := range p.Doors {
		for j := range p.Doors[i].Doorways {
			if p.Doors[i].Doorways[j].Door == "" {
				p.Doors[i].Doorways[j].Door = p.Doors[i].Door
			}
		}
	}
	return &SecretRevealed{
		Concealment: p.Concealment, Cells: p.Cells, Props: p.Props, Doors: p.Doors,
		Regions: p.Regions, Boundaries: p.Boundaries, Segments: p.Segments, Sealed: p.Sealed,
		StructuralWalls: rows.Walls, StructuralDoors: rows.Doors,
		StructuralWallOpeningsReplacements: rows.Replacements, PropPresentations: presentations,
	}, nil
}

// cellsLearned reads layout newly learned, a legacy room reveal included.
func cellsLearned(payload []byte) (*CellsLearned, error) {
	var p struct {
		Regions    []AtlasRegion      `json:"regions"`
		Region     *AtlasRegion       `json:"region"`
		Scenery    []spatial.Position `json:"scenery"`
		Props      []AtlasProp        `json:"props"`
		Boundaries []AtlasBoundary    `json:"boundaries"`
		Segments   []AtlasSegment     `json:"segments"`
		Sealed     []spatial.Position `json:"sealed"`
		Doorways   []AtlasDoorway     `json:"doorways"`
		Exits      []AtlasExit        `json:"exits"`
		Placed     json.RawMessage    `json:"placed"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, err
	}
	fixed, ok := revealedFixedRows(payload)
	if !ok {
		return nil, fmt.Errorf("fixed rows do not read")
	}
	regions := p.Regions
	if p.Region != nil {
		regions = append(regions, *p.Region)
	}
	return &CellsLearned{
		Regions: regions, Scenery: p.Scenery, Props: p.Props, Boundaries: p.Boundaries,
		Segments: p.Segments, Sealed: p.Sealed, Doorways: p.Doorways, Placed: fixed.placed, Exits: p.Exits,
		StructuralWalls: fixed.rows.Walls, StructuralDoors: fixed.rows.Doors,
		StructuralWallOpeningsReplacements: fixed.rows.Replacements, PropPresentations: fixed.presentations,
	}, nil
}

// clockPieces is the table's bookkeeping, plus a state entry for each
// status a departure or an ending ended.
//
//nolint:gocyclo // one arm per clock beat
func clockPieces(beat string, payload []byte) ([]piece, error) {
	if beat == encounter.BeatTransferred {
		// Read apart from the rest: a transfer's "to" is a clock's name, and
		// on the window-opened beat the same key is a position.
		return joinPieces(payload)
	}
	var p struct {
		Tick      uint64           `json:"tick"`
		Member    string           `json:"member"`
		Next      string           `json:"next"`
		Order     []string         `json:"order"`
		Surprised []string         `json:"surprised"`
		Members   []string         `json:"members"`
		Cause     string           `json:"cause"`
		Holding   []string         `json:"holding"`
		Exit      string           `json:"exit"`
		ID        string           `json:"id"`
		Kind      string           `json:"kind"`
		Cell      spatial.Position `json:"cell"`
		From      spatial.Position `json:"from"`
		To        spatial.Position `json:"to"`
		Rolls     []struct {
			Member      string          `json:"member"`
			Roll        int             `json:"roll"`
			Total       int             `json:"total"`
			Calculation json.RawMessage `json:"calculation"`
		} `json:"rolls"`
		Ending  string          `json:"ending"`
		Outcome string          `json:"outcome"`
		Ended   json.RawMessage `json:"ended"`
		Windows []struct {
			Audience string       `json:"audience"`
			Reaction beatReaction `json:"reaction"`
		} `json:"windows"`
		PresentationID string          `json:"presentation_id"`
		Audience       string          `json:"audience"`
		Offer          beatReaction    `json:"offer"`
		Roll           int             `json:"roll"`
		Total          int             `json:"total"`
		Calculation    json.RawMessage `json:"calculation"`
		Matched        *int            `json:"matched"`
		Dropped        *int            `json:"dropped"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, err
	}
	parties := func(ids []string) []Party {
		var out []Party
		for _, id := range ids {
			out = append(out, member(id))
		}
		return out
	}
	entry := ClockEntry{}
	var lifted []piece
	switch beat {
	case encounter.BeatTick:
		entry.Mark, entry.Tick = ClockTick, p.Tick
	case encounter.BeatTurnEnded:
		entry.Mark, entry.Turn = ClockTurnEnded, &TurnPassed{Member: member(p.Member), Next: member(p.Next)}
	case encounter.BeatFightStarted:
		fight := &FightFormed{Order: parties(p.Order), Surprised: parties(p.Surprised)}
		for _, r := range p.Rolls {
			roll, err := rollOf(r.Calculation, facesOf(r.Roll), r.Total, nil, nil)
			if err != nil {
				return nil, err
			}
			fight.Rolls = append(fight.Rolls, InitiativeRoll{Member: member(r.Member), Roll: roll})
		}
		entry.Mark, entry.Fight = ClockFightFormed, fight
	case encounter.BeatFightEnded:
		entry.Mark, entry.Dissolved = ClockFightDissolved, &FightDissolved{Members: parties(p.Members), Cause: p.Cause}
	case encounter.BeatJoined:
		entry.Mark, entry.Member = ClockJoined, member(p.Member)
	case encounter.BeatExited:
		entry.Mark = ClockExited
		entry.Departure = &Departure{Member: member(p.Member), Holding: p.Holding, Exit: p.Exit}
		var ended []resultFields
		if len(p.Ended) > 0 {
			if err := json.Unmarshal(p.Ended, &ended); err != nil {
				return nil, err
			}
		}
		lifted = removals(p.Member, ended)
	case encounter.BeatArrived:
		entry.Mark, entry.Arrival = ClockArrived, &Arrival{ID: p.ID, Kind: p.Kind, Cell: p.Cell}
	case encounter.BeatSceneOpened:
		entry.Mark = ClockSceneOpened
	case encounter.BeatEnded:
		entry.Mark, entry.Ending = ClockEnded, p.Ending
		// The ending's declared result rides the beat; absent on an ending
		// that declares none, so the zero value carries "no result".
		entry.Outcome = EndingResult(p.Outcome)
		var ended map[string][]resultFields
		if len(p.Ended) > 0 {
			if err := json.Unmarshal(p.Ended, &ended); err != nil {
				return nil, err
			}
		}
		for _, holder := range sortedKeys(ended) {
			lifted = append(lifted, removals(holder, ended[holder])...)
		}
	case encounter.BeatWindowOpened:
		w := &WindowOpened{Member: member(p.Member), From: p.From, To: p.To}
		for _, o := range p.Windows {
			reaction, err := o.Reaction.identity()
			if err != nil {
				return nil, err
			}
			w.Windows = append(w.Windows, WindowOffer{Audience: member(o.Audience), Reaction: reaction})
		}
		entry.Mark, entry.Window = ClockWindowOpened, w
	case encounter.BeatRollWindowOpened:
		roll, err := rollOf(p.Calculation, facesOf(p.Roll), p.Total, nil, nil)
		if err != nil {
			return nil, err
		}
		offer, err := p.Offer.identity()
		if err != nil {
			return nil, err
		}
		entry.Mark = ClockRollWindowOpened
		entry.RollWindow = &RollWindowOpened{
			PresentationID: p.PresentationID, Audience: member(p.Audience),
			Offer: offer, Roll: roll,
		}
	case encounter.BeatWakeCut:
		// The writer cuts only when it drops at least one beat, so a cut
		// with no count, or none dropped, is a broken record: undecoded,
		// never a "0 dropped" that reads as true.
		if p.Matched == nil || p.Dropped == nil || *p.Dropped < 1 {
			return nil, fmt.Errorf("names no matched count or no beat dropped")
		}
		entry.Mark, entry.WakeCut = ClockWakeCut, &WakeCut{Matched: *p.Matched, Dropped: *p.Dropped}
	default:
		return nil, fmt.Errorf("no clock mark")
	}
	return append([]piece{{family: FamilyClock, body: entry}}, lifted...), nil
}

// removals are statuses ended on one holder, each a state entry.
func removals(holder string, ended []resultFields) []piece {
	var out []piece
	for _, r := range ended {
		if r.Target == "" {
			r.Target = holder
		}
		out = append(out, statePiece(r.removal()))
	}
	return out
}

// sortedKeys is a map's keys in order, so a fold is the same twice.
func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// relocatePiece is one recipient's version of a member set down at a place
// (relocated, rpg-project#925): the mover, the ends this version carries, the
// cause, the words when the version is the mover's, and which end.
//
// FAIL CLOSED: a version naming no mover, no cause, an end this build does
// not know, or an end its cells contradict (a "left" with a destination, a
// "both" missing either) is unreadable, never a guessed half.
func relocatePiece(payload []byte) (piece, error) {
	var p struct {
		Member string            `json:"member"`
		From   *spatial.Position `json:"from"`
		To     *spatial.Position `json:"to"`
		Cause  string            `json:"cause"`
		Words  string            `json:"words"`
		End    string            `json:"end"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return piece{}, err
	}
	if p.Member == "" || p.Cause == "" {
		return piece{}, fmt.Errorf("relocated: a version names no mover or no cause")
	}
	end := RelocateEnd(p.End)
	if want := relocateEndOf(p.From != nil, p.To != nil); want == "" || want != end {
		return piece{}, fmt.Errorf("relocated %q: end %q with from %t and to %t", p.Member, p.End, p.From != nil, p.To != nil)
	}
	return piece{
		family: FamilyAct,
		body: RelocateAct{
			Mover: member(p.Member), From: p.From, To: p.To, Cause: p.Cause, Words: p.Words, End: end,
		},
	}, nil
}

// showPiece is one member's own screen shown something (shown,
// rpg-project#989): whose screen, what it is shown, the words when it is
// shown words, and the authored thing that shows it.
//
// FAIL CLOSED: an entry naming no member or no cause, a show this build does
// not know, words missing for `words`, or words beside a fade is unreadable,
// never a guessed half.
func showPiece(payload []byte) (piece, error) {
	var p struct {
		Member string `json:"member"`
		Show   string `json:"show"`
		Words  string `json:"words"`
		Cause  string `json:"cause"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return piece{}, err
	}
	if p.Member == "" || p.Cause == "" {
		return piece{}, fmt.Errorf("shown: an entry names no member or no cause")
	}
	show := ShowKind(p.Show)
	switch show {
	case ShowWords:
		if p.Words == "" {
			return piece{}, fmt.Errorf("shown %q: show %q with no words", p.Member, p.Show)
		}
	case ShowFadeOut, ShowFadeIn:
		if p.Words != "" {
			return piece{}, fmt.Errorf("shown %q: show %q with words", p.Member, p.Show)
		}
	default:
		return piece{}, fmt.Errorf("shown %q: show %q is not one this build knows", p.Member, p.Show)
	}
	return piece{
		family: FamilyAct,
		body:   ShowAct{Member: member(p.Member), Show: show, Words: p.Words, Cause: p.Cause},
	}, nil
}

// relocateEndOf is the end a version with these cells tells: both, left,
// arrived, or "" for a version with neither, which no reader is sent.
func relocateEndOf(from, to bool) RelocateEnd {
	switch {
	case from && to:
		return RelocateBoth
	case from:
		return RelocateLeft
	case to:
		return RelocateArrived
	default:
		return ""
	}
}

// interactPieces is one viewer's version of a thing done to a prop
// (interacted with a `view`, rpg-project#959), or nothing for a world NPC's
// `interacted`, which has no `view` and stays the record's, as it always was.
func interactPieces(payload []byte) ([]piece, error) {
	var head struct {
		View string `json:"view"`
	}
	if err := json.Unmarshal(payload, &head); err != nil {
		return nil, err
	}
	if head.View == "" {
		return nil, nil
	}
	p, err := interactPiece(payload)
	if err != nil {
		return nil, err
	}
	return one(p)
}

// interactPiece is the [InteractAct] one viewer is shown of a thing done: the
// doer's own version (the prop, the option, the `do` words, the verdict and
// the check), a witness shown the prop (the prop and the `seen` words), or a
// witness not shown it (the place). FAIL CLOSED: a view this build does not
// know, no actor, or a version missing what its view must carry is
// unreadable, never a guessed half.
func interactPiece(payload []byte) (piece, error) {
	var p struct {
		View        string            `json:"view"`
		Actor       string            `json:"actor"`
		Prop        string            `json:"prop"`
		Option      string            `json:"option"`
		Do          string            `json:"do"`
		Seen        string            `json:"seen"`
		Beaten      *bool             `json:"beaten"`
		Skill       string            `json:"skill"`
		DC          *int              `json:"dc"`
		Total       int               `json:"total"`
		Calculation json.RawMessage   `json:"calculation"`
		At          *spatial.Position `json:"at"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return piece{}, err
	}
	if p.Actor == "" {
		return piece{}, fmt.Errorf("interacted: a version names no actor")
	}
	act := InteractAct{Actor: member(p.Actor)}
	switch p.View {
	case encounter.InteractedViewActor:
		if p.Prop == "" || p.Option == "" || p.Beaten == nil {
			return piece{}, fmt.Errorf("interacted %q: the doer's version names no prop, option or verdict", p.Actor)
		}
		beaten := *p.Beaten
		act.Prop, act.Option, act.Words, act.Beaten = prop(p.Prop), p.Option, p.Do, &beaten
		if p.Skill != "" && p.DC != nil {
			roll, err := rollOf(p.Calculation, nil, p.Total, p.DC, boolp(beaten))
			if err != nil {
				return piece{}, err
			}
			act.Skill, act.Roll = p.Skill, roll
		}
	case encounter.InteractedViewThing:
		if p.Prop == "" {
			return piece{}, fmt.Errorf("interacted %q: a shown witness's version names no prop", p.Actor)
		}
		act.Prop, act.Words = prop(p.Prop), p.Seen
	case encounter.InteractedViewPlace:
		if p.At == nil {
			return piece{}, fmt.Errorf("interacted %q: a witness's version names no place", p.Actor)
		}
		at := *p.At
		act.Place = &at
	default:
		return piece{}, fmt.Errorf("interacted %q: view %q", p.Actor, p.View)
	}
	return piece{family: FamilyAct, body: act}, nil
}

// joinPieces folds a transfer: to the turn clock it is a creature joining a
// fight under way (rpg-project#1068), to the world it is one leaving, which
// has no act.
func joinPieces(payload []byte) ([]piece, error) {
	var t struct {
		Member     string `json:"member"`
		To         string `json:"to"`
		Round      int    `json:"round"`
		FirstRound int    `json:"first_round"`
		Rolls      []struct {
			Member      string          `json:"member"`
			Roll        int             `json:"roll"`
			Total       int             `json:"total"`
			Calculation json.RawMessage `json:"calculation"`
		} `json:"rolls"`
	}
	if err := json.Unmarshal(payload, &t); err != nil {
		return nil, err
	}
	if t.To != string(encounter.ClockTurn) {
		return nil, nil
	}
	if len(t.Rolls) > 1 {
		return nil, fmt.Errorf("a join carries %d rolls, want at most one", len(t.Rolls))
	}
	joined := &FightJoined{Member: member(t.Member), Round: t.Round, FirstRound: t.FirstRound}
	for _, r := range t.Rolls {
		roll, err := rollOf(r.Calculation, facesOf(r.Roll), r.Total, nil, nil)
		if err != nil {
			return nil, err
		}
		joined.Roll = &InitiativeRoll{Member: member(r.Member), Roll: roll}
	}
	return []piece{{family: FamilyClock, body: ClockEntry{Mark: ClockFightJoined, Joined: joined}}}, nil
}

// TableStepOfRecord decodes a table_step record row into the typed step an act
// carries: the one decode both the act stream and the record read use, so a
// step is never read twice or two ways. The step keeps the kind string it was
// written with, so a kind this build does not know still decodes. A watched or
// turned step carries its roll as the one shared Roll. A row it cannot decode
// is an error naming the step's kind, never a blank step.
func TableStepOfRecord(fields json.RawMessage) (TableStepAct, error) {
	var p struct {
		Actor string          `json:"actor"`
		Table string          `json:"table"`
		Step  string          `json:"step"`
		Data  json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(fields, &p); err != nil {
		return TableStepAct{}, fmt.Errorf("table step: %w", err)
	}
	var step tableplay.Step
	if err := json.Unmarshal(p.Data, &step); err != nil {
		return TableStepAct{}, fmt.Errorf("table step %q: %w", p.Step, err)
	}
	body := TableStepAct{By: member(p.Actor), Table: p.Table, Step: step}
	// A CALLED-OFF HAND IS THE WORLD'S DOING (a fight called it off, nobody at the
	// table): the record row needs a member as its actor, the table's first seat,
	// and the act must not hand that seat to every reader as the one who did it.
	if step.Kind == tableplay.StepCalledOff {
		body.By = Party{Kind: PartyWorld}
	}
	// The watcher's, the turner's and the saver's own steps carry their roll as
	// the one shared Roll, built here so the server never decodes a calculation.
	if step.Kind == tableplay.StepWatched || step.Kind == tableplay.StepTurned || step.Kind == tableplay.StepSaveWorking {
		roll, err := rollOf(step.Roll, nil, step.Total, nil, nil)
		if err != nil {
			return TableStepAct{}, fmt.Errorf("table step %q: %w", step.Kind, err)
		}
		body.Roll = roll
	}

	return body, nil
}
