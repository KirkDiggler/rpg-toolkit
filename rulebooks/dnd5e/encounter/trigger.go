// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"errors"
	"fmt"
	"sort"

	"github.com/KirkDiggler/rpg-toolkit/mind/perception"
)

// InitiativeRoller turns the members entering a fight into the order they act
// in. The composition asks; the rulebook answers.
//
// Injected rather than held, exactly as [Decider] is. The composition owns no
// randomness (R7) — Form's own doc says the order "comes from OUTSIDE" — but
// trigger detection has to start a fight at the moment it detects one, which
// means asking for the order rather than being handed it. Holding the SEAM is
// not holding the randomness, and this is the module's existing pattern for
// exactly that distinction.
//
// Errors abort whatever verb was running, atomically (R5): a fight that cannot
// be ordered does not half-start.
type InitiativeRoller interface {
	// RollInitiative answers one entry per member it was given, exactly those
	// members, in the order they act, first to act first. An entry with a
	// Calculation is recorded on the fight's record entry.
	RollInitiative(members []MemberID) ([]InitiativeRoll, error)
}

// InitiativeRoll is one member's place in a fight's order, and the roll
// that put it there.
type InitiativeRoll struct {
	// Member is who this is.
	Member MemberID `json:"member"`
	// Roll is the d20 face. Read only when Calculation is set.
	Roll int `json:"roll"`
	// Total is the roll with everything added. Read only when Calculation is set.
	Total int `json:"total"`
	// Calculation is the sourced arithmetic behind Total: the d20 pool
	// first, then each thing added with its source. Nil means the member
	// was PLACED in the order without a roll; nothing is recorded for it.
	Calculation *RollCalculation `json:"calculation"`
}

// PlacedInOrder is the answer of a roller that orders without rolling:
// one InitiativeRoll per member, in the order given, with no Calculation.
func PlacedInOrder(members []MemberID) []InitiativeRoll {
	placed := make([]InitiativeRoll, len(members))
	for i, id := range members {
		placed[i] = InitiativeRoll{Member: id}
	}
	return placed
}

// contactKind is what one opposed pair's awareness amounts to after a sight
// refresh.
//
// The four cases are the whole rule. 5e's surprise is an asymmetry — you are
// surprised if you did not notice your enemy — so a trigger built on who saw
// whom gets surprise as a consequence rather than as a later bolt-on.
type contactKind int

const (
	// contactNone: neither noticed the other this step.
	contactNone contactKind = iota

	// contactDrop: a player saw an opposed member that did not see back —
	// player-only, because only a player is offered a choice (rpg-toolkit#1020). The designed behavior is that the walk ends early and the player
	// decides in free roam — back away, sneak, or approach — with attacking
	// from here counting as initiation.
	//
	// REACHABLE AS OF rpg-toolkit#1111, and it was not before — this comment
	// said UNREACHABLE for three waves and had earned it.
	//
	// A percept is built from TWO filters, and only one of them is mutual.
	// The geometric one is: IsLineOfSightBlocked takes no facing, stealth or
	// perception input, and spatial pins it as mutual over fuzzed rooms in
	// every grid family (rpg-toolkit#1022). It still is, and this slice did
	// not touch it. The other is REACH, and it is per observer as of
	// rpg-toolkit#1111 — see [Sight].
	//
	// While reach was the same for everybody, both filters were mutual, so
	// "the player sees the wolf" and "the wolf sees the player" were one
	// sentence and this arm had no producible input. They are two sentences
	// now: the player with the lantern sees the wolf that cannot see her back,
	// through geometry that is as mutual as it ever was.
	//
	// It was briefly reachable BY ACCIDENT before that, and nobody meant it to
	// be, which is why the geometric law exists: sight used to be one
	// rasterized line, and Bresenham chose different cells by direction on
	// square grids, so a wall corner could hide a player from a monster it did
	// not hide the monster from. A one-sided ambush earned by ray-rounding
	// rather than by anything in the fiction. Fixed in spatial v0.9.1, and
	// asymmetry now arrives only where it is designed to — which is what
	// rpg-toolkit#1111 is, and rpg-toolkit#1020 after it.
	//
	// WHAT IS STILL NOT HERE is any behaviour hanging off it. The
	// classification is correct and nothing acts on it: no bubble forms, which
	// is the right answer by itself — a creature that did not notice you starts
	// no fight. The walk-stop and the choice it offers stay unbuilt, because
	// the SHAPE of that offer is rpg-toolkit#1020's design and guessing it here
	// would be the built-and-wrong this comment has always preferred to avoid.
	contactDrop

	// contactSpotted: one side saw the other, which did not see back, and
	// the one who saw is not a player — a monster spotting a player, or one
	// monster spotting another across a hostile edge (rpg-project#569, D0).
	// The bubble forms when a player anchors the pair; nobody had a choice
	// to make.
	contactSpotted

	// contactMutual: both saw each other. The bubble forms.
	contactMutual
)

// trigger is what one classification pass concluded.
type trigger struct {
	// form names the members who should enter a bubble, sorted. Empty when
	// nothing forms.
	form []MemberID

	// surprised names the members who enter that bubble unaware, sorted.
	surprised []MemberID

	// joined names members pulled into a bubble that was ALREADY running —
	// the straggler case, sorted. Mutually exclusive with form: a fight
	// either starts or is joined.
	joined []MemberID
}

// classify reads one sight refresh and decides what it triggered.
//
// # v1, and how it evolves
//
// THE INVARIANT: upgrades change how percepts are PRODUCED, never how they are
// consumed. Everything below this comment — the four-case table, the
// precedence law, the transition-only induction, awareness-based surprise — is
// written against asymmetric sight and does not move again. That is what makes
// the next two versions cheap.
//
// v1 WAS symmetric line-of-sight, so any first contact formed the bubble, the
// drop case had no producible input, and surprise — computed correctly the
// whole time — was always empty, because everyone saw everyone and nobody could
// be unaware. Honest option C under B-prime's design, not a compromise: the
// machinery is the permanent part and the percepts are the part that grows.
//
// v1.5 IS WHAT THIS IS, and it is the invariant collecting. rpg-toolkit#1111
// gave sight a distance term supplied PER MEMBER, so two observers can answer
// differently: a monster with darkvision sees a player whose torch does not
// reach it. Spotted and drop have inputs, and 5e surprise is producible and
// real. NOT ONE LINE BELOW MOVED — the four-case table, the precedence law,
// transition-only induction and awareness-based surprise were all written
// against asymmetric sight, and they simply started firing. Pinned by
// TestTheFarSightedSpotTheShortSightedAndSurpriseThem.
//
// THAT CLAIM WAS FALSE WHEN IT WAS FIRST WRITTEN, and the correction is worth
// keeping rather than quietly editing away. Sight was symmetric by intent and
// not in fact: it was decided by one rasterized line, and the line differed by
// direction on square grids, so a wall corner produced real one-sided contact
// — Surprised populated, with no stealth anywhere in the module. Found by the
// session wave probing this very seam, filed as rpg-toolkit#1022, and fixed in
// spatial v0.9.1, which now pins symmetry as a LAW over fuzzed rooms in every
// grid family rather than leaving it as a property of an algorithm.
//
// The consumer needed no change, which is the part that mattered: Surprised
// populated, crossed the boundary and reported correctly the whole time. The
// invariant above held — what was wrong was the PRODUCTION of percepts, and
// fixing it there is exactly where the design said it would happen.
//
// v2 is asymmetric perception (rpg-toolkit#1020), where Stealth against
// passive Perception decides whether an observer's percept exists at all. The
// drop, real surprise, and initiating from unseen all come alive there with no
// change to this function. v3 is richer senses — blindsight and tremorsense
// defeating stealth — through the same production seam.
//
// The full evolution record, including the design questions reserved for v2's
// own moment, is issue #964's ratification comment.
//
// # Transitions, not states
//
// Only IntelDelta.FirstContact and IntelDelta.Reacquired are read — never
// Refreshed. A subject already being watched is not news, so a player who
// spotted a wolf and keeps walking with it in view does not re-trigger on
// every step: the sneak-past works by construction rather than by a "have I
// already reported this" flag. A subject that was a ghost and is in view
// again IS news (rpg-project#2066, Kirk: "seeing an enemy can start a
// fight"): after a fight ended with nobody hunting, or an opponent slipped out
// of sight, regaining it is contact, classified exactly as first contact is —
// spotted and mutual form, the drop does not.
//
// Reading transitions is COMPLETE rather than merely cheap, and the induction
// is worth writing down because it is what makes the shortcut safe. This runs
// at every refreshSight from first light onward — setup, step, pump,
// join. Every awareness that exists was created by some step, and that step
// classified it. So a stale asymmetry — a monster that has "already been
// watching" without anything forming — cannot arise: the step that created the
// watching was itself classified, and either formed a bubble or was a drop.
//
// PARTICIPATION IS ONE HOLE IN THAT INDUCTION. A member absent from a
// supplied Contact side can acquire awareness that classifies as nothing; if a
// later assessment puts them back on a side, that awareness is Refreshed rather
// than FirstContact. Recovery therefore does not itself restart contact until a
// later sight transition. The fix belongs in percept production, not by
// replacing the supplied Contact answer here.
//
// A STANCE TURN IS THE OTHER, AND IT IS FILLED (rpg-project#493, R3). Two
// members who were watching each other while their factions were neutral had
// their step classified — as nothing, correctly, because they were not
// opposed. When the pair turns hostile every later refresh reports them
// Refreshed, so on this function's own law no fight could ever form and a
// provoked camp would stand there. The answer is not to read state here: it
// is that the TURN is the transition, and [Encounter.formOnStance] hands this
// function exactly the first contact that just became true — each member's
// currently-sighted members on the newly opposed side. Nothing below moved;
// it was given a delta it had never been given before.
//
// # Precedence
//
// Within one pass, any spotted or mutual pair forms the bubble, and the drop's
// walk-stop applies only when no pair does. A player who gets the drop on one
// wolf while a second wolf spots them is in a fight, not in a choice: the
// bubble is the strictly stronger outcome and the drop's freedom is gone.
//
// # Surprise is read from now, not from the trigger
//
// Classification uses the transition lists; surprise does NOT. A member is
// surprised iff its CURRENT view holds no opposing member at the moment the
// bubble forms.
//
// The walked-behind case is why. A player gets the drop on a wolf (no bubble,
// free roam), then circles behind it while keeping it in sight — the wolf is
// Refreshed on every step and never FirstContact again. Later the wolf turns
// and first-contacts the player: spotted, bubble forms, correct. But the
// PLAYER has been watching the whole time and is plainly not surprised, while
// FirstContact-only surprise would say they were, because the player's own
// first contact happened long ago and is not in this delta.
//
// blow is the deed being landed, or nil: a drop pair that is the blow's forms
// like a spotted one ([deedBlow]).
func (e *Encounter) classify(
	deltas map[MemberID]*IntelDelta, contact map[MemberID]bool, blow *deedBlow,
) (*trigger, error) {
	sawFirst := func(observer, subject MemberID) bool {
		delta, ok := deltas[observer]
		if !ok || delta == nil {
			return false
		}
		for _, presence := range delta.FirstContact {
			if presence.ID == subject {
				return true
			}
		}
		// A GHOST SEEN AGAIN IS CONTACT TOO (rpg-project#2066, Kirk: "seeing
		// an enemy can start a fight"): the opponent a fight ended on, or
		// one that slipped out of sight, regained in view.
		for _, id := range delta.Reacquired {
			if MemberID(id) == subject {
				return true
			}
		}

		return false
	}

	members := e.contactInOrder(contact)

	var (
		engaged = map[MemberID]bool{}
		drops   []MemberID
		dropBy  MemberID
	)

	// EVERY UNORDERED PAIR OF CONTACT MEMBERS, OF ANY KIND (rpg-project#569,
	// the mad king D0). The loop ran players × monsters, and once two monster
	// factions could be declared hostile that table had a hole in it: the
	// garrison and the loyalists at war in the graph, `enemy:` answering so,
	// and the two of them never in one fight, even the party's. The graph is
	// the only filter now: a pair is a pair while a hostile-to edge stands
	// between their factions, which under the default dispositions is still
	// exactly every player and every monster, and never two players (the
	// party is allied with itself).
	//
	// A FIGHT STILL NEEDS A PLAYER IN IT. A fight nobody plays has nobody to
	// end a turn and no driver ([ErrNoPlayerInBubble]), so a pair forms only
	// when it is ANCHORED: one of the two is a player, or is already in a
	// fight a player is in. Two monsters making contact with no player
	// anywhere in it is NO FORMATION, not an error — the pair stays on the
	// world clock, watching each other, and comes into the fight when a
	// player makes contact with either side ([Encounter.pullInWatchers]).
	//
	// ONE FOLD PER FACTION PAIR, not per member pair (rpg-project#753, S3):
	// a stance is the pair's, the same for every member of both camps, and
	// nothing in this loop writes the journal it folds — so a garrison of a
	// hundred asks the graph a handful of times, not five thousand.
	opposed := e.opposedOnce()
	for i, a := range members {
		for _, b := range members[i+1:] {
			// THE GRAPH SAYS WHO IS OPPOSED (rpg-project#375, design §3.2):
			// a camp that has turned is a monster in sight of a player and no
			// fight, and two neutral camps watching each other are two camps.
			if !opposed(a, b) {
				continue
			}
			aSaw, bSaw := sawFirst(a, b), sawFirst(b, a)
			switch e.contactBetween(a, b, aSaw, bSaw) {
			case contactMutual, contactSpotted:
				// mutual or spotted — the bubble forms either way, and which
				// of the two it was only matters to surprise, which is read
				// from current awareness rather than from here.
				//
				// BOTH sides of the pair are engaged, and only they. A fight
				// is localized: the members who noticed each other are in it
				// and everyone else keeps free-roaming, which is the whole
				// point of a bubble being a bubble rather than a mode. Pulling
				// the entire roster in would delete the split party the
				// composition exists to support.
				anchored, err := e.anchorsAFight(a, b)
				if err != nil {
					return nil, err
				}
				if !anchored {
					continue
				}
				engaged[a] = true
				engaged[b] = true
			case contactDrop:
				// ATTACKING FROM THE DROP IS INITIATION ([deedBlow]): the
				// blow engages the pair as a spotted contact would, and
				// surprise is read from current view below as for any. A
				// drop's seer is a player, so the pair is always anchored.
				if blow.is(a, b) {
					engaged[a] = true
					engaged[b] = true
					continue
				}
				// The player is whichever of the two saw; the one not seen
				// is the creature the drop was got on.
				seer, unseen := a, b
				if bSaw {
					seer, unseen = b, a
				}
				drops = append(drops, unseen)
				if dropBy == "" {
					dropBy = seer
				}
			case contactNone:
			}
		}
	}

	if len(engaged) > 0 {
		if err := e.pullInWatchers(engaged, contact); err != nil {
			return nil, err
		}
		return e.formation(engaged, contact)
	}

	// The drop arm classifies and then does nothing. It is reachable now
	// (rpg-toolkit#1111 — see contactDrop), and doing nothing is still the
	// right amount: no bubble forms, which is correct on its own, and the
	// walk-stop's shape — where the walk ends and what the player is offered —
	// is rpg-toolkit#1020's design rather than something to guess here. When
	// #1020 lands, this is where the early stop attaches.
	_, _ = drops, dropBy

	return &trigger{}, nil
}

// anchorsAFight reports whether an opposed pair that made contact can form
// or join a fight: one of the two is a player, or is already in a fight
// (every fight has a player in it — [ErrNoPlayerInBubble]).
func (e *Encounter) anchorsAFight(a, b MemberID) (bool, error) {
	for _, id := range []MemberID{a, b} {
		if m, ok := e.members[id]; ok && m.Kind == KindPlayer {
			return true, nil
		}
		bubble, err := e.bubbleFor(id)
		if err != nil && !errors.Is(err, errNotInBubble) {
			return false, err
		}
		if bubble != nil {
			return true, nil
		}
	}
	return false, nil
}

// pullInWatchers adds to a forming or growing fight every creature already
// watching an engaged creature it is opposed to (rpg-project#569, D0): the
// prisoner who has been glaring at the guard since first light, when the
// party walks in on the guard.
//
// # Why a transition is not enough here
//
// classify reads first contact only, and that is right everywhere else. But
// two monsters who made contact with no player anywhere were classified then
// — as no formation, by design — so every later refresh reports them
// Refreshed, and on first contact alone the prisoner would stand outside the
// fight the guard just joined. This is the same hole [Encounter.formOnStance]
// fills for a stance turn, filled the same way: the moment a fight forms or
// grows is itself the transition, and who was watching whom when it did is
// read from current sight.
//
// MONSTER-TO-MONSTER LINKS ONLY. A player's links are classified by the
// first-contact table and nothing else — a player who got the drop on a
// creature keeps it until that creature notices them — so this never adds a
// player and never adds a creature because a player is watching it. It runs
// to a fixed point: the guard brings in the prisoner, the prisoner brings in
// the loyalist watching him.
//
// Members already in a fight are left alone: they are not coming in.
func (e *Encounter) pullInWatchers(engaged map[MemberID]bool, contact map[MemberID]bool) error {
	sees := map[MemberID]map[MemberID]bool{}
	sightOf := func(id MemberID) (map[MemberID]bool, error) {
		if seen, ok := sees[id]; ok {
			return seen, nil
		}
		holdings, err := e.memberIntel(id)
		if err != nil {
			return nil, err
		}
		seen := map[MemberID]bool{}
		for _, holding := range holdings {
			if holding.CurrentOn(perception.Sight) {
				seen[holding.Subject] = true
			}
		}
		sees[id] = seen
		return seen, nil
	}

	candidates := make([]MemberID, 0, len(contact))
	for _, id := range e.contactInOrder(contact) {
		if m := e.members[id]; m == nil || m.Kind == KindPlayer {
			continue
		}
		candidates = append(candidates, id)
	}

	for grew := true; grew; {
		grew = false
		for _, x := range candidates {
			if engaged[x] {
				continue
			}
			bubble, err := e.bubbleFor(x)
			if err != nil && !errors.Is(err, errNotInBubble) {
				return err
			}
			if bubble != nil {
				continue
			}
			xSees, err := sightOf(x)
			if err != nil {
				return err
			}
			for _, y := range candidates {
				if !engaged[y] || !e.opposed(x, y) {
					continue
				}
				ySees, err := sightOf(y)
				if err != nil {
					return err
				}
				if xSees[y] || ySees[x] {
					engaged[x] = true
					grew = true
					break
				}
			}
		}
	}
	return nil
}

// formation names the members entering the bubble and who enters it unaware.
//
// Only the engaged: a fight is localized, so the members who noticed each
// other leave the world clock and everybody else keeps exploring. Stragglers
// join later through the same classification, which is what makes a fight
// grow rather than start twice.
func (e *Encounter) formation(engaged map[MemberID]bool, contact map[MemberID]bool) (*trigger, error) {
	form := make([]MemberID, 0, len(engaged))
	for id := range engaged {
		form = append(form, id)
	}
	sort.Slice(form, func(i, j int) bool { return form[i] < form[j] })

	// A fight already running is JOINED, not started again. This is 4.2's
	// straggler mechanic arriving automatically: a second wolf that rounds the
	// corner into a live fight belongs in it, and the alternative — refusing,
	// or forming a second bubble — is either a rule that stops working the
	// moment a fight exists or two fights nobody asked for.
	//
	// Everyone in contact who is not already on a turn clock joins by
	// rolling initiative and is placed by that roll (join.go,
	// rpg-project#1068): in the fight's first round among those who have not
	// acted yet, in a later round at its rolled place with no turn in the
	// round it joins. In the first round a joiner whose roll would put it
	// earlier than where the round has got to lands straight after the one
	// acting; it never acts before somebody who has already acted.
	if len(e.bubbles) > 0 {
		var joined []MemberID
		for _, id := range form {
			bubble, err := e.bubbleFor(id)
			if err != nil && !errors.Is(err, errNotInBubble) {
				return nil, err
			}
			if bubble == nil {
				joined = append(joined, id)
			}
		}

		return &trigger{joined: joined}, nil
	}

	surprised := make([]MemberID, 0, len(form))
	for _, id := range form {
		unaware, err := e.unawareOfOpposition(id, contact)
		if err != nil {
			return nil, err
		}
		if unaware {
			surprised = append(surprised, id)
		}
	}

	return &trigger{form: form, surprised: surprised}, nil
}

// unawareOfOpposition reports whether this member's CURRENT view holds nobody
// from the other side — which is exactly 5e's surprise condition, read at
// formation rather than inferred from whatever triggered it.
func (e *Encounter) unawareOfOpposition(id MemberID, contact map[MemberID]bool) (bool, error) {
	member, ok := e.members[id]
	if !ok {
		return false, nil
	}

	holdings, err := e.memberIntel(id)
	if err != nil {
		return false, err
	}

	for _, holding := range holdings {
		// Not current ON SIGHT is a ghost — a subject remembered from
		// before rather than one being watched now. Remembering where a
		// wolf used to be does not stop it surprising you, and neither does
		// hearing one you cannot place.
		if !holding.CurrentOn(perception.Sight) {
			continue
		}
		other, ok := e.members[holding.Subject]
		if !ok {
			continue
		}
		// Contact participation, rather than Down's binary inverse, decides
		// whether a visible member is opposition in this pass.
		if !contact[other.ID] {
			continue
		}
		// And the graph decides whether they are OPPOSITION at all: a
		// hostile-to edge between their factions (rpg-project#375), which
		// under the default dispositions is exactly "the other kind".
		if e.opposed(member.ID, other.ID) {
			return false, nil
		}
	}

	return true, nil
}

// contactInOrder returns the members whose supplied Contact answer puts them
// on a side, sorted. It deliberately does not infer Contact as !Down: life
// state and contact participation are separate rulebook answers. A member
// absent from it appears in no pair and cannot form or join a bubble.
//
// EVERY KIND, because the graph rather than the kind decides who is opposed
// (rpg-project#569, D0). A world NPC is here too and pairs with nobody: it is
// in no faction, so [Encounter.opposed] answers no for every pair it is in.
func (e *Encounter) contactInOrder(contact map[MemberID]bool) []MemberID {
	out := make([]MemberID, 0, len(contact))
	for id := range e.members {
		if contact[id] {
			out = append(out, id)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })

	return out
}

// applyTrigger turns a classification into what actually happened: a fight
// starts, or nothing does.
//
// Called by every verb that refreshes sight, right after it does. Placement is
// the point: sight changes in more places than a player's walk, and the one
// that breaks a walk-only seam is Pump — a monster walking into view is first
// contact with nobody walking, and a trigger living in the walker's loop would
// never see it. The old stack learned this the expensive way and ended up
// calling its check from two call sites (encounter/combat.go's
// checkCombatEntry, reached from Move AND AddMonster); this sits at the one
// place all of them already pass through.
func (e *Encounter) applyTrigger(deltas map[MemberID]*IntelDelta) (*FormedBubble, map[MemberID]*IntelDelta, error) {
	// The world notices who is down BEFORE it works out who is fighting whom.
	// Both halves of that order matter: a body must not be classified as an
	// enemy, and the beat saying so must not land after a bubble-formed beat
	// it contradicts (rpg-toolkit#1075).
	participation, noticedDeltas, err := e.noticeDown()
	if err != nil {
		return nil, nil, err
	}
	// The deltas noticeDown returns were already classified by the nested
	// driven refresh that produced them. Compose them for the caller without
	// feeding them through classification a second time below.
	outputDeltas := mergeIntelDeltas(nil, deltas)
	outputDeltas = mergeIntelDeltas(outputDeltas, noticedDeltas)

	// The consult may have CLOSED the encounter (TriggerMemberDown fires
	// there). A closed scene forms no new fights: the ended beat is the
	// story's last word, and a classification after it would mutate a world
	// that is over — a bubble-formed after an ended is the contradiction
	// rpg-toolkit#1075 guards against, told forward.
	if e.outcome != nil {
		return nil, outputDeltas, nil
	}

	verdict, err := e.classify(deltas, participation.contact, nil)
	if err != nil {
		return nil, nil, err
	}

	formed, verdictDeltas, err := e.applyVerdict(verdict, participation)
	if err != nil {
		return nil, nil, err
	}

	return formed, mergeIntelDeltas(outputDeltas, verdictDeltas), nil
}

// applyVerdict is the DOING half of classification: a fight starts, a
// straggler joins one, or nothing happens. It returns only the deltas it
// produced, for the caller to compose with whatever it already holds.
//
// SPLIT OUT OF [Encounter.applyTrigger] because a sight refresh is no longer
// the only thing that can make a fight (rpg-project#493, R3). A stance
// turning hostile makes enemies of two members who were already looking at
// each other, and it has to reach initiative through THIS — the same
// precedence, the same surprise read, the same straggler join, the same
// formed beat — rather than through a second copy of it standing next to
// this one and drifting.
func (e *Encounter) applyVerdict(
	verdict *trigger, participation *participationState,
) (*FormedBubble, map[MemberID]*IntelDelta, error) {
	var outputDeltas map[MemberID]*IntelDelta

	if len(verdict.joined) > 0 {
		_, joinedDeltas, err := e.joinFight(verdict.joined)
		if err != nil {
			return nil, nil, fmt.Errorf("trigger join: %w", err)
		}
		outputDeltas = mergeIntelDeltas(outputDeltas, joinedDeltas)

		return nil, outputDeltas, nil
	}

	if len(verdict.form) == 0 {
		return nil, outputDeltas, nil
	}

	rolls, err := e.initiative.RollInitiative(append([]MemberID(nil), verdict.form...))
	if err != nil {
		return nil, nil, fmt.Errorf("trigger roll initiative: %w", err)
	}
	order := make([]MemberID, len(rolls))
	for i, roll := range rolls {
		order[i] = roll.Member
	}

	formed, err := e.formWithParticipation(
		&FormInput{Order: order, Surprised: verdict.surprised, Rolls: rolls}, participation,
	)
	if err != nil {
		return nil, nil, fmt.Errorf("trigger form: %w", err)
	}
	outputDeltas = mergeIntelDeltas(outputDeltas, formed.IntelDeltas)

	return &FormedBubble{
		Order:     order,
		Surprised: verdict.surprised,
		Seq:       formed.Seq,
	}, outputDeltas, nil
}

// contactBetween names what one opposed pair's two first-contact answers
// amount to.
//
// Written as its own function so the four cases are stated once, in the order
// the rule reads, rather than inferred from the shape of an if.
//
// A ONE-SIDED CONTACT IS A DROP ONLY WHEN A PLAYER SAW. The drop's whole
// meaning is a choice offered to whoever saw unseen — back away, sneak, or
// approach — and only a player is offered anything (rpg-toolkit#1020 owns
// the shape of that offer). A creature that saw an enemy that did not see it
// has nobody to ask: it is spotted, as when a monster spots a player, and
// forms when a player anchors the pair — a guard in the party's fight who
// spots a prisoner brings him in, whichever of the two saw.
func (e *Encounter) contactBetween(a, b MemberID, aSaw, bSaw bool) contactKind {
	switch {
	case aSaw && bSaw:
		return contactMutual
	case !aSaw && !bSaw:
		return contactNone
	}
	seer := a
	if bSaw {
		seer = b
	}
	if m, ok := e.members[seer]; ok && m.Kind == KindPlayer {
		return contactDrop
	}
	return contactSpotted
}
