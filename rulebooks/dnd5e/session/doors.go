// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

// doors.go carries the door verbs across the seam (rpg-project#268, design
// rpg-project#269; reworked for concealment on rpg-toolkit#1375): Doors reads
// door state AS ONE MEMBER KNOWS IT, OpenDoor pushes a shut one open, and
// Unlock carries the lock's verdict — the session stages the member's stored
// record, resolution resolves their best listed approach with the check
// chain live (conceal.go's resolveStagedCheck → resolution.MakeCheck, the
// re-ruled shape on rpg-project#351), and this seam TELLS the composition
// Beaten plus the route it took. The composition compares nothing
// (encounter.UnlockInput's law); what a total meeting the DC means lives
// behind resolution's door with the rest of the check.

import (
	"context"
	"fmt"
	"reflect"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
)

// DoorsInput asks for a session's doors, as one member knows them.
type DoorsInput struct {
	// Session is the session to read.
	Session string

	// Member is whose knowledge answers. Required — a concealed door the
	// member has not had revealed is absent from the list, exactly as it is
	// absent from their Atlas (rpg-toolkit#1375); for a world with no
	// concealment the list is every door, exactly as before.
	//
	// THE HOST MUST BIND Member TO THE AUTHENTICATED CALLER —
	// [AtlasInput.Member]'s own law.
	Member string
}

// DoorsOutput carries every door the member knows, with live state.
type DoorsOutput struct {
	// Doors, in the composition's own stable order.
	Doors []Door `json:"doors"`
}

// Doors reports each known door's identity and live state — the dynamic half
// of the Atlas's doorways. The Atlas says where a door's edges are; this says
// what each door is doing now. A host reads it once per member and keeps it
// fresh from `door` and `concealment_revealed` beats — the latter
// carrying every door one secret hid, with its live state.
//
// Answered from [encounter.Encounter.DoorsFor] exclusively: the unscoped read
// is the host's internal whole truth and does not cross this seam for a
// member-shaped question.
//
// Returns ErrNilInput, ErrNoSessionID, ErrNoMemberID, ErrNoSession,
// ErrNoEncounter, or ErrNoMember if the member is not in this encounter.
func (m *Manager) Doors(ctx context.Context, in *DoorsInput) (*DoorsOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("doors: %w", ErrNilInput)
	}
	release, lockErr := m.acquireSession(ctx, in.Session)
	if lockErr != nil {
		return nil, lockErr
	}
	defer release()
	if in.Member == "" {
		return nil, fmt.Errorf("doors: %w", ErrNoMemberID)
	}
	enc, err := m.open(ctx, in.Session)
	if err != nil {
		return nil, fmt.Errorf("doors: %w", err)
	}

	doors, err := enc.DoorsFor(encounter.MemberID(in.Member))
	if err != nil {
		return nil, fmt.Errorf("doors: %w", translate(err))
	}
	out := &DoorsOutput{Doors: make([]Door, 0, len(doors))}
	for _, d := range doors {
		door := projectDoor(d)
		if door.Lock != nil {
			// A LOCK ANOTHER MEMBER IS AT is shown as worked, and by whom
			// (rpg-project#989): the encounter's own question, the one
			// Unlock refuses by.
			by, worked, err := enc.LockWorkedBy(encounter.MemberID(in.Member), encounter.DoorID(d.ID))
			if err != nil {
				return nil, fmt.Errorf("doors: %w", translate(err))
			}
			if worked {
				door.WorkedBy = string(by)
			}
		}
		out.Doors = append(out.Doors, door)
	}
	return out, nil
}

// OpenDoorInput names the door and who pushes it.
type OpenDoorInput struct {
	// Session is the session to act in.
	Session string

	// Member is who pushes it open — the beat's actor.
	Member string

	// Door is the door's identifier, as the Atlas's doorways name it.
	Door string
}

// OpenDoorOutput reports the door as it now stands and what opening it
// revealed.
type OpenDoorOutput struct {
	// Door is the door, open now.
	Door Door `json:"door"`

	// Discovered is what the refresh brought into each observer's view —
	// an opened door is the whole reason the verb refreshes sight.
	Discovered map[string]Discovery `json:"discovered,omitempty"`

	// Formed is present when what the door revealed started a fight.
	Formed *Formed `json:"formed,omitempty"`

	// Refused is present when a post holds the door against Member
	// (rpg-project#842, the guard holds the gate R7): the attempt is the
	// bump. The door is unchanged and Door.State is the state it is still
	// in. It is an answer, never an error: the `barred` beat was written,
	// the holder heard it at once, and what his answer made is in
	// Discovered, Formed and the act stream.
	Refused *DoorRefusal `json:"refused,omitempty"`

	Saved    SaveReport     `json:"saved"`
	Delivery DeliveryReport `json:"delivery"`
}

// OpenDoor pushes a shut door open as Member.
//
// A locked door refuses with ErrLocked. An already-open door refuses with
// ErrNoConnection, the composition's own refusal translated — and so does a
// door that does not exist FOR THIS MEMBER: a concealed door the member has
// not found answers exactly like no door at all (the composition's probe
// law), so nothing here may look the door up first and answer differently.
//
// A MEMBER OUT OF REACH OF THE DOOR refuses with ErrOutOfRange: the
// composition's Hold rule, measured against every cell the door stands on,
// reach zero meaning adjacent (rpg-toolkit#1856). It is judged BEFORE the
// lock, so a hand across the room is told it cannot reach and never what the
// lock would cost — and AFTER the probe law, so a concealed door nobody has
// found still answers as no door at all rather than confirming there is
// something to be out of range of.
//
// A DOOR A POST HOLDS against Member is answered, not refused
// (rpg-project#842): the output carries [OpenDoorOutput.Refused], the door is
// unchanged, and the attempt is a `barred` beat the holder hears at once.
func (m *Manager) OpenDoor(ctx context.Context, in *OpenDoorInput) (*OpenDoorOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("opendoor: %w", ErrNilInput)
	}
	release, lockErr := m.acquireSession(ctx, in.Session)
	if lockErr != nil {
		return nil, lockErr
	}
	defer release()
	if in.Member == "" {
		return nil, fmt.Errorf("opendoor: %w", ErrNoMemberID)
	}
	if in.Door == "" {
		return nil, fmt.Errorf("opendoor: %w", ErrNoConnection)
	}

	scope, err := m.openForChangeBy(ctx, "open_door", in.Session, in.Member)
	if err != nil {
		return nil, fmt.Errorf("opendoor: %w", err)
	}

	opened, err := scope.enc.OpenDoor(&encounter.OpenDoorInput{
		Door:  in.Door,
		Actor: encounter.MemberID(in.Member),
	})
	if err != nil {
		return nil, fmt.Errorf("opendoor: %w", translate(err))
	}

	report, delivery, err := m.commit(ctx, scope)
	if err != nil {
		return nil, fmt.Errorf("opendoor: %w", err)
	}

	return &OpenDoorOutput{
		Door:       Door{ID: opened.Door, State: string(opened.State)},
		Discovered: projectDiscoveries(opened.IntelDeltas),
		Formed:     projectFormed(opened.Formed),
		Refused:    projectRefusal(opened.Refused),
		Saved:      report,
		Delivery:   delivery,
	}, nil
}

// UnlockInput names the lock and whose hands try it.
type UnlockInput struct {
	// Session is the session to act in.
	Session string

	// Member is whose hands — and whose sheet — try the lock.
	Member string

	// Door is the door's identifier.
	Door string
}

// UnlockKey is the key that opened a lock: which item, and what the member's
// own copy of it is called.
type UnlockKey struct {
	// Item is the item's id in the site, as the lock names it.
	Item string `json:"item"`

	// Name is the name on the member's own copy.
	Name string `json:"name"`
}

// UnlockOutput is the attempt, in the open: the roll is public down to the
// number (full data until v1.0), and the beat every member hears carries the
// same facts.
type UnlockOutput struct {
	// Beaten is whether the check beat the applied route's DC. The session
	// rolled it; the composition was told this verdict and nothing else.
	Beaten bool `json:"beaten"`

	// Total is what the check totalled. No omitempty: zero is an answer
	// (TestFalseIsAnAnswerOnTheWire's law).
	Total int `json:"total"`

	// DC is what it had to reach — the APPLIED route's own difficulty,
	// never another listed route's (each is priced separately,
	// rpg-project#350).
	DC int `json:"dc"`

	// Applied is the route the attempt actually took — chosen by this seam
	// as the member's best listed approach (conceal.go's mechanism ruling).
	Applied DoorApproach `json:"applied"`

	// Key is set only when a key opened the door (rpg-project#1448): the item's
	// id and the name on the member's own copy. Beaten is then true and Total
	// and DC are zero: no die was rolled.
	Key *UnlockKey `json:"key,omitempty"`

	// Door is the door as it now stands: open when beaten — a beaten lock
	// OPENS the door, it does not merely unlock it — unchanged and
	// retryable when not.
	Door Door `json:"door"`

	// Discovered is what a beaten lock brought into view.
	Discovered map[string]Discovery `json:"discovered,omitempty"`

	// Formed is present when what the opened door revealed started a fight.
	Formed *Formed `json:"formed,omitempty"`

	// Paused is true when the attempt stopped to ask the member whether to
	// spend a held offer before the lock's verdict is settled —
	// [AttackOutput.Paused]'s shape, applied to a check instead of a swing.
	// Beaten, DC, Applied, Door.State's post-verdict value, Discovered and
	// Formed are all the zero value while this is true: there is no verdict
	// yet, only a question. Answer it with [Manager.React].
	Paused bool `json:"paused,omitempty"`

	// Roll is the d20 as rolled, present only when Paused — the same
	// presence law [Declaration.Remaining] keeps for a number a verb does
	// not normally carry. THE LOCK'S DC IS DELIBERATELY NOT SURFACED
	// alongside it, for [resolution.Ask]'s reason.
	Roll *int `json:"roll,omitempty"`

	// Refused is present when a post holds the door against Member
	// (rpg-project#842, the guard holds the gate R7): the attempt is the
	// bump. The door is unchanged and Door.State is the state it is still
	// in. No die was thrown: Beaten, Total, DC and Applied are zero. It is an answer, never an error: the `barred` beat was written,
	// the holder heard it at once, and what his answer made is in
	// Discovered, Formed and the act stream.
	Refused *DoorRefusal `json:"refused,omitempty"`

	Saved    SaveReport     `json:"saved"`
	Delivery DeliveryReport `json:"delivery"`
}

// Unlock tries a locked door as Member: a real ability check against the
// lock's authored approaches, resolved through the same path a discovery
// check takes ([Manager.resolveStagedCheck] → resolution.MakeCheck — the
// rules live once, behind resolution's door). Resolution picks the member's
// best listed route; this seam fills the composition's Applied with it and
// reports that route's DC outward.
//
// A MEMBER OUT OF REACH OF THE DOOR refuses with ErrOutOfRange before any of
// that: hands pick locks, and a lock across the room is not one this attempt
// ever touched (rpg-toolkit#1856 — the composition's Hold rule, adjacent to
// any cell the door stands on). No die is thrown for a lock out of reach,
// and the refusal names reach rather than the DC. The probe law still
// outranks it, as it does for [Manager.OpenDoor].
//
// THE LOCK IS READ THROUGH THE MEMBER'S OWN KNOWLEDGE
// ([encounter.Encounter.DoorsFor]): a concealed door the member has not
// found carries no lock for them, so no check is rolled and the composition
// refuses the door as nonexistent — the probe law, upheld structurally
// rather than by remembering to. A failed attempt on a known lock is an
// outcome, not an error: the door is unchanged, the attempt is narrated, and
// the caller may try again.
//
// A ROLLED WAY MAY ASK FOR A TOOL (rpg-project#1823): after the key step and
// before any die, a PLAYER's sheet is read once and only the rolled ways that
// name no tool, or whose tool the sheet holds, are handed to the rules (a
// custom item of the site by the stamp it was copied with, a rulebook tool by
// its catalogue row). A lock with rolled ways, none of them open, refuses with
// ErrLockNeedsTool and the sentence `picking the lock on "door" needs Thieves'
// Tools`, before a die is staged and with nothing written. A member who is no
// player (a creature has no sheet) is not judged. Owning the tool opens the
// way and changes no number.
//
// A DOOR A POST HOLDS against Member is answered by its holder, not its lock
// (rpg-project#842): no die is thrown and no Guidance pause is posed, the
// verb is still called so the composition writes the `barred` beat the
// holder hears, and the output carries [UnlockOutput.Refused].
func (m *Manager) Unlock(ctx context.Context, in *UnlockInput) (*UnlockOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("unlock: %w", ErrNilInput)
	}
	release, lockErr := m.acquireSession(ctx, in.Session)
	if lockErr != nil {
		return nil, lockErr
	}
	defer release()
	if in.Member == "" {
		return nil, fmt.Errorf("unlock: %w", ErrNoMemberID)
	}
	if in.Door == "" {
		return nil, fmt.Errorf("unlock: %w", ErrNoConnection)
	}

	scope, err := m.openForChangeBy(ctx, "unlock", in.Session, in.Member)
	if err != nil {
		return nil, fmt.Errorf("unlock: %w", err)
	}

	// The lock is read before anything rolls: the DCs and approaches are
	// the composition's facts, scoped to what this member knows. A door
	// that is not locked — or not known — rolls nothing and is refused by
	// the composition itself below, in its own words.
	doors, err := scope.enc.DoorsFor(encounter.MemberID(in.Member))
	if err != nil {
		return nil, fmt.Errorf("unlock: %w", translate(err))
	}
	var lock encounter.Lock
	var locked bool
	for _, d := range doors {
		if d.ID == in.Door {
			lock, locked = d.State.Lock()
			break
		}
	}

	// A HELD DOOR IS ANSWERED BY ITS HOLDER, NOT ITS LOCK (rpg-project#852,
	// R7): asked before anything rolls, so a held lock throws no die and
	// poses no Guidance pause. The verb is still called (rpg-project#842):
	// the composition refuses the attempt itself, and that refusal is the
	// bump the holder hears. Refusing here instead would write nothing.
	held, _, err := scope.enc.DoorHeldFor(encounter.MemberID(in.Member), encounter.DoorID(in.Door))
	if err != nil {
		return nil, fmt.Errorf("unlock: %w", translate(err))
	}

	// A LOCK ANOTHER MEMBER IS AT is refused before any roll (rpg-project#989),
	// after a held door's own refusal, which answers first: nothing is rolled,
	// no question opens, and the sentence names who is at it.
	if locked && !held {
		by, worked, err := scope.enc.LockWorkedBy(encounter.MemberID(in.Member), encounter.DoorID(in.Door))
		if err != nil {
			return nil, fmt.Errorf("unlock: %w", translate(err))
		}
		if worked {
			return nil, fmt.Errorf("unlock: %w", &weighedError{
				sentence: "that lock is being worked: " + memberNameOf(scope.enc, string(by)) + " is at it", is: ErrLockWorked,
			})
		}
	}

	// A KEY IS ASKED FOR BEFORE ANY DIE IS STAGED (rpg-project#1448): a lock may
	// list a key as a way through, a key is a HOLDABLE PROP, and the SCENE says
	// who holds it, from its own journal ([encounter.Encounter.HeldKeyFor]): no
	// sheet is read or saved here, so a key outlives neither the run nor the
	// member's hands. The first key of the lock the member holds opens the door
	// quietly with no roll; a lock with no check refuses one who holds none;
	// otherwise the rules are handed the lock's CHECKS only, never a key way.
	if locked && !held {
		if keys := lock.Keys(); len(keys) > 0 {
			if key, holds := scope.enc.HeldKeyFor(encounter.MemberID(in.Member), encounter.DoorID(in.Door)); holds {
				name := key.Label
				if name == "" {
					name = key.Key
				}
				return m.openWithKey(ctx, scope, in, key.Key, name)
			}
			if len(lock.Checks()) == 0 {
				return nil, fmt.Errorf("unlock: %w", &weighedError{
					sentence: fmt.Sprintf("the lock on %q opens only to its key", in.Door), is: ErrLockNeedsKey,
				})
			}
		}
	}

	var applied encounter.CheckApproach
	var calculation *encounter.RollCalculation
	beaten, total := false, 0
	if locked && !held {
		ways, err := m.waysOpenToMember(ctx, scope, in, lock.Checks())
		if err != nil {
			return nil, err
		}
		if err := m.stageCheck(ctx, scope, "member", in.Member); err != nil {
			return nil, fmt.Errorf("unlock: %w", err)
		}
		outcome, verr := m.resolveStagedCheckPoseable(scope, in.Member, ways, nil)
		if verr != nil {
			return nil, fmt.Errorf("unlock %q: %w", in.Door, verr)
		}
		// WHAT THE CHECK TOOK is told first: the lock's beat, or the window
		// the check poses, is what it caused ([recordTakes]).
		if err := recordTakes(scope.enc, outcome.Takes); err != nil {
			return nil, fmt.Errorf("unlock %q: %w", in.Door, err)
		}

		// THE ATTEMPT STOPPED TO ASK. The checker holds something that could
		// join the roll — Guidance is the first — and resolution posed
		// rather than settling. Nothing about the lock has happened yet, so
		// there is no beat to write beyond the pause itself.
		if outcome.Posed != nil {
			return m.poseUnlockWindow(ctx, scope, in, outcome.Posed)
		}

		beaten, total, applied = outcome.Verdict.Beaten, outcome.Verdict.Total, outcome.Verdict.Applied
		calculation = outcome.Verdict.Calculation
		// A LOCK WAS FACED, so a roll happened. Only the unlocked-door path
		// below may reach the beat with nil, and it faced no DC.
		if err := requireCalculation("unlock", in.Member, calculation); err != nil {
			return nil, err
		}
	}

	unlocked, err := scope.enc.Unlock(&encounter.UnlockInput{
		Door:    in.Door,
		Beaten:  beaten,
		Actor:   encounter.MemberID(in.Member),
		Total:   total,
		Applied: applied,
		// An unlock's DoorChanged is a check beat and carries the roll behind
		// it (rpg-project#462 R4). Nil on a door with no lock to beat, which
		// rolled nothing.
		Calculation: calculation,
	})
	if err != nil {
		return nil, fmt.Errorf("unlock: %w", translate(err))
	}

	report, delivery, err := m.commit(ctx, scope)
	if err != nil {
		return nil, fmt.Errorf("unlock: %w", err)
	}

	return &UnlockOutput{
		Beaten:     unlocked.Beaten,
		Total:      total,
		DC:         unlocked.Applied.DC,
		Applied:    projectApproach(unlocked.Applied),
		Door:       Door{ID: unlocked.Door, State: string(unlocked.State)},
		Discovered: projectDiscoveries(unlocked.IntelDeltas),
		Formed:     projectFormed(unlocked.Formed),
		Refused:    projectRefusal(unlocked.Refused),
		Saved:      report,
		Delivery:   delivery,
	}, nil
}

// openWithKey opens the door with the key the member carries: the encounter is
// told the key way and that it beat the lock, with no total and no
// calculation, because no die was rolled and no check was staged. The sheet is
// not written: the key is not used up.
func (m *Manager) openWithKey(
	ctx context.Context, scope *writeScope, in *UnlockInput, key, name string,
) (*UnlockOutput, error) {
	unlocked, err := scope.enc.Unlock(&encounter.UnlockInput{
		Door:    in.Door,
		Beaten:  true,
		Actor:   encounter.MemberID(in.Member),
		Applied: encounter.CheckApproach{Key: key},
	})
	if err != nil {
		return nil, fmt.Errorf("unlock: %w", translate(err))
	}
	report, delivery, err := m.commit(ctx, scope)
	if err != nil {
		return nil, fmt.Errorf("unlock: %w", err)
	}
	return &UnlockOutput{
		Beaten:     unlocked.Beaten,
		Applied:    projectApproach(unlocked.Applied),
		Key:        &UnlockKey{Item: key, Name: name},
		Door:       Door{ID: unlocked.Door, State: string(unlocked.State)},
		Discovered: projectDiscoveries(unlocked.IntelDeltas),
		Formed:     projectFormed(unlocked.Formed),
		Refused:    projectRefusal(unlocked.Refused),
		Saved:      report,
		Delivery:   delivery,
	}, nil
}

// poseUnlockWindow commits the half of the attempt that happened and asks
// the member the question resolution stopped on, through [poseWindow] with a
// check story naming the door.
//
// The encounter is not paused for the same reason a posed attack does not
// pause it: Unlock is not a driven turn, so this question lives entirely in
// the interrupt ledger already persisted here.
func (m *Manager) poseUnlockWindow(
	ctx context.Context, scope *writeScope, in *UnlockInput, posed *resolution.Pause,
) (*UnlockOutput, error) {
	ask := posed.Ask
	if ask.Audience != in.Member {
		// R5, checked on this side of the seam too: this build poses to the
		// checker and to nobody else.
		return nil, fmt.Errorf("unlock: %w: the machine asked %q on %q's roll",
			ErrInvalidWorld, ask.Audience, in.Member)
	}
	if ask.Offer.Ref.ID == "" || ask.Offer.Name == "" {
		return nil, fmt.Errorf("unlock: %w: the machine asked about an unnamed offer", ErrInvalidWorld)
	}

	if err := requirePosedCalculation("unlock", in.Member, ask.Calculation); err != nil {
		return nil, err
	}

	offer := reactionRefOf(ask.Offer)
	opened, err := scope.enc.RecordRollWindow(&encounter.RollWindowInput{
		Audience: encounter.MemberID(ask.Audience),
		Offer:    encounter.ReactionIdentity{Ref: offer.Ref, Name: offer.Name, Origin: originTextOf(offer.OriginKind, offer.OriginID)},
		Roll:     ask.Roll,
		Total:    ask.Total,
		// The beat that asks shows the whole roll, not the one face the two
		// scalars could carry (rpg-project#462 R5).
		Calculation: rollCalculationFor(ask.Calculation),
		// THE ENCOUNTER KEEPS WHAT THE ROLL IS FOR (rpg-project#989): the
		// door, and the scene it was tried in.
		For: &encounter.RollFor{Door: encounter.DoorID(in.Door)},
	})
	if err != nil {
		return nil, fmt.Errorf("unlock: %w", translate(err))
	}
	if err := poseWindow(scope, *posed, windowStory{Kind: storyCheck, Door: in.Door, RollWindow: opened.Seq}); err != nil {
		return nil, fmt.Errorf("unlock: %w", err)
	}

	report, delivery, err := m.commit(ctx, scope)
	if err != nil {
		return nil, fmt.Errorf("unlock: %w", err)
	}

	roll := ask.Roll
	return &UnlockOutput{
		Paused:   true,
		Total:    ask.Total,
		Roll:     &roll,
		Saved:    report,
		Delivery: delivery,
	}, nil
}

// projectDoor is the seam's one projection of a door: the sealed state
// interface becomes a string kind, and the lock rides only while it is real.
func projectDoor(d encounter.Door) Door {
	out := Door{ID: d.ID, State: string(d.State.Kind())}
	if lock, locked := d.State.Lock(); locked {
		approaches := make([]DoorApproach, 0, len(lock.Approaches))
		for _, a := range lock.Approaches {
			approaches = append(approaches, projectApproach(a))
		}
		out.Lock = &DoorLock{Approaches: approaches}
	}
	return out
}

// projectApproach is the one translation of an authored check route (S2: the
// composition's type becomes this package's).
func projectApproach(a encounter.CheckApproach) DoorApproach {
	return DoorApproach{Ability: a.Ability, Tool: a.Tool, DC: a.DC, Key: a.Key}
}

// DoorRefusal is a door verb refused because a post holds the door against
// the actor ([OpenDoorOutput.Refused], [CloseDoorOutput.Refused],
// [UnlockOutput.Refused]): the composition's [encounter.DoorRefusal],
// carried as written.
type DoorRefusal struct {
	// Holder is the nearest holder the actor sees, else the nearest holder:
	// the one member the `barred` beat landed on.
	Holder string `json:"holder"`

	// Reason is the public sentence: "<name> bars the door", or "someone
	// bars the door" when the actor sees no holder.
	Reason string `json:"reason"`
}

// projectRefusal is the one translation of the composition's door refusal,
// nil for a verb that changed the door.
func projectRefusal(r *encounter.DoorRefusal) *DoorRefusal {
	if r == nil {
		return nil
	}
	return &DoorRefusal{Holder: string(r.Holder), Reason: r.Reason}
}

// waysOpenToMember is the lock's rolled ways that member may try
// (rpg-project#1823): the ways that name no tool, and the ways whose tool the
// member's sheet holds. THE ONE SHEET READ OF THE VERB, taken only when a way
// names a tool and the member is a player; never for an offer, a read, a
// preview or the roster. A lock with rolled ways, none of them open, refuses
// with ErrLockNeedsTool before any die is staged.
func (m *Manager) waysOpenToMember(
	ctx context.Context, scope *writeScope, in *UnlockInput, ways []encounter.CheckApproach,
) ([]encounter.CheckApproach, error) {
	asksForATool := false
	for _, way := range ways {
		asksForATool = asksForATool || way.Tool != ""
	}
	if !asksForATool || !isPlayerMember(scope.enc, in.Member) {
		return ways, nil
	}
	game, err := scope.game()
	if err != nil {
		return nil, err
	}
	holder, err := readMemberSheet(ctx, m.sheetsFor(scope), scope.enc, in.Member, game)
	if err != nil {
		return nil, fmt.Errorf("unlock: %w", err)
	}
	var open []encounter.CheckApproach
	var asked []string
	for _, way := range ways {
		if way.Tool == "" {
			open = append(open, way)
			continue
		}
		var held bool
		// The site compiler reserves plain ids for its own items. Never
		// fall back from a refused rulebook ref to a custom item lookup.
		if _, refErr := core.ParseString(way.Tool); refErr != nil {
			held, err = holder.holdsAuthored(scope.data.Dungeon, way.Tool)
		} else {
			entry, lookupErr := rulebookItemByRef(way.Tool)
			if lookupErr != nil {
				return nil, fmt.Errorf("unlock: %w", lookupErr)
			}
			held, err = holder.holdsRulebookItem(entry)
		}
		if err != nil {
			return nil, fmt.Errorf("unlock: %w", err)
		}
		if held {
			open = append(open, way)
			continue
		}
		asked = append(asked, way.Tool)
	}
	if len(open) == 0 && len(ways) > 0 {
		return nil, fmt.Errorf("unlock: %w", &weighedError{
			sentence: lockNeedsToolSentence(in.Door, asked, toolNamesOf(scope.enc)),
			is:       ErrLockNeedsTool,
		})
	}

	return open, nil
}

// toolNamesOf words a refusal with catalogue names by full ref and custom
// names by id, from the custom grants carried in the run.
func toolNamesOf(enc *encounter.Encounter) map[string]string {
	names := ItemNames()
	data := enc.ToData()
	walkValue(reflect.ValueOf(&data), reflect.TypeOf(encounter.ItemGrant{}), func(v reflect.Value) {
		grant := v.Interface().(encounter.ItemGrant)
		if _, rulebook := grant.Ref(); !rulebook && grant.Name != "" {
			names[grant.ID] = grant.Name
		}
	})

	return names
}

// lockNeedsToolSentence is the words of an ErrLockNeedsTool refusal: each
// distinct tool the shut ways ask for, by the name names gives it or, with
// none, its id, joined with " or " in the order written.
func lockNeedsToolSentence(door string, tools []string, names map[string]string) string {
	said := make([]string, 0, len(tools))
	seen := map[string]bool{}
	for _, tool := range tools {
		if seen[tool] {
			continue
		}
		seen[tool] = true
		name := names[tool]
		if name == "" {
			name = tool
		}
		said = append(said, name)
	}

	return fmt.Sprintf("picking the lock on %q needs %s", door, strings.Join(said, " or "))
}

// refuseHeldDoor asks the composition whether a post holds door against
// member (rpg-project#852, R7), translated: nil when it does not, a
// [*DoorHeldError] carrying the composition's public reason when it does.
// A paused Unlock's answer asks it first, so a door held since the pause is
// refused before the resumed die is read.
func refuseHeldDoor(enc *encounter.Encounter, door, member string) error {
	held, reason, err := enc.DoorHeldFor(encounter.MemberID(member), encounter.DoorID(door))
	if err != nil {
		return translate(err)
	}
	if held {
		return &DoorHeldError{Reason: reason}
	}
	return nil
}

// memberNameOf is the name the table knows a member by, which the
// encounter's own refusals use, or their id when no name was supplied.
func memberNameOf(enc *encounter.Encounter, id string) string {
	roster, err := enc.Members()
	if err != nil {
		return id
	}
	for _, member := range roster {
		if string(member.ID) == id && member.Name != "" {
			return member.Name
		}
	}
	return id
}
