// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sort"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/play/interrupt"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// AffordInput asks what one member can still declare this turn.
// CastAim asks about an area placement without casting or spending resources.
type CastAim struct {
	DeclarationID string            `json:"declaration_id"`
	Cell          *spatial.Position `json:"cell"`
}

// CastAimPreview reports only currently visible affected members.
type CastAimPreview struct {
	Aim             CastAim    `json:"aim"`
	Available       bool       `json:"available"`
	Why             *Shortfall `json:"why,omitempty"`
	AffectedMembers []string   `json:"affected_members"`
}

type AffordInput struct {
	CastAim *CastAim

	// Session is the session to look inside.
	Session string

	// Member is whose budget is being asked about. Required.
	//
	// THE HOST MUST BIND THIS TO THE AUTHENTICATED CALLER, exactly as
	// [Manager.Where] requires and for the same reason: this package cannot
	// tell who is asking, and a client-supplied ID wired through unchecked
	// turns a caller-scoped budget read into one that answers about anybody.
	Member string
}

// Verb names a seam action [Manager.Afford] can price.
//
// A closed enum owned here rather than a reuse of the rulebook's own action
// vocabulary — a declaration is a question about what THIS SEAM lets a member
// declare, not the currency the rulebook happens to price it in. One verb may
// produce several declarations when several compiled variants exist.
type Verb string

const (
	// VerbAttack is [Manager.Attack]: swinging a weapon at another member.
	VerbAttack Verb = "attack"

	// VerbMove is [Manager.Move]: walking along a path while on the turn
	// clock. Free-roam movement is not priced and so never appears here —
	// see [Manager.Afford]'s own doc.
	VerbMove Verb = "move"

	// VerbActivate is [Manager.Activate]: using a combat ability or feature the
	// character already carries — Dodge, Dash, Disengage, Help, Hide, Rage,
	// Second Wind.
	//
	// One offer per carried ability. A level-1 barbarian gets several of these,
	// and [Slot] is what separates Rage on the bonus shape from Dodge on the
	// action one — they cannot share a row, because Slot is per declaration.
	//
	// Its selector variant is the ability's own ref rather than a sealed
	// string: one verb, seven offers, and the ref is what tells them apart.
	VerbActivate Verb = "activate"

	// VerbCast is [Manager.Cast]: casting a spell the character knows.
	//
	// One offer per KNOWN cantrip or leveled spell this build can actually cast
	// — the sheet's known lists intersected with content carrying a cast
	// profile. A known ref with no profile mints NO ROW rather than a row
	// that would resolve to nothing (design R9, fail closed): a bard who
	// chose Mage Hand and Light is offered no Cast at all, and that is the
	// answer rather than a shorter way of asking again.
	//
	// Its selector variant is the compiled definition, like Attack's and
	// unlike Activate's, because a cast's price and its save DC are both
	// compiled into that definition: a bard whose DC changed between the read
	// and the click has a stale offer, and the selector is what catches it.
	//
	// THE FIRST VERB THAT IS REALLY PAID AT THE DOOR. A spell's whole price is
	// the complete provider-authored definition price, so [Manager.Cast]
	// hands resolution a non-nil Cost, which [Manager.Activate] deliberately
	// does not (design R10).
	VerbCast Verb = "cast"

	// VerbSpeak is [Manager.Speak]: saying one authored line to a creature or
	// a prop (rpg-project#569). The one social verb — it replaced Intimidate
	// and Persuade, which became options whose check lists their skill.
	//
	// One row, targeting a member, priced at the standard action on the turn
	// clock and at nothing on the world clock. Its selector variant is a
	// sealed string like Move's: a line compiles no action definition.
	//
	// THE ROW CARRIES ITS MENU ([Declaration.SpeakOptions]): every line every
	// target offers this speaker, props included, and the request echoes one
	// option id with the target that offered it. Its candidates are the
	// witnesses who offer at least one line — the TARGET must be able to see
	// the actor, the other direction from every other row — with no reach
	// gate beyond sight.
	VerbSpeak Verb = "speak"

	// VerbInteract is [Manager.Interact] done to a prop: one of the prop's
	// things to do (rpg-project#959). NEVER A DECLARATION OF ITS OWN: a
	// prop's things to do are offered on the Speak row beside its lines
	// ([Declaration.InteractOptions]), priced as lines are. It names the
	// verb a waiting check's window resumes.
	VerbInteract Verb = "interact"

	// VerbDeathSave is [Manager.DeathSave]: the explicit saving throw offered
	// only to the active Dying character with this turn's capacity remaining.
	VerbDeathSave Verb = "death_save"

	// VerbEndTurn is [Manager.EndTurn]: ending the member's turn. Like Move it
	// carries no authored action definition, so its declaration selector uses a
	// sealed variant string rather than a serialized [actions.Definition].
	// Spelled here so the declaration selector's verb byte is owned by the seam
	// that prices it, not borrowed from the rulebook's action vocabulary.
	VerbEndTurn Verb = "end_turn"

	// VerbReact is [Manager.React]: answering an open interrupt window with
	// [Take] or [Decline] (rpg-project#316 rung 3; one pause envelope).
	//
	// THE ONE VERB THAT IS NOT ABOUT THIS MEMBER'S TURN. Every other row
	// here is compiled for the active member and gated on the clock saying
	// so; a REACT row exists precisely because it is somebody ELSE's turn —
	// a skeleton is mid-walk and this member is being asked whether they
	// swing at it. So it bypasses the not-your-turn gate rather than passing
	// it, which is the one exception [Manager.Afford]'s early returns carry.
	//
	// One row per open window whose audience is this member: a step can ask
	// several people (ruling R3), and one person can be asked about several
	// steps in a row. Its selector variant is the window's own id.
	//
	// The two answers are NOT on the row: every window is take-or-decline.
	// What a Take may carry is the row's [Declaration.Options] — the offer's
	// own choices — and what it costs is the row's [Declaration.Cost], the
	// price the pause states.
	VerbReact Verb = "react"
)

// Slot names which of a turn's three economy shapes a [Declaration] draws
// from, mirroring the vocabulary a UI already has buttons for — the same four
// values character.EconomySlot carries (action_economy_types.go), spelled
// here rather than imported across the seam (S2).
//
// It answers a narrower question than "what does this cost." A declaration
// that lights none of the three shapes is not thereby free — see SlotNone.
type Slot string

const (
	// SlotNone is a declaration that draws no per-turn slot: nothing to light
	// on an action, bonus action or reaction shape. NOT the same claim as
	// "costs nothing" — Extra Attack's second swing spends a banked attack
	// and lights no shape at all, and Affordable can still be false for it
	// once that bank runs out.
	SlotNone Slot = ""
	// SlotAction draws the standard action.
	SlotAction Slot = "action"
	// SlotBonus draws the bonus action.
	SlotBonus Slot = "bonus"
	// SlotReaction draws the reaction.
	SlotReaction Slot = "reaction"
)

// DeathSaveRef identifies the explicit tabletop roll without overloading an
// attack or ability identity.
type DeathSaveRef struct {
	// Name is the provider-authored display name of the saving throw.
	Name string `json:"name"`
}

// CostComponent is one provider-authored display component of a declaration's
// price. It is copied from the same spend profile execution charges, but is not
// authorization: execution regenerates and revalidates the offer.
type CostComponent struct {
	// Currency is the generic kind consumed; private rulebook keys never cross.
	Currency Currency `json:"currency"`
	// Needed is the number of units required.
	Needed int `json:"needed"`
	// Label is the provider-authored resource display name, when a generic
	// charge needs one.
	Label string `json:"label,omitempty"`
}

// FootprintShape names a provider-authored two-dimensional outline. It is
// presentation, not a covered-cell or affected-member calculation.
type FootprintShape string

const (
	// FootprintShapeRadius is a circle whose SizeFeet is its radius.
	FootprintShapeRadius FootprintShape = "radius"

	// FootprintShapeBox is an equal-width-and-depth floor outline whose
	// SizeFeet is one full edge, not a half-extent. It declares no height.
	FootprintShapeBox FootprintShape = "box"

	// FootprintShapeTriangle is equilateral with SizeFeet altitude and a caster-centre tip.
	FootprintShapeTriangle FootprintShape = "triangle"
)

// FootprintOrigin says how a provider-authored outline is placed relative to
// the caster. It does not identify affected creatures or grant targeting
// permission.
type FootprintOrigin string

const (
	// FootprintOriginCaster centres a radius footprint on the caster's cell.
	FootprintOriginCaster FootprintOrigin = "caster"

	// FootprintOriginCasterEdge places a box's near-edge midpoint on the
	// caster cell's boundary along the bearing toward the aimed cell.
	FootprintOriginCasterEdge FootprintOrigin = "caster-edge"

	// FootprintOriginPoint centres the footprint on the selected map cell.
	FootprintOriginPoint FootprintOrigin = "point"
)

// Footprint is seam-owned area presentation copied from the provider's cast
// content. It says where an outline goes, never who the cast catches.
// Consumers may place and draw it but must not derive affected cells, targets,
// exclusions, obstruction, or legality from it.
type Footprint struct {
	// Shape is the provider-authored outline kind.
	Shape FootprintShape `json:"shape"`

	// SizeFeet is the positive provider-authored extent in feet: a radius for
	// FootprintShapeRadius or one full edge for FootprintShapeBox.
	SizeFeet int `json:"size_feet"`

	// Origin is how the outline is anchored relative to the caster.
	Origin FootprintOrigin `json:"origin"`
}

// Declaration is one server-compiled action/cost variant a member could
// still declare this turn, and whether every gate applicable to it currently
// passes. Mirrors the merged proto's Declaration (rpg-project#272/273).
//
// DECLARATIONS, NOT REMAINING CURRENCIES — Kirk's ruling on rpg-toolkit#1138:
// "backend tells dumb client what it can do." A read that answered
// {action:0, bonus:1} would still hand a client the raw ledger and trust it to
// know that a swing costs an action and that Extra Attack banks capacity —
// which is the D&D-in-the-client violation the economy exists to prevent, only
// moved one read earlier. A Declaration answers the question a client actually
// has, CAN I DO THIS, and keeps the arithmetic where it has always lived:
// server-side, behind [combat.SpendProfile]. See
// docs/adr/0042-afford-answers-in-declarations-not-currencies.md.
//
// ONE DECLARATION PER COMPILED OFFER — which is NOT one per verb, and was
// never quite the same claim.
//
// [VerbActivate] contributes one declaration per carried ability. [VerbAttack]
// contributes the main-hand swing and, after a qualifying Attack action, its
// granted bonus-slot variant: an Unarmed Strike from Martial Arts or the
// off-hand weapon from two-weapon fighting. A consumer that indexes
// declarations BY VERB, or treats a second row for a verb as a producer defect,
// is reading a coincidence as a contract.
//
// It is still not one declaration per TARGET: each Attack declaration carries
// its own candidate universe, with target-specific availability on each row.
// The client renders availability, identity, target kind, and candidates
// verbatim and never derives game rules; every verb regenerates the selected
// offer before execution.
//
// [VerbDeathSave] contributes one no-target declaration only for the active
// Dying character while the provider reports this turn's capacity available.
type Declaration struct {
	// Verb is which seam action this prices.
	Verb Verb `json:"verb"`

	// Slot is which economy shape this declaration would spend, or SlotNone.
	// Read off the SAME SpendProfile the door would charge — never a second
	// table asserting what a verb "usually" costs — so a class table changing
	// what an action buys changes this automatically.
	Slot Slot `json:"slot"`

	// Available is whether every gate applicable to this verb currently
	// passes. NO OMITEMPTY: false is an ANSWER, not an absence — the same
	// false-vs-absent law every other bool at this seam keeps (types.go).
	// Absence of the question is instead Declarations being empty, on the
	// world clock, where the economy does not apply at all.
	//
	// For Attack, Available requires the global budget gate AND at least one
	// candidate in reach; the global budget reason takes precedence over the
	// no-target-in-reach reason at the declaration level. For Move, Available
	// is whether any step at all is still possible. For EndTurn, Available is
	// the clock/turn gate alone.
	Available bool `json:"available"`

	// Remaining is how much of this verb's own currency is left, in the
	// currency's natural unit — feet, for Move (rpg-toolkit#1169).
	//
	// PRESENT ONLY FOR VERB_MOVE. Attack, Activate, DeathSave, and EndTurn
	// carry no such number, so the field is nil for them. A POINTER, not an
	// omitted zero: false-vs-absent for an int (types.go's law, generalised) —
	// Remaining:0 is a real answer
	// (nothing left this turn) and must not collide with "this verb carries no
	// such number at all".
	Remaining *int `json:"remaining,omitempty"`

	// Why is the structured reason this declaration is unavailable, present
	// if and only if Available is false — the same presence law Remaining
	// keeps for "this verb carries no such number": absence beside Available
	// true is itself the answer ("nothing ran out"). Carries the reason and
	// the figures a UI acts on; the server owns refusal precedence. For
	// Attack, NoBudget takes precedence over NoTargetInReach at the
	// declaration level, and NoTargetInReach does not remove candidate rows.
	Why *Shortfall `json:"why,omitempty"`

	// ID is the opaque deterministic selector for this current compiled
	// offer. Non-empty on every compiled Attack, Activate, DeathSave,
	// turn-clock Move, and EndTurn declaration; empty on an early per-verb
	// blocker. The client echoes it and never parses it.
	ID string `json:"id"`

	// Attack is the sole public Attack identity. Present on every compiled
	// Attack declaration — including one disabled by budget or target gates,
	// which still carries its compiled ref — and absent for Activate,
	// DeathSave, Move, EndTurn, and early per-verb blockers.
	Attack *AttackRef `json:"attack,omitempty"`

	// Ability is the sole public activation identity, present on every
	// compiled Activate declaration — including one disabled by a budget,
	// charge or feature gate — and absent for Attack, DeathSave, Move, EndTurn,
	// and every early per-verb blocker. The same presence law [Declaration.Attack]
	// keeps, for the same reason.
	Ability *AbilityRef `json:"ability,omitempty"`

	// DeathSave is present only on a compiled Death Save declaration.
	DeathSave *DeathSaveRef `json:"death_save,omitempty"`

	// Reaction is the sole public reaction identity, present on every
	// compiled [VerbReact] declaration and absent from every other row —
	// the same presence law [Declaration.Attack] keeps.
	//
	// It names WHAT the member is being asked to react with, so a dock can
	// say "Opportunity Attack" rather than "React", and so the button and
	// the struck beat that follows it name the same thing.
	Reaction *ReactionRef `json:"reaction,omitempty"`

	// Spell is the sole public cast identity, present on every compiled
	// [VerbCast] declaration — including one disabled by budget or target
	// gates, which still carries its compiled ref — and absent from every
	// other row. The same presence law [Declaration.Attack] keeps.
	//
	// It names WHICH SPELL this row casts, so a dock can say "Bane" rather than
	// "Cast": one verb compiles one offer per castable known entry, exactly as
	// Activate compiles one per carried ability, and the
	// verb alone cannot tell them apart.
	Spell *SpellRef `json:"spell,omitempty"`

	// TargetKind follows the fixed mapping Attack -> TargetMember, Move ->
	// TargetPath, DeathSave -> TargetNone, and EndTurn -> TargetNone. Activate
	// is ability-defined: Help uses TargetMember and every other currently
	// supported ability uses TargetNone. A blocker keeps the shape known at
	// its compilation point even with empty candidates.
	TargetKind TargetKind `json:"target_kind"`

	// Candidates is every member in the ruled candidate universe exactly
	// once, including unavailable targets and their server-authored
	// reasons. ShortfallNoTargetInReach does not remove these rows. Empty
	// (non-nil) for Move, DeathSave, EndTurn, and early per-verb blockers.
	Candidates []TargetCandidate `json:"candidates"`

	// MinTargets and MaxTargets are provider-authored bounds for the ordered
	// target list. They are zero on declarations that do not expose bounds.
	MinTargets int `json:"min_targets"`
	MaxTargets int `json:"max_targets"`

	// Options is the menu this row offers when the spell declares one, in the
	// content's own order — which is the order a picker draws. Empty on every
	// row that offers no choice, which is every verb but Cast and every spell
	// but Command today.
	//
	// Present and empty mean different things to the caller in exactly one
	// respect: a row listing options REQUIRES one back in CastInput.Option and
	// a row listing none REFUSES one. That is the same shape [TargetKind]
	// already has for the aimed cell — the offer says what the request must
	// bring — rather than a second selector the client assembles.
	Options []CastOption `json:"options,omitempty"`

	// SpeakOptions is the Speak row's menu: one row per (target, line) pair
	// across every creature that can see the speaker and every prop they can
	// address, in target order and then the author's order (rpg-project#569).
	// Present only on a [VerbSpeak] declaration; nil on every other row and
	// on a Speak blocker that compiled nothing.
	//
	// A ROW LISTING LINES REQUIRES ONE BACK: [SpeakInput.OptionID] with the
	// row's own target. A compiled Speak row with an empty menu is
	// unavailable, and Why says why — nobody can see you, or nothing here has
	// a line for you ([ShortfallNoOption]).
	//
	// NOT [Declaration.Options], which is the cast menu and a different
	// shape: a cast option is a word for one spell, a speak option is a line
	// a TARGET offers, and the target travels with it.
	SpeakOptions []SpeakOptionRow `json:"speak_options,omitempty"`

	// InteractOptions are the things to do on the props this member can
	// reach (rpg-project#959): one row per (prop, option) whose kind is to
	// do, beside the props' lines in SpeakOptions, priced with them — a
	// checked thing on the action row, a plain one on the free row. The
	// same probe law: a prop the door would refuse, a hidden one not yet
	// known included, is never offered. A row requires
	// [InteractInput.Prop], OptionID and Revision back through
	// [Manager.Interact]. Present only on a [VerbSpeak] declaration.
	InteractOptions []InteractOptionRow `json:"interact_options,omitempty"`

	// Cost is generic provider-authored display data copied from the executable
	// spend profile. Private resource keys never cross this seam.
	Cost []CostComponent `json:"cost"`

	// Footprint is provider-authored area presentation. It is present on every
	// compiled area offer, including an unavailable one, and absent on non-area
	// offers and early blockers that compiled no content. Absence is not a
	// zero-sized footprint, and consumers must not infer one from Spell or
	// TargetKind.
	//
	// This is display data, not cast input or an affected-cell preview. The
	// client still sends the existing selector/reference inputs, and the engine
	// remains the only source of coverage, exclusions, obstruction, and
	// legality.
	Footprint *Footprint `json:"footprint,omitempty"`

	// StatusRows are the actor's own statuses' answers to the action with no
	// target chosen (rpg-project#520, session-plan P5); a candidate's that
	// differ ride [TargetCandidate.StatusRows]. Present only on a compiled
	// Attack and on a compiled Cast that makes a spell attack — an
	// unavailable one included, because availability and applicability are
	// independent. Empty on every other declaration, on a blocker, off turn
	// and while a window is frozen. Rows never grant or refuse the action
	// and are not selector material.
	StatusRows []StatusPreviewRow `json:"status_rows,omitempty"`

	// Information is what the action IS, for the card a player reads before
	// committing: its owner's prose and its base facts rendered as label and
	// value rows (provider-design R10, R12, R14). Attached in Afford alone,
	// after every gate and selector is settled, so it never changes
	// Available, Why, ID, Candidates or Effects and is never selector
	// material. Nil when the action has neither prose nor facts; nothing is
	// synthesised from a ref, an id or a name.
	Information *ActionInformation `json:"information,omitempty"`
}

// ActionInformation is one declaration's information: the noun owner's
// authored description and its base facts, each fact rendered once, here, as
// a label and value row. A host copies both and never re-derives either.
type ActionInformation struct {
	// Description is the owner's prose verbatim. Empty when it has none.
	Description string `json:"description,omitempty"`

	// Details are the rendered base facts, in the renderer's fixed order.
	// Empty when the action states none.
	Details []ActionInformationDetail `json:"details,omitempty"`
}

// ActionInformationDetail is one rendered fact — "Base damage" / "1d8 + STR
// modifier (+3) · Bludgeoning".
type ActionInformationDetail struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// AffordOutput is what one member can still declare this turn.
type AffordOutput struct {
	CastAim *CastAimPreview `json:"cast_aim,omitempty"`
	// Clock is which kind of time the member is in. ClockWorld offers
	// actions priced in rounds rather than turn currency.
	Clock ClockKind `json:"clock"`

	// Declarations is one entry per compiled OFFER — one per current Attack
	// variant, one each for Move and EndTurn, one per activatable thing the
	// member carries, and one DeathSave when eligible. An empty list is an
	// answer, not an omission. A non-Go client must read "declarations": [],
	// not a missing key that reads as "the server didn't say".
	Declarations []Declaration `json:"declarations"`
}

// Afford reports the current compiled Attack, Move, Activate, DeathSave, and
// EndTurn offers for one active turn member. Activate compiles one per thing the
// member carries; Attack compiles its main-hand variant and any granted bonus-
// attack variant; DeathSave appears only for an eligible active Dying character.
// Each offer carries an opaque selector execution must echo.
// Move reports Remaining rather than a fixed price because a walk's cost
// depends on a path this read is never given. On the world clock the same
// rows compile for Attack, Activate and Cast, priced in rounds of the world
// ([SlotNone], no turn-currency shortfall; rpg-project#785), beside Speak's
// own world-clock row; Move, EndTurn and Death Save are turn-clock rows.
//
// # The gap this closes
//
// Without this read a turn UI has exactly two options: offer every button and
// discover refusals after clicks, or re-derive 5e's economy and target rules
// client-side. The latter is the Boundary Rule violation this seam exists to
// prevent. See rpg-toolkit#1138.
//
// # A declaration, not the remaining currencies
//
// Kirk's ruling: "backend tells dumb client what it can do." Reporting
// {action:0, bonus:1} would still make the client know a swing costs an
// action and that Extra Attack banks capacity — the rule would have leaked
// through the very read meant to keep it server-side. So this returns
// [Declaration]s — can-or-cannot, per verb — carrying [Slot] so a client can
// light the action/bonus/reaction shapes it already draws without knowing WHY
// any of them are lit. See docs/adr/0042-afford-answers-in-declarations-not-currencies.md.
//
// # The same price Attack pays, never a second copy of it
//
// [Manager.compileOffersFor] assembles and prices each current Attack variant,
// clones its actual SpendProfile into Definition.Cost before hashing it, and
// asks [combat.CanPay] against the same readied sheet execution will regenerate.
// It gathers and strictly preflights one raw resolution cast shared by those
// variants. Attack then selects and reuses the chosen definition, price, sheet,
// target preflight, and exact raw cast without refetching participants. Move likewise
// reuses its compiled readied sheet; EndTurn compiles from the clock alone.
//
// # The full current gate
//
// The clock-active comparison precedes every sheet load and blocks every
// ordinary verb; a non-active member receives no Death Save declaration.
// Downed and unreadable dependencies are then applied per verb: Attack
// and Move need a standing, readable actor; Attack additionally needs every
// resolution participant to load and attach strictly; EndTurn needs only its
// real clock gate. An unreadable candidate keeps its row with Unreadable, while
// an unreadable cast dependency disables Attack globally without erasing other
// candidate reach facts. Candidate and budget failures keep a compiled Attack
// with a selector and exact reasons, but mark it unavailable; execution treats
// an echoed now-unavailable selector as [ErrStaleDeclaration].
//
// # Reads, and reads only
//
// No new state, no new gate. [Manager.priceSwing] "readies" a cold sheet's
// turn as a side effect of pricing it — see its own doc — and here that
// mutation lands on a character this call loaded for itself and hands to
// nobody: never adopted, never passed to [Manager.saveDirty], never reaching a
// repository. A save happens exactly as often from this verb as from any
// other read: never. TestAffordSavesNothing pins it the way
// TestARefusedSwingWritesNothing pins the same claim for a refused swing.
//
// Returns ErrNilInput, ErrNoSessionID, ErrNoMemberID, ErrNoSession,
// ErrNoEncounter, or ErrNoMember if the member is not in this encounter.
// Missing/unreadable actor sheets and attacks are projected as per-verb
// Unreadable blockers rather than failing the whole read. Missing/unreadable
// resolution participants make the compiled Attack unavailable; target
// candidates carry their own Unreadable reason and non-target dependencies
// produce the declaration-level one. Returns ErrBadCost if
// the rulebook cannot compile this member's own price. Returns a wrapped error
// when a live candidate holds no position in the roster: a live-sight holding
// whose subject the encounter no longer places is an internal inconsistency
// this read fails closed on rather than silently omitting the candidate.
func (m *Manager) Afford(ctx context.Context, in *AffordInput) (*AffordOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("afford: %w", ErrNilInput)
	}
	release, lockErr := m.acquireSession(ctx, in.Session)
	if lockErr != nil {
		return nil, lockErr
	}
	defer release()
	if in.Member == "" {
		return nil, fmt.Errorf("afford: %w", ErrNoMemberID)
	}

	data, err := m.loadSessionData(ctx, in.Session)
	if err != nil {
		return nil, fmt.Errorf("afford: %w", err)
	}
	enc, err := m.loadCurrent(ctx, data)
	if err != nil {
		return nil, fmt.Errorf("afford: %w", err)
	}

	// The ledger, read the same way every write verb reads it and with the
	// same trust boundary: a stored ledger this build could not have written
	// is a refusal, not a repair.
	ledger, err := interrupt.LoadLedger(data.Windows)
	if err != nil {
		return nil, fmt.Errorf("afford: session %q: %w: %v", in.Session, ErrInvalidSession, err)
	}
	open, err := ledger.Open()
	if err != nil {
		return nil, fmt.Errorf("afford: %w: %v", ErrInvalidSession, err)
	}

	clock, err := enc.ClockOf(&encounter.ClockOfInput{Member: encounter.MemberID(in.Member)})
	if err != nil {
		return nil, fmt.Errorf("afford: %w", translate(err))
	}

	// A WINDOW IS OPEN, checked BEFORE either clock gate below and answered
	// instead of them.
	//
	// This used to run only after confirming a turn clock, on the reasoning
	// that a window is posed inside a fight. Guidance's check-offer window
	// (docs/ideas/cleric/plan.md) broke that: Unlock poses one to a member
	// trying a lock OUTSIDE combat, on the world clock, and that member still
	// needs their REACT row — a world-clock return above this point would
	// silently drop the one open question they have. So the check now runs
	// UNCONDITIONALLY, with the clock already in hand to report honestly and
	// to decide which OTHER rows (if any) accompany the window.
	//
	// For a turn-clock member the original reasoning still holds: it is
	// somebody ELSE's turn by construction — a skeleton is mid-walk — so the
	// not-your-turn gate below would refuse the one declaration this member
	// most needs to see, and would refuse it with the wrong reason. While the
	// freeze holds, EVERY other verb for EVERY member is unavailable with
	// [ShortfallWindowOpen], because every other verb is refused with
	// ErrWindowOpen at its own door. A world-clock member has no such verbs to
	// mark unavailable — the economy never applied to them — so their frozen
	// panel is the window alone.
	//
	// A WAITING CHECK IN FREE ROAM HOLDS ONLY THE MEMBER IT ASKS
	// (rpg-project#989, [freezesTable]): everybody else gets the whole panel,
	// and the member asked gets the frozen one, because every verb of theirs
	// but a walk, an exit and the answer is refused while their roll waits.
	if len(tableFreezers(enc, open)) > 0 || slices.ContainsFunc(open, func(w interrupt.Window) bool {
		return string(w.Audience) == in.Member
	}) {
		return affordWhileFrozen(in.Session, in.Member, open, ClockKind(clock.Kind))
	}

	// THE WORLD CLOCK OFFERS THE BAR (rpg-project#785, R1). The front room
	// goblin's R3 (rpg-project#457) brought the social verb to free roam; the
	// "and nothing else" that followed it was this function's line, not the
	// ruling's, and Kirk's direction replaced it: "our bar should be available
	// to us. if i want to cast a spell I should be able to."
	//
	// So every verb the turn clock compiles is compiled here, by the same
	// code, from the same sheet, with the same candidates, options, effect
	// rows and information, and availability decided by each verb's own facts
	// (range, target, sheet). What differs is the price: one round of the
	// world per action, which the encounter charges when the deed lands. The
	// rows say so with [SlotNone] and no turn-currency shortfall
	// ([worldPriced]); a spell slot or a rage is still the sheet's own and is
	// still shown and spent.
	//
	// Move is not a row: free-roam movement takes no declaration id (move.go
	// refuses one) and the dock's floor click is the Move. EndTurn and Death
	// Save are a turn's own and have no world-clock meaning. Speak keeps its
	// own world-clock row, unpriced, with a speaking hint from the loaded sheet.
	world := ClockKind(clock.Kind) != ClockTurn

	// NOT YOUR TURN, checked FIRST and cheaply — clock.Active is already in
	// hand, no sheet touched — the same precedence Move's own gate keeps
	// (Copilot's finding on #1171: the clock is asked before anything is
	// loaded, so a refusal this early never reads a sheet at all). The
	// same clock-active comparison Attack's own gate makes
	// (rpg-toolkit#1010/#249) — announced here BEFORE a caller ever tries
	// the verb, which is Afford's whole point. NotYourTurn blocks ALL THREE
	// verbs the same way, so the sheet is never loaded for a member whose
	// turn it is not.
	if !world && string(clock.Active) != in.Member {
		notYourTurn := Shortfall{Reason: ShortfallNotYourTurn, Text: "not your turn"}
		return &AffordOutput{Clock: ClockTurn, Declarations: []Declaration{
			describedBlocker(VerbAttack, TargetMember, notYourTurn),
			describedBlocker(VerbMove, TargetPath, notYourTurn),
			// ONE Activate row, not seven. A member whose turn it is not
			// cannot activate ANY of them, and the reason is identical for
			// every one — so seven rows would be seven copies of "not your
			// turn" and a panel that looks like it has choices.
			describedBlocker(VerbActivate, TargetNone, notYourTurn),
			// ONE Cast row for the same reason there is one Activate row: a
			// member whose turn it is not can cast none of what they know,
			// and the reason is identical for every known spell.
			describedBlocker(VerbCast, TargetNone, notYourTurn),
			describedBlocker(VerbSpeak, TargetMember, notYourTurn),
			describedBlocker(VerbEndTurn, TargetNone, notYourTurn),
		}}, nil
	}

	// Attack, Move, Activate, and Death Save compile from one strict actor
	// snapshot. loadActorSheet
	// asks combat.IsDown on that loaded sheet before reading any offer
	// material, so the blocker and the declaration cannot disagree across two
	// repository reads. EndTurn remains clock-only when that actor is downed or
	// unreadable.
	verbs := []Verb{VerbAttack, VerbMove, VerbActivate, VerbCast, VerbSpeak, VerbDeathSave, VerbEndTurn}
	if world {
		verbs = []Verb{VerbAttack, VerbActivate, VerbCast}
	}
	game, err := m.statusesGame(ctx, data)
	if err != nil {
		return nil, fmt.Errorf("afford: %w", err)
	}
	actor := m.loadActorSheet(ctx, in.Member, game)
	offers, err := m.compileOffersFor(ctx, enc, data, in.Session, in.Member, clock, actor, verbs...)
	if err != nil {
		return nil, fmt.Errorf("afford: %w", err)
	}
	// EVERY ATTACK ROW IS DESCRIBED AS IT WILL BE ROLLED (rpg-project#2061):
	// resolution wields each compiled Attack's definition the way the strike
	// will, and both readers below (its effect rows and its information)
	// read that answer. Selectors and gates are settled already; nothing
	// here changes an offer.
	if err := wieldAttackOffers(ctx, actor, game, offers); err != nil {
		return nil, fmt.Errorf("afford: %w", err)
	}
	// EFFECT ROWS, HERE AND NOWHERE ELSE (rpg-project#520). Every gate and
	// selector above is settled before a row exists, and no execution caller
	// of compileOffersFor attaches them, so a row can describe an action but
	// never refuse, alter or select one. The sheet is the one compiled from.
	if err := attachEffects(&attachEffectsInput{
		Encounter: enc, Member: in.Member, Actor: actor.sheet, Offers: offers, Game: game,
	}); err != nil {
		return nil, fmt.Errorf("afford: %w", err)
	}
	// INFORMATION, HERE AND NOWHERE ELSE, beside the effect rows and for
	// their reason: it is attached after every gate and selector is settled,
	// so it describes an action and never changes one (information.go).
	if err := attachInformation(&attachInformationInput{Offers: offers}); err != nil {
		return nil, fmt.Errorf("afford: %w", err)
	}

	declarations := make([]Declaration, 0, len(offers)+1)
	for _, o := range offers {
		declaration := o.declaration
		if world {
			if declaration, err = worldPriced(declaration); err != nil {
				return nil, fmt.Errorf("afford: %w", err)
			}
		}
		declarations = append(declarations, declaration)
	}
	kind := ClockTurn
	if world {
		kind = ClockWorld
		if actor.err != nil {
			// The sheet that cannot be read blocks Speak as it blocks every
			// other verb: the menu reads the speaker's own sight, which
			// would fail the panel at the very read the blocker answers.
			declarations = append(declarations, describedBlocker(VerbSpeak, TargetMember, Shortfall{
				Reason: ShortfallUnreadable,
				Text:   fmt.Errorf("member %q: %w: %v", in.Member, ErrBadCharacter, actor.err).Error(),
			}))
		} else {
			speak, err := m.speakRowOnTheWorldClock(ctx, enc, data, in.Session, in.Member, actor.sheet)
			if err != nil {
				return nil, fmt.Errorf("afford: %w", err)
			}
			declarations = append(declarations, speak...)
		}
	}
	sortDeclarations(declarations)
	preview, err := previewCastAim(enc, in.Member, in.CastAim, offers)
	if err != nil && !errors.Is(err, errNoPreview) {
		return nil, fmt.Errorf("afford aim: %w", err)
	}
	return &AffordOutput{Clock: kind, Declarations: declarations, CastAim: preview}, nil
}

// blockedDeclaration is the shape every early per-verb blocker emits:
// available false, why present, empty id, absent attack, empty candidates,
// and the fixed target kind for the verb. It never carries a selector id or an
// AttackRef — those belong to a compiled offer, and a blocker has not
// compiled one.
//
// IT CARRIES NO INFORMATION, because compileOffersFor wraps it for its
// unreadable, sheetless and downed branches, and every execution verb selects
// from those offers: information is attached in Afford alone. Afford's own
// compiled blockers are described by attachInformation like any other offer;
// its two early lists use [describedBlocker].
func blockedDeclaration(verb Verb, kind TargetKind, why Shortfall) Declaration {
	return Declaration{
		Verb:       verb,
		Slot:       SlotNone,
		Available:  false,
		Why:        &why,
		ID:         "",
		TargetKind: kind,
		Candidates: []TargetCandidate{},
	}
}

// describedBlocker is [blockedDeclaration] for Afford's two early returns —
// not your turn, and a window open — which compile nothing and are read by
// no execution path. A session-owned verb still says what it is, since its
// prose is session's own and needs nothing compiled. A blocked Attack,
// Activate or Cast carries none: its prose belongs to a definition the
// blocker never compiled.
func describedBlocker(verb Verb, kind TargetKind, why Shortfall) Declaration {
	declaration := blockedDeclaration(verb, kind, why)
	declaration.Information = sessionVerbInformation(verb)
	return declaration
}

// currencyOfSlot maps a lit shape onto the ledger word a NoBudget shortfall
// names — the same three values Slot and Currency coincide on (types.go's
// own note on why they are still two enums).
func currencyOfSlot(slot Slot) Currency {
	switch slot {
	case SlotAction:
		return CurrencyAction
	case SlotBonus:
		return CurrencyBonus
	case SlotReaction:
		return CurrencyReaction
	default:
		return ""
	}
}

// payShortfall carries the presentation and any typed refusal for selecting
// the row anyway. The error itself never enters the public declaration.
type payShortfall struct {
	Shortfall
	refusal error
}

func heldShortfall(refusal error) Shortfall {
	return Shortfall{Reason: ShortfallHeld, Text: refusal.Error()}
}

// shortfallForPay determines the structured reason a compiled price could
// not be paid, read off the SAME ledger state combat.Pay's own check
// consults — SlotsLeft/CapacityLeft, never by parsing the text Pay's error
// carries (rpg-toolkit#1010) — and counted as that check counts: a price
// that does not validate is unreadable, never short, and a capacity the
// price itself banks ([combat.SpendProfile.Grants]) counts beside what is
// left of it.
//
// Checks follow the profile's generic currency groups. A slot is reported only
// when that slot is actually short; a definition with its action intact and
// its pool exhausted therefore reports labelled charges rather than a
// misleading action shortfall.
func shortfallForPay(sheet *character.Character, profile *combat.SpendProfile, game *status.Game) payShortfall {
	if profile == nil {
		return payShortfall{Shortfall: Shortfall{Reason: ShortfallNoBudget, Text: "action cannot be paid for"}}
	}
	// A PRICE THE RULEBOOK REFUSES IS NOT SHORT OF ANYTHING (rpg-toolkit#3287):
	// the gate validates before it counts, so a price that does not validate
	// (one paying a spend wholly from its own grant, charging nothing else) is
	// a price nobody can be charged, said in the rulebook's words.
	if err := profile.Validate(); err != nil {
		return payShortfall{
			Shortfall: Shortfall{Reason: ShortfallUnreadable, Text: err.Error()},
			refusal:   fmt.Errorf("%w: %v", ErrBadCost, err),
		}
	}

	for _, entry := range []struct {
		slotKey  coreCombat.ActionType
		currency Currency
	}{
		{coreCombat.ActionStandard, CurrencyAction},
		{coreCombat.ActionBonus, CurrencyBonus},
		{coreCombat.ActionReaction, CurrencyReaction},
	} {
		needed := profile.Slots[entry.slotKey]
		// A REACTION A STATUS TAKES is greyed with what takes it, slot left
		// or not: the price door refuses it (resolution.ErrCannotReact), and
		// the sheet's slot count does not fold it in.
		if entry.slotKey == coreCombat.ActionReaction && needed > 0 && game != nil {
			if why := wordReactShortfall(sheet, game); why != nil {
				return payShortfall{Shortfall: *why}
			}
		}
		if left := sheet.SlotsLeft(entry.slotKey); left < needed {
			if refusal := wordActShortfall(sheet, game); refusal != nil {
				return payShortfall{Shortfall: heldShortfall(refusal), refusal: refusal}
			}
			return payShortfall{Shortfall: slotShortfall(sheet, entry.slotKey, entry.currency, needed)}
		}
	}

	// A price may spend what the same price banks (rpg-project#2060): the
	// Attack action's first swing spends an attack its own action banks, so
	// what it banks of a key counts beside what is left, as the gate counts
	// it ([combat.Shortfall]).
	for _, key := range slices.Sorted(maps.Keys(profile.Capacity)) {
		amount := profile.Capacity[key]
		if left := sheet.CapacityLeft(key) + profile.Grants[key]; left < amount {
			if combat.IsActionBankedCapacity(key) {
				if refusal := wordActShortfall(sheet, game); refusal != nil {
					return payShortfall{Shortfall: heldShortfall(refusal), refusal: refusal}
				}
			}
			return payShortfall{Shortfall: Shortfall{
				Reason: ShortfallNoBudget, Needed: amount, Left: left,
				Text: fmt.Sprintf("%s: %d needed, %d left", key, amount, left),
			}}
		}
	}

	poolKeys := make([]coreResources.ResourceKey, 0, len(profile.Pools))
	for key := range profile.Pools {
		poolKeys = append(poolKeys, key)
	}
	sort.Slice(poolKeys, func(i, j int) bool { return poolKeys[i] < poolKeys[j] })
	for _, key := range poolKeys {
		amount := profile.Pools[key]
		if left := sheet.PoolLeft(key); left < amount {
			if key == combat.CoinPool {
				// COIN IS THE WALLET, NOT A CHARGE: the figures are copper, the
				// words are the wallet's own.
				return payShortfall{Shortfall: Shortfall{
					Reason: ShortfallNoBudget, Currency: CurrencyCoin,
					Needed: amount, Left: left,
					Text: fmt.Sprintf("coin: %s needed, %s left", coinWords(amount), coinWords(left)),
				}}
			}
			label, ok := resources.DisplayName(key)
			if !ok {
				label = "charges"
			}
			return payShortfall{Shortfall: Shortfall{
				Reason: ShortfallNoBudget, Currency: CurrencyCharges,
				Needed: amount, Left: left,
				Text: fmt.Sprintf("%s: %d needed, %d left", label, amount, left),
			}}
		}
	}
	for _, key := range slices.Sorted(maps.Keys(profile.Requires)) {
		if combat.IsActionBankedCapacity(key) && sheet.CapacityLeft(key) < profile.Requires[key] {
			if refusal := wordActShortfall(sheet, game); refusal != nil {
				return payShortfall{Shortfall: heldShortfall(refusal), refusal: refusal}
			}
		}
	}
	return payShortfall{Shortfall: Shortfall{Reason: ShortfallNoBudget, Text: "action cannot be paid for"}}
}

// slotShortfall reads one per-turn slot's own state into a Shortfall —
// currencyOfSlot's figures, filled in.
func slotShortfall(sheet *character.Character, slotKey coreCombat.ActionType, currency Currency, needed int) Shortfall {
	left := sheet.SlotsLeft(slotKey)
	return Shortfall{
		Reason: ShortfallNoBudget, Currency: currency, Needed: needed, Left: left,
		Text: fmt.Sprintf("%s: %d needed, %d left", slotKey, needed, left),
	}
}

// slotOf reads which of a turn's three slots a compiled price draws from, if
// any — the same map [combat.Pay] would charge, never a second table
// asserting what a verb "usually" costs. A profile with none of the three
// keys a turn holds answers SlotNone: it may still draw capacity (a banked
// swing Extra Attack already bought) without lighting a shape a client draws
// for action, bonus or reaction.
func slotOf(p *combat.SpendProfile) Slot {
	if p == nil {
		return SlotNone
	}
	switch {
	case p.Slots[coreCombat.ActionStandard] > 0:
		return SlotAction
	case p.Slots[coreCombat.ActionBonus] > 0:
		return SlotBonus
	case p.Slots[coreCombat.ActionReaction] > 0:
		return SlotReaction
	default:
		return SlotNone
	}
}

// affordWhileFrozen is the whole answer for one member while an interrupt
// window is open anywhere in the fight: their own REACT rows, and every other
// verb marked unavailable for the reason it will actually be refused with.
//
// ONE ACTIVATE ROW, NOT SEVEN, and one blocked row per other verb — the same
// shape the not-your-turn path emits, for the same reason: the reason is
// identical for every one of them, so seven copies of "the table is waiting"
// would be a panel that looks like it has choices.
func affordWhileFrozen(session, member string, open []interrupt.Window, clock ClockKind) (*AffordOutput, error) {
	declarations := []Declaration{}

	// A VERB IS MARKED UNAVAILABLE ONLY WHERE IT WAS A ROW. Move and EndTurn
	// are never offered to a world-clock member, so reporting a refusal for
	// them there would be reporting a refusal for rows that were never rows.
	//
	// THE SOCIAL VERB IS A ROW ON BOTH CLOCKS as of R3 (rpg-project#457), so
	// it is blocked on both. Before that ruling a frozen world-clock panel was
	// the window alone and that was the whole truth; now, leaving it out would
	// make the row simply VANISH while a window is open, which is the one
	// thing this function exists to prevent.
	//
	// THE BAR IS A ROW ON BOTH CLOCKS as of rpg-project#785 (R1): Attack,
	// Activate and Cast are offered in free roam, so they are blocked there
	// too. Move and EndTurn stay turn-clock rows only.
	frozen := Shortfall{Reason: ShortfallWindowOpen, Text: "an interrupt window is open"}
	declarations = append(declarations,
		describedBlocker(VerbSpeak, TargetMember, frozen),
		describedBlocker(VerbAttack, TargetMember, frozen),
		describedBlocker(VerbActivate, TargetNone, frozen),
		describedBlocker(VerbCast, TargetNone, frozen),
	)
	if clock == ClockTurn {
		declarations = append(declarations,
			describedBlocker(VerbMove, TargetPath, frozen),
			describedBlocker(VerbEndTurn, TargetNone, frozen),
		)
	}

	for _, window := range open {
		if string(window.Audience) != member {
			continue
		}
		row, err := reactDeclaration(session, member, window)
		if err != nil {
			return nil, fmt.Errorf("afford: %w", err)
		}
		declarations = append(declarations, row)
	}

	sortDeclarations(declarations)
	return &AffordOutput{Clock: clock, Declarations: declarations}, nil
}

// speakRowOnTheWorldClock compiles the Speak row for a member in free roam
// (R3, rpg-project#457 — "this will be the first getting verbs outside
// combat").
//
// # Free, and not as a discount
//
// The world clock has no economy: there is no action to spend, no budget to
// fall short of, and therefore no price shortfall to report. So the row comes
// back [SlotNone], which is Move's own answer in free roam rather than a price
// this function decided to waive. It only hints about speaking from the
// sheet the rest of the bar has already loaded.
//
// # Its own row, beside the bar
//
// The other verbs on the world clock compile through the turn clock's path
// with one lent round ([Manager.Afford], [readyForClock]); Speak keeps the
// unpriced row R3 (rpg-project#457) shipped. Move is not a row: free-roam movement takes no declaration id
// (move.go refuses one).
//
// The menu and candidates are [buildSpeakOffers]', read by the same
// [readSpeakMenu]; the clock changes what the row COSTS and never what it
// offers.
//
// # One row, not split by price
//
// The turn clock splits Speak into a free row and an action row
// (rpg-project#785 R5). Here every row is [SlotNone] (S1's world pricing), so
// the two would be one selector; a checked line's round of the world is the
// composition's to charge when it lands, and a plain line's is nothing.
func (m *Manager) speakRowOnTheWorldClock(
	ctx context.Context, enc *encounter.Encounter, data *SessionData, session, member string, sheet *character.Character,
) ([]Declaration, error) {
	// WHAT THE SPEAKER HAS (rpg-project#1448), as the turn clock's menu reads it.
	game, err := m.statusesGame(ctx, data)
	if err != nil {
		return nil, err
	}
	has, err := hasKeys(ctx, m.sheetsFor(nil), enc, data.Dungeon, member, game)
	if err != nil {
		return nil, err
	}
	menu, err := m.readSpeakMenu(ctx, enc, data, member, has, game)
	if err != nil {
		return nil, err
	}
	id, _, err := selectorIDFor(session, member, VerbSpeak, SlotNone, nil, nil, "", "")
	if err != nil {
		return nil, err
	}
	menu, speechHold := menu.forSpeaker(sheet)
	var checkedHold *Shortfall
	if sheet != nil && slices.ContainsFunc(menu.lines, func(line speakLine) bool { return line.option.Checked() }) {
		// The world clock charges no turn slot, but the encounter still
		// refuses checked options when their actor cannot act.
		if refusal := wordActShortfall(sheet, menu.game); refusal != nil {
			why := heldShortfall(refusal)
			checkedHold = &why
		}
	}
	decl := Declaration{
		Verb: VerbSpeak, Slot: SlotNone, ID: id,
		TargetKind: TargetMember, Candidates: projectCandidates(menu.targets),
		SpeakOptions:    menu.projectRows(checkedHold),
		InteractOptions: menu.projectInteractRows(checkedHold),
		Information:     sessionVerbInformation(VerbSpeak),
	}
	decl.Why = speakShortfall(menu, sheet, nil, speechHold).why
	if checkedHold != nil && !slices.ContainsFunc(menu.lines, func(line speakLine) bool { return !line.option.Checked() }) {
		decl.Why = checkedHold
	}
	decl.Available = decl.Why == nil

	return []Declaration{decl}, nil
}
