// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// ActivateInput uses a combat ability or feature the member already carries.
type ActivateInput struct {
	// Session is the session to act inside.
	Session string

	// Member is who is activating. Required.
	//
	// THE HOST MUST BIND THIS TO THE AUTHENTICATED CALLER, exactly as
	// [Manager.Afford] and [Manager.Where] require and for the same reason:
	// this package cannot tell who is asking, and a client-supplied ID wired
	// through unchecked turns a caller-scoped verb into one that acts for
	// anybody.
	Member string

	// DeclarationID is the opaque selector echoed from [Manager.Afford], and
	// it is also WHICH ABILITY this activates: one verb compiles one offer per
	// thing the member carries, so the selector names the row rather than the
	// verb. Required.
	//
	// There is deliberately no ability ref on this input, and no option. A
	// caller that named the ability or which of its options to use would be
	// deciding something Afford already decided, and the two could disagree:
	// a feature's option rides in the row's id ([AbilityRef.Option]).
	DeclarationID string

	// Target is who it lands on, for the one level-1 ability that takes
	// somebody: Help. Empty for the rest, and a populated ID on an ability
	// that takes none is refused rather than ignored.
	Target string
}

// ActivateOutput is what an activation produced.
//
// AN ACKNOWLEDGEMENT, by Kirk's ruling on rpg-project#300: it says nothing
// about what the member can do next. Returning a refreshed ability list would
// put a SECOND declaration surface beside [Manager.Afford] — two reads
// answering "what can I do", free to disagree, with the caller left to learn
// which one wins. The caller re-reads Afford.
//
// What it does carry is S6's law, which every mutating verb here keeps: an
// activation writes a sheet and publishes a condition, so both halves can be
// half-done, and a caller told only "fine" could not tell a durable rage from
// one that never reached disk.
type ActivateOutput struct {
	// Ability is the ref that ran, echoed back — so a caller that dispatched
	// by selector learns what the selector meant without parsing it.
	Ability string

	// GrantedCapacity is the ability's own description of what it banked
	// ("30ft movement" for Dash), or empty. Display text authored by the
	// ability and never parsed: Dash's effect on the ledger is in the ledger.
	GrantedCapacity string

	// Check is the check the activation made before what it gives landed
	// (a Hide's Stealth against the watchers), nil when it made none. The
	// same check is recorded as a `checked` beat the checker alone reads.
	Check *ActivateCheck

	Saved    SaveReport
	Delivery DeliveryReport
}

// Activate uses a combat ability or feature the member already carries —
// Dodge, Dash, Disengage, Help, Hide, Rage, Second Wind.
//
// # A refusal is an error, never a field
//
// The rulebook underneath answers every refusal as a SUCCESSFUL call carrying
// a false: "not in combat", "unknown ability", "no rage uses remaining". This
// verb does not propagate that shape. An ability that said no comes back
// [ErrCannotActivate] with its own words attached; a malformed activation
// comes back [ErrBadActivation]. The split is [ErrCannotAfford] versus
// [ErrBadCost]'s, for the same reason — one wants a different verb, the other
// wants a developer.
//
// [ErrCannotActivate] is reached through this verb when the offer is still
// available and the rules say no anyway: a tonic whose status is already held
// and says a second giving is ignored (Afford does not ask the resolution; a
// status that starts over is not refused, it is given again). It arrives as a [CannotActivateError],
// whose text is the sentence the player reads ("Already holding Bull's
// strength.") and which is also the resolution's own refusal to errors.Is. A
// barbarian's second Rage never gets this far: [Manager.Afford] consults the
// same gates the sheet does, so an unavailable ability is refused as a stale
// selector before the sheet is ever asked, and the one combat ability with a
// precondition beyond the economy is Help, whose missing target the activation
// machine catches first, as [ErrBadActivation].
//
// The arm exists anyway, and not as a placeholder. The sheet's contract
// genuinely answers refusals as a successful call carrying a false, so a verb
// that ASSUMED the two gates always agree would report a refusal as a
// successful activation that did nothing. This is that assumption declined.
// Pinned in translate_internal_test.go, where the reachability is written down
// beside it.
//
// # Which activations pay at the door
//
// A feature that carries a description (the sheet answers AbilityDefinition:
// today Second Wind, the fighter's Action Surge and Rage), and an option of a
// feature that describes options (the sheet answers AbilityOptionDefinition
// for the key the row's id carries: today Step of the Wind's disengage,
// rpg-project#1984), is built with
// [resolution.NewAction] and resolved with the description's own cost, so it
// is paid at the door like every other verb here. Rage's effect is a named
// status on its user, which the resolver builds before anything is charged.
// The combat abilities and the features that are not described yet still go
// through [resolution.NewActivation] with [resolution.Input.Cost] nil,
// deliberately: the ability spends its own slot, so a Cost passed alongside
// would charge the same ledger twice and the second charge would look exactly
// like the first. Those are the executing activations that do not pay at the
// door, and they are not free — see [resolution.NewActivation].
//
// A described ability the resolver cannot build (a target named for an
// ability that lands on its user, as Rage, Second Wind and Action Surge do)
// is [ErrBadActivation], with the resolver's sentence as text.
//
// The row an offer shows is still the feature's, and it is compiled before the
// door is reached, so a spent ability is refused as a stale selector first;
// the door's own refusal is the backstop for a row and a price that disagree.
//
// # Everyone is in the cast
//
// R3: pass everyone in. Rage lands on its owner alone, but Help aids an ally
// and Hide is judged against whoever is watching — and more to the point, the
// condition an activation publishes is applied by the OWNER'S keeper, which is
// only attached for participants. A cast trimmed to "whoever this obviously
// affects" would be a rule decided here, in the one place that cannot see it.
//
// Returns ErrNilInput, ErrNoSessionID, ErrNoMemberID, ErrNoDeclarationID,
// ErrNoSession, ErrNoEncounter, ErrNoMember, ErrNotACharacter, ErrNotYourTurn,
// ErrDowned, ErrStaleDeclaration, ErrNoSheet, ErrNoCharacter, ErrBadCharacter,
// ErrBadRepository, ErrBadCost, ErrCannotActivate, ErrBadActivation,
// ErrInvalidWorld, ErrClosed, or ErrSaveFailed with a populated report.
//
// The two the list gains over an obvious reading, since both come from paths
// this verb walks rather than from the ones it names: ErrBadCharacter covers a
// cast member whose sheet will not load — everyone is a participant here (see
// above), so ANY unreadable member refuses the whole activation rather than
// just the actor's own — and ErrInvalidWorld covers a machine that returned an
// outcome this verb has no case for, which is a provider defect this fails
// closed on rather than reporting as a successful activation that did nothing.
func (m *Manager) Activate(ctx context.Context, in *ActivateInput) (*ActivateOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("activate: %w", ErrNilInput)
	}
	release, lockErr := m.acquireSession(ctx, in.Session)
	if lockErr != nil {
		return nil, lockErr
	}
	defer release()
	if in.Member == "" {
		return nil, fmt.Errorf("activate: %w", ErrNoMemberID)
	}

	scope, err := m.openForChangeBy(ctx, string(VerbActivate), in.Session, in.Member)
	if err != nil {
		return nil, fmt.Errorf("activate: %w", err)
	}

	roster, err := scope.enc.Members()
	if err != nil {
		return nil, fmt.Errorf("activate: %w", translate(err))
	}
	kind, inRoster := encounter.MemberKind(""), false
	for _, member := range roster {
		if string(member.ID) == in.Member {
			kind, inRoster = member.Kind, true
			break
		}
	}
	if !inRoster {
		return nil, fmt.Errorf("activate: member %q: %w", in.Member, ErrNoMember)
	}
	if kind != encounter.MemberKind(KindPlayer) {
		// A monster is in the roster and still cannot declare: its abilities
		// are driven by behaviour rather than chosen, and its economy belongs
		// to whoever runs its turn.
		return nil, fmt.Errorf("activate: member %q: %w", in.Member, ErrNotACharacter)
	}

	// NOT YOUR TURN, checked before anything touches character storage — the
	// precedence Attack and Move both keep.
	clock, err := scope.enc.ClockOf(&encounter.ClockOfInput{Member: encounter.MemberID(in.Member)})
	if err != nil {
		return nil, fmt.Errorf("activate: %w", translate(err))
	}
	if ClockKind(clock.Kind) == ClockTurn && string(clock.Active) != in.Member {
		return nil, fmt.Errorf("activate: member %q: %w", in.Member, ErrNotYourTurn)
	}
	// THE WORLD CLOCK IS A PLACE TO ACT (rpg-project#785, R1): the same
	// declaration, selection and resolution as on the turn clock, priced out
	// of the one round the sheet is lent (worldround.go), which is taken back
	// before the sheet is written.
	lendWorldRound(scope, in.Member, clock)

	// Loaded strictly ONCE. Standing and every piece of the regenerated offer
	// come from this same snapshot, so a repository cannot answer standing to
	// one gate and downed to compilation.
	game, err := scope.game()
	if err != nil {
		return nil, fmt.Errorf("activate: %w", err)
	}
	actor := m.loadActorSheet(ctx, in.Member, game)
	if actor.downed {
		return nil, fmt.Errorf("activate: member %q: %w", in.Member, ErrDowned)
	}
	if in.DeclarationID == "" {
		return nil, fmt.Errorf("activate: %w", ErrNoDeclarationID)
	}

	// Regenerate and select. compileOffersFor owns identity and availability;
	// selectCompiledOffer refuses a selector that names nothing, names two
	// things, or names an offer that is no longer available — all as
	// ErrStaleDeclaration, because from a client's side they are the same
	// event: you saw an offer and the world moved.
	offers, err := m.compileOffersFor(
		ctx, scope.enc, scope.data, scope.session, in.Member, clock, actor, VerbActivate,
	)
	if err != nil {
		return nil, fmt.Errorf("activate: %w", err)
	}
	selected, err := selectCompiledOffer(offers, VerbActivate, in.DeclarationID)
	if err != nil {
		// A row refused because its status is held answers in the rules'
		// sentence alone, as the resolution's refusal of it does.
		var refused *CannotActivateError
		if errors.As(err, &refused) {
			return nil, refused
		}
		// AN ALLY WHO HOLDS WHAT THE ROW WOULD GIVE answers in the rules'
		// words, as the resolution refuses a giving to them ("already
		// inspired"), with nothing paid: the row is current, the target is
		// what refuses.
		if refused := refusedTargetOf(offers, VerbActivate, in.DeclarationID, in.Target); refused != nil {
			return nil, refused
		}
		return nil, fmt.Errorf("activate: %w", err)
	}
	if selected.declaration.Ability == nil || selected.sheet == nil {
		// A compiled Activate offer always carries both. Failing closed here
		// keeps a provider defect from reaching resolution as a nil ref.
		return nil, fmt.Errorf("activate: %w", ErrStaleDeclaration)
	}

	// Back through core.ParseString, because the declaration carries the ref
	// as the STRING a client echoes. It round-trips by construction — the
	// declaration was built from a *core.Ref moments ago — so a failure here
	// is a provider defect rather than bad input, and it says so.
	ability, err := core.ParseString(selected.declaration.Ability.Ref)
	if err != nil {
		return nil, fmt.Errorf("activate: %w: unreadable ability ref %q: %v",
			ErrBadActivation, selected.declaration.Ability.Ref, err)
	}

	// The readied sheet goes into the cast rather than being fetched again:
	// compileOffersFor readied this turn's economy on it, and a second read
	// would hand resolution a ledger that had not been filled.
	readied, err := selected.sheet.ToData()
	if err != nil {
		return nil, fmt.Errorf("activate: actor %q: %w: %v", in.Member, ErrBadCharacter, err)
	}
	cast, failures := m.compileResolutionCast(ctx, scope.data, game, roster, readied)
	if len(failures) > 0 {
		return nil, fmt.Errorf("activate: participant %q: %w: %v",
			failures[0].member, ErrBadCharacter, failures[0].err)
	}

	// A FEATURE THAT CARRIES A DESCRIPTION IS RUN FROM IT AND PAID AT THE DOOR
	// (rpg-project#1131). The sheet is asked for the ability's description with
	// the character's own numbers; one that has none keeps the activation
	// machine, which spends for itself.
	//
	// A ROW WITH A GIVER IS ASKED OF THE ITEM (rpg-project#850): the sheet
	// describes the item's grant, whose cost names the item's own pool, and
	// the payer's own sheet pays it. Nothing else is passed.
	var (
		definition *combatActions.Definition
		described  bool
	)
	if giver := selected.declaration.Ability.Giver; giver != nil {
		granted, grantErr := selected.sheet.GrantedAbility(&character.GrantedAbilityInput{
			ItemID: giver.ItemID, Grant: giver.Grant,
		})
		if grantErr != nil {
			return nil, fmt.Errorf("activate: %w: %v", ErrCannotActivate, grantErr)
		}
		definition, described = granted.Definition, true
	} else if option := selected.declaration.Ability.Option; option != "" {
		// AN OPTION ROW IS COMPILED FROM ITS OPTION (rpg-project#1984): the
		// key rode in the row's id, so it is the one the member was shown.
		// One the sheet no longer describes is stale, never redirected to
		// another option or to the feature's single description.
		//
		// Selection already refuses the reachable case: an option the sheet
		// stopped listing has no offer, so its id matches nothing above
		// (TestAStaleOptionIsRefusedNotRedirected is refused there). This arm
		// is the backstop for a row the sheet lists but cannot compile, which
		// no feature today does; without it such a row would fall through to
		// AbilityDefinition, the redirect this verb never makes.
		definition, described, err = ownDefinition(selected.sheet, *ability, option)
		if err != nil {
			return nil, fmt.Errorf("activate: %w: option %q of %s: %v",
				ErrStaleDeclaration, option, ability, err)
		}
	} else {
		definition, described, err = selected.sheet.AbilityDefinition(*ability)
		if err != nil {
			return nil, fmt.Errorf("activate: %w: %v", ErrCannotActivate, err)
		}
	}
	// A machine that rolls carries its own roller (resolution's rule): Second
	// Wind rolls with the HOST'S dice through the same seam every other roll
	// takes. A nil here is refused before anything is paid, and there is no
	// process-global fallback for this verb to inherit (rpg-toolkit#1427).
	roller := &diceSeam{roller: m.dice}
	var (
		machine resolution.Machine
		cost    *resolution.Cost
		// statusApplication names the status the use gives, when it gives
		// one, and givingID is that status's id.
		statusApplication, givingID string
		// thing is the used thing's ref, nil for a feature; dueFrom is what
		// gave the status the use owes, recorded on it ([givingOrigin]).
		thing   = thingRefOf(selected.sheet, selected.declaration.Ability.Giver)
		dueFrom status.Origin
	)
	if described {
		var targets []string
		if in.Target != "" {
			targets = []string{in.Target}
		}
		// A STATUS THE USE OWES IS NAMED BEFORE IT IS PAID, as a line's giving
		// of it to this member would be named ([statusApplicationID]), and the
		// ask a line's giving would meet after the use is paid is made now,
		// while nothing is spent: a status the rules refuse, or one with no
		// room for its `relocate`, refuses the use here, in the rules' words.
		// The status itself is given where the output lands, from what the
		// resolution says is due.
		if giving := statusGivingOf(definition); giving != nil {
			dueFrom = givingOrigin(thing, definition)
			if err := m.refuseThingStatusAhead(ctx, scope, roster, encounter.MemberID(in.Member), giving,
				selected.sheet.Statuses(), dueFrom); err != nil {
				var refused *CannotActivateError
				if errors.As(err, &refused) {
					return nil, err
				}
				return nil, fmt.Errorf("activate: %w", err)
			}
			game, err := scope.game()
			if err != nil {
				return nil, fmt.Errorf("activate: %w", err)
			}
			// ONE ID SCHEME FOR EVERY DOOR. On this door the occurrence makes
			// no difference today: resolution's action door deepens even under
			// the held copy's own link, where GiveStatus answers that link
			// AlreadyHeld (rpg-project#2047). It is named as a line's giving is,
			// so the two doors cannot drift when resolution's answers align.
			statusApplication, err = scope.givingApplicationID(game, giving.ID, encounter.MemberID(in.Member), in.Member)
			if err != nil {
				return nil, fmt.Errorf("activate: %w", err)
			}
			givingID = giving.ID
		}
		machine, err = m.newAction(scope, &resolution.ActionInput{
			AttackerID:          in.Member,
			Definition:          *definition,
			TargetIDs:           targets,
			Roller:              roller,
			StatusApplicationID: statusApplication,
			// A THING'S STATUS RECORDS THE THING it came from, not the
			// rulebook's status ability its grant is described as.
			From: thing,
		})
		if err != nil {
			// A described ability the resolver will not build is a malformed
			// activation, as it is on the path below; the resolver's own
			// sentinel is carried as text and does not ride along.
			return nil, fmt.Errorf("activate: %w: %v", ErrBadActivation, err)
		}
		// The price is the description's own, priced the way a swing is: the
		// fight's round on the turn clock, the one lent round on the world
		// clock (economy.go, priceSwing), with the profile cloned as a cast
		// clones it (cast.go) so the charge and the description cannot alias.
		round := clock.Round
		if ClockKind(clock.Kind) != ClockTurn {
			round = worldRoundNumber
		}
		cost = &resolution.Cost{
			PayerID: in.Member,
			Profile: combatActions.CloneSpendProfile(definition.Cost),
			Turn:    &resolution.Turn{Number: round, Speed: selected.sheet.GetSpeed()},
		}
	} else {
		machine, err = m.newActivation(scope, &resolution.ActivationInput{
			MemberID:      in.Member,
			Ability:       ability,
			TargetID:      in.Target,
			Roller:        roller,
			ApplicationID: activationApplicationID(scope.session, ability.ID, encounter.MemberID(in.Member)),
		})
	}
	if err != nil {
		return nil, activateRefusal(err)
	}

	// THE VERB'S OWN ENCOUNTER, lent: resolution reads it rather than
	// loading a second one from its data (rpg-project#753, T12).
	lent := scope.enc
	// Cost is nil for a feature that spends for itself and the description's
	// own price for one that carries a description — see this verb's own doc.
	out, err := m.resolve(ctx, scope, resolutionAsk{
		Live:         lent,
		Participants: cast,
		Machine:      machine,
		Cost:         cost,
	})
	if err != nil {
		return nil, activateRefusal(err)
	}

	activated, ok := out.Outcome.(resolution.ActivationOutcome)
	if !ok {
		return nil, fmt.Errorf("activate: %w: activation produced %T", ErrInvalidWorld, out.Outcome)
	}

	// A THING'S GIVING is told by sight of its holder ([recordActivation]);
	// an ability's own status (Rage's raging) rides its beat like any result.
	var thingGiving string
	if selected.declaration.Ability.Giver != nil {
		thingGiving = statusApplication
	}
	check := activationCheckRecord(activated.Check)

	// Record only after the adopted sheets are durable. RecordActivation's
	// post-append noticeDown consult must see the same hit points and conditions
	// the activation produced, matching Attack's save -> record -> commit path.
	// If that consult fails, the mechanical sheet writes remain durable and are
	// named by reportUnrecorded while this unsaved encounter scope is dropped.
	result, err := m.land(ctx, scope, out, &landing{
		Record: func(enc *encounter.Encounter, told concentration) error {
			return recordActivation(enc,
				encounter.MemberID(in.Member), encounter.MemberID(in.Target),
				encounter.ActivationIdentity{Ref: selected.declaration.Ability.Ref, Name: selected.declaration.Ability.Name},
				activated.Effects, out.Ended, told, thingGiving, activated.StartedOver, check)
		},
		RecordTellsEnded: true,
		DueFrom:          dueFrom,
		// A thing's status's when-given acts are carried out below, after
		// the beat ([carryOutTogether]).
		Carried: carriedBy(selected.declaration.Ability.Giver != nil, in.Member, givingID),
		// A THING'S STATUS DOES WHAT IT DOES WHEN GIVEN after it is told, as a
		// line's giving does ([carryOutTogether]): its words, fades, rounds
		// and relocation are the caller's pieces the rules report
		// ([resolution.ActivationOutcome.WhenGiven]), carried out for its one
		// holder, the user. Nothing is compiled here; nothing given, nothing
		// carried out.
		Continue: func(*encounter.Encounter) error {
			if thingGiving == "" || len(activated.WhenGiven) == 0 {
				return nil
			}
			return carryOutTogether(scope, grantedParty{{
				grant:  encounter.GrantedStatus{Member: encounter.MemberID(in.Member), Grant: encounter.StatusGrant{ID: givingID}},
				answer: resolution.GiveStatusReceiverOutcome{Member: in.Member, StartedOver: activated.StartedOver, WhenGiven: activated.WhenGiven},
			}})
		},
	})
	if err != nil {
		return nil, fmt.Errorf("activate: %w", err)
	}
	return &ActivateOutput{
		Ability:         activated.Ability,
		GrantedCapacity: activated.GrantedCapacity,
		Check:           activateCheckOf(check),
		Saved:           result.Saved,
		Delivery:        result.Delivery,
	}, nil
}

// activationResults projects resolution's ordered activation effects onto the
// encounter composition's primitive persistence carrier. Every field is copied
// directly — including the healing's sourced roll calculation, deep-cloned
// through rollCalculationFor so no captured trace aliases the provider's own
// graph; the providers own kind validity, identity, arithmetic, and which
// fields are meaningful for each kind.
// recordActivation records an ability's activation, a player's and a
// creature's alike, and tells what a status giving the use carries gave.
//
// ONE RULE FOR WHO IS TOLD: a telling goes to its cause's audience, and an
// ending goes with what caused it. The ability's own results, and what they
// ended, ride the activation's beat to that beat's audience
// ([activationInput]), Rage's raging among them. A status a used THING
// gives (thingApplication, the use's status application, statusApplicationID;
// empty for an ability and for a creature's use) is a giving, as a line's
// is, and is told to whoever sees its holder ([encounter.Encounter.TellGiven]) after the
// beat, as the legacy path tells it from the giving's own record
// ([tellGivenRecord]); and what ended on that holder is told with it, by the
// same sight ([tellEnded]); one that started over (startedOver) is told with
// that detail. Who sees what is the encounter's, never widened
// here: a member behind a wall is not handed another's giving through the
// activation's beat. The check the use made before it landed (check, nil for
// none) rides the beat as its `checked`, to the audience it names.
func recordActivation(
	enc *encounter.Encounter, actor, target encounter.MemberID, ability encounter.ActivationIdentity,
	effects []resolution.ActivationEffect, ended []encounter.ActivationResult, told concentration, thingApplication string,
	startedOver bool, check *encounter.ActivationCheck,
) error {
	results := activationResults(effects)
	var given, givenEnded []encounter.ActivationResult
	if thingApplication != "" {
		results, given = splitResults(results, func(r encounter.ActivationResult) bool {
			return r.Kind == encounter.ResultStatusGiven && r.Address != nil && r.Address.Link == thingApplication
		})
		given = withoutBookkeeping(given)
		if startedOver {
			// A giving that started over is told with that detail, as a
			// line's restart is ([givingResult]).
			for i := range given {
				given[i].Detail = startsOverDetail
			}
		}
		ended, givenEnded = splitResults(ended, func(r encounter.ActivationResult) bool {
			return r.Address != nil && slices.ContainsFunc(given, func(g encounter.ActivationResult) bool {
				return g.Address.MemberID == r.Address.MemberID
			})
		})
	}
	record := activationInput(actor, target, ability, results, ended, told)
	record.Check = check
	if _, err := enc.RecordActivation(record); err != nil {
		return err
	}
	if len(given) == 0 {
		return nil
	}
	if _, err := enc.TellGiven(&encounter.TellGivenInput{Given: given}); err != nil {
		return err
	}
	return tellEnded(enc, withoutBroken(givenEnded, told))
}

// splitResults is results split by keep: those it does not keep, then those it
// keeps, each in its own order.
func splitResults(results []encounter.ActivationResult, keep func(encounter.ActivationResult) bool) (rest, kept []encounter.ActivationResult) {
	for _, r := range results {
		if keep(r) {
			kept = append(kept, r)
			continue
		}
		rest = append(rest, r)
	}
	return rest, kept
}

// activationInput is the record of an ability's beat: its results, then what
// the activation ended ([resolution.Output.Ended]), and the concentration it
// carried. An ending the activation caused is told with its beat, to that
// beat's audience, after the giving that caused it. A status the ability ended
// that a told break also removes is told by the break and left out of the
// results ([withoutBroken]): the removal reaches each member once, through the
// break, on both paths.
func activationInput(
	actor, target encounter.MemberID, ability encounter.ActivationIdentity,
	results, ended []encounter.ActivationResult, told concentration,
) *encounter.RecordActivationInput {
	return &encounter.RecordActivationInput{
		Actor: actor, Target: target, Ability: ability,
		Results:             withoutBookkeeping(withoutBroken(slices.Concat(results, ended), told)),
		ConcentrationChecks: told.Checks, ConcentrationBreaks: told.Breaks,
	}
}

func activationResults(effects []resolution.ActivationEffect) []encounter.ActivationResult {
	if len(effects) == 0 {
		return nil
	}

	results := make([]encounter.ActivationResult, 0, len(effects))
	for _, effect := range effects {
		result := encounter.ActivationResult{
			Kind: encounter.ActivationResultKind(effect.Kind), Name: effect.Name,
			Amount: effect.Amount, Requested: effect.Requested,
			Before: effect.Before, After: effect.After,
			Calculation: rollCalculationFor(effect.Calculation),
			Description: effect.Description, Reason: effect.Reason,
			Detail: effect.Detail,
		}
		if effect.Kind == resolution.EffectStabilized {
			result.Stabilization = stabilizationDetail(effect.Stabilization)
		}
		switch result.Kind {
		case encounter.ResultStatusGiven, encounter.ResultStatusEnded:
			result.Address = encounterAddressOf(effect.Address)
			// Who gave it and what with travel beside the address, as the
			// rules report them; neither is read out of a link.
			result.Giver, result.Given = effect.GiverID, effect.Given
			if result.Kind == encounter.ResultStatusGiven {
				// What gave it and how deep it runs, as the rules report them
				// (rpg-project#2057).
				result.Origin = resultOriginOf(effect.From, effect.FromLink)
				result.Deepened = resultDeepenedOf(effect.Deepened)
			}
		default:
			result.Target = encounter.MemberID(effect.TargetID)
			result.Ref = effect.Ref
		}
		results = append(results, result)
	}
	return results
}

// activationApplicationID is the link one ability's activation gives under,
// for one member in one run: what a Dodge, a Disengage or a Dash gives is
// held under it, so the activation's statuses are released together by it
// (a departure ends a leaver's linked statuses, resolution's depart). It is
// stable per member and ability, as a described ability's
// [statusApplicationID] is per status: an ability used again gives under
// the same link, and its status's own again decides what that does. The
// "activation:" prefix keeps it disjoint from every status's application.
func activationApplicationID(session, ability string, member encounter.MemberID) string {
	return fmt.Sprintf("activation:%s:%s:%s", session, ability, member)
}

// carriedBy is the giving a thing's use carries out the when-given acts of
// (the user, given givingID), or none when the use is no thing's or gives
// nothing.
func carriedBy(thing bool, member, givingID string) whenGivenCarried {
	if !thing || givingID == "" {
		return whenGivenCarried{}
	}
	return whenGivenCarried{Holders: []string{member}, Status: givingID}
}

// givingOrigin is what a status a definition gives records it came from
// (rpg-project#1932): the used thing, else the definition used (a
// feature's ability, a creature's). It names the door's whole ref, as the
// rules' own effects do ([resolution.ActionInput.From]).
func givingOrigin(thing *core.Ref, definition *combatActions.Definition) status.Origin {
	if thing != nil {
		return status.OriginOfRef(thing)
	}
	return status.OriginOfRef(&definition.Ref)
}

// thingRefOf is the ref of the thing behind a granted ability: the kind the
// sheet's owned item giver names is a copy of ([magicitems.Description].Ref,
// "site:items:bulls-tonic"). Nil for an ability no thing grants, or a giver
// the sheet does not own (the activation refuses it in its own words).
func thingRefOf(sheet *character.Character, giver *AbilityGiver) *core.Ref {
	if sheet == nil || giver == nil {
		return nil
	}
	for _, item := range sheet.Items() {
		if item.ID == giver.ItemID {
			ref := item.Description.Ref
			return &ref
		}
	}
	return nil
}
