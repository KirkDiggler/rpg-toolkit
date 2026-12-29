// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mind/perception"
	"github.com/KirkDiggler/rpg-toolkit/play/record"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// loot.go is THE LOOT VERB'S RULE HALF (rpg-project#368, design §4.2), beside
// search.go and under the same law: everything that keeps a secret secret is
// decided here rather than at the seam.
//
// # Loot is offered on EVERY body (design P3)
//
// The affordance must not say which monster carries intel. Every downed
// member is lootable; a body with nothing to give transfers nothing, appends
// the same `looted` beat, and produces the same bytes as one that had
// everything — the `looted` beat names the looter and the body and NOTHING of
// what moved. Same law as search: the answer never leaks the question. The
// one observable difference between a rich body and an empty one is what the
// transfer CAUSES, and for intel that is the ordinary recipient-scoped
// DOOR_REVEALED beat a search would have produced.
//
// # Free, no check (ruled R1)
//
// "The looter gets it for free — no check." There is no [CheckResolver] here
// and there is no roll: this verb has nothing to resolve. Reading a looted
// parchment is a check (design §9, shelved); taking it off a body is not.
//
// # A second writer of the fact search writes (design P4)
//
// Intel becomes `learnDoor(looter, door, "loot")` plus the looter's own
// DOOR_REVEALED beat — the beat slice 1 already sends. ZERO new reveal shape.
// conceal.go states the rule this obeys: "a new cause is a new writer of an
// existing fact, never a new mechanism."

// LootInput declares looting one downed member or placed item.
type LootInput struct {
	// Member is who loots.
	Member MemberID

	// Target is the body's member id or a placed item's prop id.
	Target MemberID

	// Range is the maximum distance, in cells, Target may stand from Member.
	// Zero (the default) means adjacent — one cell, as [InteractInput.Range]
	// does. A negative Range is a caller defect and is refused rather than
	// normalized.
	Range int

	// Leave is the ids of equipped items ([ItemGrant.ID]) the looter does not
	// take: they stay on the body, untold, for someone else to loot
	// (rpg-project#850). Optional; nil or empty takes everything. The caller
	// does not know the body, so an id the body does not have equipped, an
	// empty id and a repeated id are ignored, never an error.
	Leave []string
}

// LootPreviewInput names a looter and a target to inspect without taking.
type LootPreviewInput struct {
	// Member is whose loot is being previewed.
	Member MemberID
	// Target is the body's member id or a placed item's prop id.
	Target MemberID
	// Range is the reach in cells, with the same rules as [LootInput.Range].
	Range int
}

// LootPreview is what only the looter may see before taking anything.
type LootPreview struct {
	// Items are deep copies of the grants Loot would give with no Leave, in
	// Loot's order. A non-player sees no equipment grants from a body.
	Items []ItemGrant
	// Held describes the props Loot would transfer whole, in held order.
	// Each Key is the prop's id, whether or not the prop opens a lock.
	Held []HeldKey
}

// LootPreview reads what Loot would give this member now, without taking,
// learning, telling, refreshing sight, or spending time. It refuses in the
// same order and for the same reasons as Loot's validation, except that a
// member may look when it is not their turn. It never exposes intel records.
func (e *Encounter) LootPreview(in *LootPreviewInput) (*LootPreview, error) {
	placed, err := e.checkLootTarget(in, false)
	if err != nil {
		return nil, err
	}
	if placed.item != nil {
		return &LootPreview{Items: []ItemGrant{cloneItemGrant(*placed.item)}}, nil
	}

	items, _ := e.equipmentForLoot(in.Member, in.Target, nil)
	out := &LootPreview{Items: items}
	for _, prop := range e.holdings.propsInHeldOrder(in.Target) {
		out.Held = append(out.Held, HeldKey{Key: string(prop), Label: e.propLabel(prop)})
	}
	return out, nil
}

// LootOutput is what the host needs from a loot, and nothing a bystander may
// learn.
//
// THE `looted` BEAT IS STILL THE PUBLIC ANSWER, and it says nothing of what
// moved: it is byte-identical whether the body carried everything or nothing
// (design P3). Nothing here is a second way to say it. A `Transferred` count
// was weighed and refused for the same reason: it would let a client tell "this
// body carried nothing" from "the beat has not arrived yet".
//
// Items IS FOR THE HOST, the way [SpeakOutput.Statuses] is: the custom items
// the looter took off the body (rpg-project#850), each with who is to receive
// it. The encounter applies nothing to a sheet; its host hands the items over,
// and must never show this list to anyone but the looter it names. The looter
// is told in their own `taken` beats ([BeatTaken]), to them alone. Nil when
// nothing was taken, which is also what a body with nothing, a second loot of
// the same body and a looter that is not a player all answer.
type LootOutput struct {
	// Items is the custom items to hand over, in item id order. Each grant is
	// a deep copy. Nil when nothing was taken.
	Items []TakenItem `json:"items,omitempty"`
}

// TakenItem is one custom item a loot took off a body: who is to receive it,
// and the item as its author wrote it. The encounter has already taken it off
// the body; delivering it is the host's.
type TakenItem struct {
	// Member is who receives the item: the looter.
	Member MemberID `json:"member"`

	// Grant is the item, a deep copy.
	Grant ItemGrant `json:"grant"`
}

// Loot moves everything a downed member holds to the looter — for free, no
// check (R1).
//
// Today a body holds intel, a prop, or both, and [Encounter.transferHoldings]
// moves each by its own kind: intel through the reveal path search already
// owns, a prop by becoming the looter's holding. That routine is the ONE
// place a holding changes hands, so Loot and every later caller move things
// the same way.
//
// A `looted` beat goes to everyone present, naming looter and body and
// nothing of what moved (P3). Any DOOR_REVEALED the transfer causes follows
// it, recipient-scoped — the verb's own beat precedes its consequences, the
// law stated at [Encounter.refreshSight].
//
// Validation order (R5): nil input → empty member or target → negative Range
// → closed → looter not a member → choose body or placed target. For a body:
// member cannot act → target not down → not their turn → bad placement or out
// of reach. For a placed target: probe/already taken → member cannot act →
// prop not an item → not their turn → bad placement or out of reach.
//
// A Target that is no member may name a PLACED PROP THAT IS AN ITEM
// (rpg-project#1825): the thing leaves the floor for everyone, nobody carries
// it, and the output hands the looter its grant ([Encounter.lootPlaced]).
//
// Errors: ErrNilInput, ErrNoMember, ErrBadReach, ErrClosed, ErrNotMember,
// ErrCannotAct, ErrNotDown, ErrNotActive, ErrOutOfRange, ErrBadPlacement,
// and errors reading sheets or participation; for a placed thing also ErrNoProp
// (with ErrNotMember, for an id the looter cannot see), ErrAlreadyHeld and
// ErrNotAnItem.
func (e *Encounter) Loot(in *LootInput) (*LootOutput, error) {
	var request *LootPreviewInput
	if in != nil {
		request = &LootPreviewInput{Member: in.Member, Target: in.Target, Range: in.Range}
	}
	placed, err := e.checkLootTarget(request, true)
	if err != nil {
		return nil, err
	}
	if placed.item != nil {
		return e.lootPlaced(in, placed)
	}

	at := uint64(e.clock.ToData().HighWater)

	// The `looted` beat FIRST, and it says nothing about what moved: it is
	// byte-identical whether the body carried the run's only secret or
	// nothing at all (P3, pinned by test).
	payload, err := json.Marshal(map[string]interface{}{
		"beat":   BeatLooted,
		"member": string(in.Member),
		"target": string(in.Target),
	})
	if err != nil {
		return nil, fmt.Errorf("loot: marshal beat: %w", err)
	}
	audience := e.audienceFor(subjectBeat, in.Member, in.Target)
	if _, err := e.appendBeat(&record.AppendInput{
		At:       at,
		Audience: audience,
		Tags:     map[string]string{"tag": "loot"},
		Payload:  payload,
	}); err != nil {
		return nil, fmt.Errorf("loot: append beat: %w", err)
	}

	if err := e.transferHoldings(in.Target, in.Member, "loot", at, audience); err != nil {
		return nil, fmt.Errorf("loot: %w", err)
	}

	// WHAT THE BODY HAD EQUIPPED comes off it, after holdings and before
	// presence, so a loot's own consequences read: looted, what the intel
	// reveals, taken.
	items, err := e.takeEquipment(in.Member, in.Target, in.Leave, at)
	if err != nil {
		return nil, fmt.Errorf("loot: %w", err)
	}

	// And presence, for [Encounter.Hold]'s reason: a record looted in the
	// chief's own hut is a record standing in the chief's presence now.
	if err := e.sweepPresence(at); err != nil {
		return nil, fmt.Errorf("loot: %w", err)
	}

	// THE WORLD'S PRICE FOR AN ACTION, paid after the outcome has landed and
	// before anything refreshes sight (design §5, worldtime.go): one round on
	// the world clock for the actor, and the world thinks on it. Nothing at
	// all for a member inside a fight, where the round is what prices time.
	if err := e.spendWorldAction(in.Member); err != nil {
		return nil, err
	}

	return &LootOutput{Items: items}, nil
}

// placedLootTarget is the item and geometry selected by the loot gate. A nil
// item on a successful check means the target is a body, not a placed prop.
type placedLootTarget struct {
	item  *ItemGrant
	from  spatial.Position
	cells []spatial.Position
}

// checkLootTarget keeps both reads and takes on the same gate. Only taking
// checks whose turn it is, at the same point in each path as the loot act.
func (e *Encounter) checkLootTarget(in *LootPreviewInput, taking bool) (placedLootTarget, error) {
	if in == nil {
		return placedLootTarget{}, fmt.Errorf("loot: %w", ErrNilInput)
	}
	if in.Member == "" || in.Target == "" {
		return placedLootTarget{}, fmt.Errorf("loot: %w", ErrNoMember)
	}
	if in.Range < 0 {
		return placedLootTarget{}, fmt.Errorf("loot: range %d is negative: %w", in.Range, ErrBadReach)
	}
	if e.outcome != nil {
		return placedLootTarget{}, fmt.Errorf("loot: %w", ErrClosed)
	}
	if _, ok := e.members[in.Member]; !ok {
		return placedLootTarget{}, fmt.Errorf("loot: %w", ErrNotMember)
	}
	if _, ok := e.members[in.Target]; !ok {
		return e.checkPlacedLoot(in, taking)
	}
	if err := e.refuseCannotAct("loot", in.Member); err != nil {
		return placedLootTarget{}, err
	}

	// A body's down state and distance are visible, so the refusals say what
	// they mean, unlike the probe refusal for a placed prop.
	down, err := e.isDown(in.Target)
	if err != nil {
		return placedLootTarget{}, fmt.Errorf("loot: %w", err)
	}
	if !down {
		return placedLootTarget{}, fmt.Errorf("loot: target %q: %w", in.Target, ErrNotDown)
	}
	if taking {
		if err := e.refuseOffTurn("loot", in.Member); err != nil {
			return placedLootTarget{}, err
		}
	}
	return placedLootTarget{}, e.refuseOutOfReach("loot", in.Member, in.Target, in.Range)
}

// checkPlacedLoot keeps the same probe law as [Encounter.Hold]: a missing,
// concealed, reserved or unshown id gets one refusal ([ErrNotMember] and
// [ErrNoProp]), before judging anything about the looter's own state.
func (e *Encounter) checkPlacedLoot(in *LootPreviewInput, taking bool) (placedLootTarget, error) {
	refuseUnseen := func() error {
		return fmt.Errorf("loot: target %q: %w: %w", in.Target, ErrNotMember, ErrNoProp)
	}
	target := PropID(in.Target)
	index := e.field.placedIndexOf(target)
	if index < 0 || e.hiddenPropTo(in.Member, target) {
		return placedLootTarget{}, refuseUnseen()
	}

	p := &e.field.placed[index]
	now := e.field.placedNow()
	placement, standing := now.stands(p)
	if !standing {
		if p.arrives != nil && !e.holdings.propPlacements()[p.id].arrived {
			return placedLootTarget{}, refuseUnseen()
		}

		return placedLootTarget{}, fmt.Errorf("loot: %q: already taken: %w", in.Target, ErrAlreadyHeld)
	}
	cells := e.field.placedCells(placement)
	if !e.shownTo(e.undiscoveredMask(in.Member), cells) {
		return placedLootTarget{}, refuseUnseen()
	}

	// Only after the probe gate may a refusal depend on the looter's state.
	if err := e.refuseCannotAct("loot", in.Member); err != nil {
		return placedLootTarget{}, err
	}
	if p.item == nil {
		return placedLootTarget{}, fmt.Errorf("loot: %q: %w", in.Target, ErrNotAnItem)
	}

	if taking {
		if err := e.refuseOffTurn("loot", in.Member); err != nil {
			return placedLootTarget{}, err
		}
	}
	from, placed := e.canvas.GetEntityPosition(string(in.Member))
	if !placed {
		return placedLootTarget{}, fmt.Errorf("loot: member %q: %w", in.Member, ErrBadPlacement)
	}
	for _, cell := range cells {
		if e.refuseOutOfReachCell("loot", from, cell, in.Range, string(in.Target)) == nil {
			return placedLootTarget{item: p.item, from: from, cells: cells}, nil
		}
	}
	return placedLootTarget{}, fmt.Errorf("loot: %s: %w", in.Target, ErrOutOfRange)
}

// lootPlaced takes an already validated placed item off the floor for everyone
// (rpg-project#1825). Nobody carries it: [holdings.markHeld] writes the fact
// that it is off the floor, without a `holds:prop:` fact. The host puts the
// grant on a sheet and the beat goes to whoever saw it happen.
func (e *Encounter) lootPlaced(in *LootInput, placed placedLootTarget) (*LootOutput, error) {
	target := PropID(in.Target)
	// THE BEAT GOES TO WHO SAW IT HAPPEN, as Hold's `held` beat does: a member
	// with no sight of the prop learns neither its id nor the item.
	audience, err := e.lootWitnesses(target, placed.cells, in.Member)
	if err != nil {
		return nil, fmt.Errorf("loot witnesses: %w", err)
	}
	at := uint64(e.clock.ToData().HighWater)
	grant := cloneItemGrant(*placed.item)
	payload, err := json.Marshal(map[string]interface{}{
		"beat":   BeatLooted,
		"member": string(in.Member),
		"prop":   string(in.Target),
		"item":   grant.ID,
		"name":   grant.Name,
	})
	if err != nil {
		return nil, fmt.Errorf("loot: marshal beat: %w", err)
	}
	if _, err := e.appendBeat(&record.AppendInput{
		At:       at,
		Audience: audience,
		Tags:     map[string]string{"tag": "loot"},
		Payload:  payload,
	}); err != nil {
		return nil, fmt.Errorf("loot: append beat: %w", err)
	}

	// OFF THE FLOOR, HELD BY NOBODY: the one fact, and not the holding.
	if err := e.holdings.markHeld(in.Member, target); err != nil {
		return nil, fmt.Errorf("loot: %w", err)
	}
	if err := e.sweepPresence(at); err != nil {
		return nil, fmt.Errorf("loot: %w", err)
	}
	if _, _, err := e.refreshCostingReach(append([]spatial.Position{placed.from}, placed.cells...), in.Member); err != nil {
		return nil, fmt.Errorf("loot observation: %w", err)
	}
	if err := e.spendWorldAction(in.Member); err != nil {
		return nil, err
	}

	return &LootOutput{Items: []TakenItem{{Member: in.Member, Grant: grant}}}, nil
}

// lootWitnesses is the looter and every member who could see a placed thing
// taken: who sees the cells it stood on and can also see the looter —
// [Encounter.mutableWitnesses]' question, asked of ONE prop.
//
// The beat's audience is computed from this target's own support cells before
// it leaves the floor, independently of stored prop sightings. It uses the
// same hidden-from filter as [observationReach.Reaches] for any prop.
func (e *Encounter) lootWitnesses(target PropID, cells []spatial.Position, actor MemberID) ([]MemberID, error) {
	ranges, err := e.sightNow()
	if err != nil {
		return nil, err
	}
	positions := make(map[MemberID]spatial.Position)
	for _, member := range e.rosterIDs() {
		if cell, placed := e.canvas.GetEntityPosition(string(member)); placed {
			positions[member] = cell
		}
	}
	veils, err := e.veilsOf(ranges, e.sightAreas)
	if err != nil {
		return nil, err
	}
	geometry := e.newSightReach(positions, ranges, veils)
	reach := observationReach{
		sightReach: geometry,
		supports:   map[core.EntityID]observationSupport{sightProp(target): {cells: cells, prop: target}},
		hidden:     make(map[MemberID]hiddenView, len(positions)),
	}
	for observer := range positions {
		reach.hidden[observer] = e.hiddenFrom(observer)
	}
	out := make([]MemberID, 0)
	for _, member := range e.rosterIDs() {
		if member != actor &&
			(!reach.Reaches(perception.Sight, sightMember(member), sightProp(target)) ||
				!geometry.Reaches(perception.Sight, member, actor)) {
			continue
		}
		out = append(out, member)
	}

	return out, nil
}

// takeEquipment is what looting a body does with the custom items it had
// equipped (rpg-project#850, rpg-project#1167), and the first use of the word
// "take" [Encounter.Hold] reserved for the act that lands a thing in inventory.
//
// Only a PLAYER takes: a creature looting a creature leaves the items where
// they are. Every item leaves the body in item id order, one `taken` beat each
// to the looter ALONE (the way a reveal is one member's, revealbeat.go), and the
// host is handed each as a deep copy. The `looted` beat is already written and
// says nothing of this; the law that it is byte for byte the same whether the
// body carried anything is loot.go's, and this is where it is kept: what the
// looter gained is the looter's own beat and the host's output, never the
// public one.
//
// Nothing to take is not a special case: a body with none, a body already
// looted and a looter that takes none all run this and answer nil.
func (e *Encounter) takeEquipment(looter, body MemberID, leave []string, at uint64) ([]TakenItem, error) {
	gear, kept := e.equipmentForLoot(looter, body, leave)
	if gear == nil {
		return nil, nil
	}
	e.members[body].Equipment = kept

	items := make([]TakenItem, 0, len(gear))
	for _, grant := range gear {
		payload, err := json.Marshal(map[string]interface{}{
			"beat":   BeatTaken,
			"member": string(looter),
			"item":   grant.ID,
			"name":   grant.Name,
			"from":   string(body),
		})
		if err != nil {
			return nil, fmt.Errorf("marshal taken beat: %w", err)
		}
		if _, err := e.appendBeat(&record.AppendInput{
			At:       at,
			Audience: []MemberID{looter},
			Tags:     map[string]string{"tag": "loot"},
			Payload:  payload,
		}); err != nil {
			return nil, fmt.Errorf("append taken beat: %w", err)
		}
		items = append(items, TakenItem{Member: looter, Grant: grant})
	}
	return items, nil
}

// equipmentForLoot selects deep copies in item id order for both looking and
// taking. A nil gear slice means the looter cannot take equipment from this
// body or it has none; a non-nil empty slice means they chose to leave it all.
// Kept grants retain their authored order and stay on the body when taking.
func (e *Encounter) equipmentForLoot(looter, body MemberID, leave []string) (gear, kept []ItemGrant) {
	taker, bodyRecord := e.members[looter], e.members[body]
	if taker == nil || bodyRecord == nil || taker.Kind != KindPlayer || len(bodyRecord.Equipment) == 0 {
		return nil, nil
	}

	gear = make([]ItemGrant, 0, len(bodyRecord.Equipment))
	for _, grant := range bodyRecord.Equipment {
		if grant.ID != "" && slices.Contains(leave, grant.ID) {
			kept = append(kept, grant)
			continue
		}
		gear = append(gear, cloneItemGrant(grant))
	}
	sort.SliceStable(gear, func(i, j int) bool { return gear[i].ID < gear[j].ID })
	return gear, kept
}

// transferHoldings moves EVERY holding of one member to another — the one
// routine a holding changes hands through (design's "one transfer routine"),
// so Loot and every later caller move things identically.
//
// Each kind moves by what that kind means:
//
//   - AN INTEL RECORD is COPIED to the receiver, and then APPLIED: the
//     record is looked up in the field's intel table and what it reveals is
//     given to them — a door becomes learnDoor plus their own DOOR_REVEALED
//     beat, the reveal path search already owns (P4), reused rather than
//     duplicated. The body keeps holding it too, so the second player to
//     loot the captain learns the way in exactly as the first did.
//     Knowledge is not an object; see holdings.go on why, and on which shelf
//     turns it into one.
//   - A PROP is MOVED to the receiver. Where it physically is does not
//     change: it is already off the floor (`held`), and passing it from one
//     pair of hands to another moves nothing anybody can see. One of it
//     exists, so the body no longer has it. Who saw it is told by the `held`
//     beat, with `from` (rpg-project#1516).
//
// A body with nothing transfers nothing and appends nothing — the empty case
// is not a special case, it is the loop running zero times.
//
// # The record is resolved HERE, not when it was placed
//
// A holding names a record; what the record reveals is read at this moment
// (rpg-project#372, design §3). That is the indirection's whole payoff: the
// stored fact never changes shape, and a second kind of target is a second
// arm of the switch below rather than a migration of everybody's saves.
//
// A record the field does not declare is unreachable here — construction and
// Load both refuse one — so it is skipped rather than guarded, and the load
// trust boundary is where that is enforced.
func (e *Encounter) transferHoldings(from, to MemberID, cause string, at uint64, audience []MemberID) error {
	// EACH PROP MOVED IS TOLD as a hand-over is: the `held` beat naming the new
	// holder and, in `from`, the one it was taken from, in the order the props
	// were held, to whoever saw the loot (rpg-project#1516). A record is not an
	// object and is told as it always was. Before anything moves, so the beat
	// precedes what the thing teaches.
	for _, prop := range e.holdings.propsInHeldOrder(from) {
		if err := e.writeHeldBeat(at, audience, to, prop, from); err != nil {
			return err
		}
	}
	for _, item := range e.holdings.holdingsOf(from) {
		switch {
		case item.record != "":
			if err := e.holdings.holdIntel(to, item.record, cause); err != nil {
				return fmt.Errorf("transfer intel %q: %w", item.record, err)
			}
			if err := e.applyReveals(to, item.record, lootedCause, at); err != nil {
				return err
			}
		case item.prop != "":
			if err := e.holdings.holdProp(to, item.prop, cause); err != nil {
				return fmt.Errorf("transfer prop %q: %w", item.prop, err)
			}
			// A PROP CAN CARRY RECORDS (R6). Looting a body that was
			// holding the scroll teaches what the scroll says, through the
			// same path picking it up off the floor would — one rule about
			// what holding a thing means, not one per way of coming to hold
			// it.
			if err := e.applyPropReveals(to, item.prop, at); err != nil {
				return err
			}
		}
	}
	return nil
}

// lootedCause is the cause a held record's concealment is journalled under —
// picked up, looted, or carried into a mind's presence.
const lootedCause = "looted the way to it"

// applyReveals gives one member what an intel record reveals, a concealment
// journalled under cause: [lootedCause] for a record come to by holding, the
// told cause for one a line's answer landed (passage.go).
//
// ONE ARM PER TARGET, and each arm is a call into the mechanism that already
// owns that kind of knowledge rather than a second copy of it. A door is
// [Encounter.revealDoorTo] — the same path a search's find takes, so there
// is one reveal shape in this composition and Loot is a second WRITER of it
// rather than a second mechanism (design P4).
//
// A record the field does not declare reveals nothing. THIS IS UNREACHABLE
// TODAY and said out loud rather than left for the next reader to work out:
// [NewEncounter] refuses a seeded holder naming an undeclared record,
// [Encounter.Join] refuses one arriving, and [validateHoldingsFacts] refuses
// one in a loaded blob — three doors, all shut. So no test kills a mutant
// that makes this branch resolve to some other record instead, and a
// mutation pass says so.
//
// It stays because the alternative is indexing a map and using the zero
// value: a record that is not there would silently become one that reveals
// nothing at all, which looks exactly like a working record whose door is
// already known. Returning early keeps "not declared" and "nothing to
// reveal" distinguishable in a debugger even though no caller can tell them
// apart.
func (e *Encounter) applyReveals(to MemberID, id IntelID, cause string, at uint64) error {
	rec, declared := e.field.intelByID[id]
	if !declared {
		return nil
	}

	if rec.Reveals.Concealment != "" {
		// Nothing to reveal when the concealment is not this field's — which
		// construction already refused ([validateIntelTargets]) — or when the
		// receiver already knows it. The first clause is the unreachable
		// guard [Encounter.applyReveals]' own doc argues for above: indexing
		// and using the zero value would turn "not declared" into "a secret
		// that reveals nothing", which looks exactly like a working record
		// whose secret is already out.
		c := e.field.concealmentOf(rec.Reveals.Concealment)
		if c == nil || e.world.knowsConcealment(to, c.id) {
			return nil
		}
		if err := e.revealConcealmentTo(to, c, cause, at); err != nil {
			return err
		}
	}

	// A FACT (rpg-project#375, design §3.3): the second kind of thing a
	// record can say, through the one writer of `known:fact` facts — which
	// also notices what the fact turned (flip.go).
	if rec.Reveals.Fact != "" {
		if err := e.learnFact(to, rec.Reveals.Fact, "learned it from record "+id, at); err != nil {
			return err
		}
	}

	return nil
}

// applyPropReveals gives one member everything the records ON A PROP reveal
// (rpg-project#372, R6).
//
// THE RECORDS STAY ON THE PROP. Intel copies rather than moving, so the
// scroll still says what it says after somebody reads it — which is what
// makes handing it on, or dropping it for the next person, work without a
// second mechanism. The prop's records are construction truth
// ([PropInput.Holds]); nothing here writes a holding for them, because a
// member does not hold the SCROLL'S records, they hold the scroll.
//
// Called from the two ways a member comes to hold a prop — [Encounter.Hold]
// off the floor and [Encounter.transferHoldings] off a body — so "holding
// this teaches you that" is one rule rather than one per route.
//
// A prop this field does not have carries nothing, which is unreachable from
// either caller: both resolve the prop before they get here.
//
// EITHER KIND OF PROP (rpg-toolkit#1854), through [field.propHolds]: a
// scroll on a table and a table that IS the scroll teach the same way, and
// which list the author wrote it in is not a rule about reading it.
func (e *Encounter) applyPropReveals(to MemberID, prop PropID, at uint64) error {
	for _, id := range e.field.propHolds(prop) {
		if err := e.applyReveals(to, id, lootedCause, at); err != nil {
			return err
		}
	}

	return nil
}

// isDown asks the participation capability whether one member is down. The
// SAME question [Encounter.noticeDown] asks, through the same seam — what
// "down" means is the rulebook's and never this composition's guess.
func (e *Encounter) isDown(member MemberID) (bool, error) {
	participation, err := e.participationNow()
	if err != nil {
		return false, err
	}
	return participation.down[member], nil
}

// refuseOffTurn is the in-combat rule (design §4.4), shared by Loot and Hold.
//
// Out of combat both verbs are free. 5e gives one free object interaction a
// turn and charges an action past that, and neither verb joins the [Afford]
// enum with a slot until an acceptance scene takes something mid-fight — so
// until then a member whose fight is on the turn clock may do this ON THEIR
// OWN TURN and not otherwise. Named in the design so the first mid-fight take
// is a ruling rather than a surprise.
//
// This is [Encounter.Step]'s turn gate (rpg-toolkit#1169, ADR-0044) verbatim:
// a member on the world clock has no bubble and passes unconditionally; a
// member in one acts through their own turn or waits.
func (e *Encounter) refuseOffTurn(verb string, member MemberID) error {
	bubble, err := e.bubbleFor(member)
	if err != nil && !errors.Is(err, errNotInBubble) {
		return fmt.Errorf("%s: %w", verb, err)
	}
	if bubble == nil {
		return nil
	}
	active, err := bubble.Active()
	if err != nil {
		return fmt.Errorf("%s: %w", verb, err)
	}
	if MemberID(active) != member {
		return fmt.Errorf("%s: member %q: %w", verb, member, ErrNotActive)
	}
	return nil
}

// refuseOutOfReach refuses a member reaching further than Range cells for
// another member, zero meaning adjacent — [Encounter.Interact]'s reach rule,
// shared so the three verbs that reach for something measure it identically.
func (e *Encounter) refuseOutOfReach(verb string, member, target MemberID, reach int) error {
	from, placed := e.canvas.GetEntityPosition(string(member))
	if !placed {
		return fmt.Errorf("%s: member %q: %w", verb, member, ErrBadPlacement)
	}
	to, placed := e.canvas.GetEntityPosition(string(target))
	if !placed {
		return fmt.Errorf("%s: target %q: %w", verb, target, ErrBadPlacement)
	}
	return e.refuseOutOfReachCell(verb, from, to, reach, string(target))
}

// refuseOutOfReachCell is the measurement itself, against a bare cell — the
// half [Encounter.Hold] needs, since a prop is at a cell rather than being an
// entity with a position.
func (e *Encounter) refuseOutOfReachCell(verb string, from, to spatial.Position, reach int, what string) error {
	if reach == 0 {
		reach = 1
	}
	if e.Distance(from, to) > float64(reach) {
		return fmt.Errorf("%s: %s: %w", verb, what, ErrOutOfRange)
	}
	return nil
}
