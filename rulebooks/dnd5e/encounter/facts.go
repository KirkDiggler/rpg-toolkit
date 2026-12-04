// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"fmt"
	"slices"
	"sort"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior/deed"
	"github.com/KirkDiggler/rpg-toolkit/mind/behavior/sound"
	"github.com/KirkDiggler/rpg-toolkit/mind/perception"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// facts.go is EXPERIENCE, THE FOURTH THING THAT LOADS THE DIE (design §4).
//
// "Two soldiers with identical orders and temperament still differ because
// one watched the fighter drop its friend, and only its `attacked: {within:
// 3}` holds." Nothing here is new memory: what a creature has seen and
// suffered is the holdings perception already keeps per observer, and this
// file is the projection a [When] condition reads them through.
//
// TWO DOORS, ONE PROJECTION. A social verdict is answered inside the verb,
// where the encounter has the creature in hand ([Encounter.factsFor]); a
// `time` pick is made by a [Driver], which is handed a [MonsterView] and
// nothing else ([factsFromView]). Each door gathers what it has into the same
// [factsInput], and [projectFacts] alone turns that into [Facts] — so the two
// cannot come to disagree about which enemy is in reach, how old a deed is, or
// whether a body counts (rpg-project#539: a downed subject is never an enemy
// in reach).

// factsInput is what either door gathers before the one projection runs.
type factsInput struct {
	deeds, allyDeeds, ownDeeds []HeldDeed
	now                        uint64
	canAttack, canMove         bool
	sightings                  []factSighting

	// sounds and known are what a `heard` and a `fact` condition read
	// (rpg-project#569 R4, R6): the creature's own sounds-channel holdings
	// and the facts its own journal fold knows. Carried through unchanged —
	// nothing about them needs narrowing.
	sounds []Sound
	known  []string

	// statuses is the site statuses the creature itself holds, what a `status`
	// condition reads: the sheet's, asked now ([SheetFacts.Statuses]).
	statuses []string
}

// factSighting is one opposed-or-not subject a member holds sight testimony
// about with a position. current is false for a remembered ghost. lost is a
// ghost the member went back for and found gone (rpg-project#668 R3), and
// is never current. standing and inReach are read only for a current
// sighting.
type factSighting struct {
	opposed, current, lost, standing, inReach bool
}

// projectFacts is THE projection both doors end at.
//
// An enemy is seen when a current sighting is opposed, and in reach only when
// it is also standing, inside one of the member's actions' reach, AND the
// member can attack this pick: a body is not an enemy in reach, and
// [attackIntent] will not swing at one either. A remembered opposed subject is
// remembered, and a lost one is lost. The bands are then narrowed to one ([narrowToOneBand]).
//
// REACH IS A STATEMENT ABOUT STRIKING (R11, rpg-project#569, ruled on the
// castle walk). With no attack affordable — always, on the world clock — no
// enemy is in reach, so the nearer of `seen` and `remembered` holds instead.
// Before this, a crossbow bandit on the world clock with a thug inside its 80
// feet read `reach`, which cleared `seen`, and the only `reach` row it had
// was an attack it could not pay for: no eligible row at all, no alarm, no
// patrol. Gated HERE, before the bands are narrowed, so they stay exclusive
// by the one rule [narrowToOneBand] already keeps.
func projectFacts(in factsInput) Facts {
	facts := Facts{
		Deeds:     in.deeds,
		AllyDeeds: in.allyDeeds,
		OwnDeeds:  in.ownDeeds,
		Now:       in.now,
		CanAttack: in.canAttack,
		CanMove:   in.canMove,
		Sounds:    in.sounds,
		Known:     in.known,
		Statuses:  slices.Clone(in.statuses),
		// THE ORDER A `heard` LOUDNESS IS JUDGED BY (rpg-project#933): this
		// rulebook's words, quietest first; mind/behavior knows none of them.
		Loudness: LoudnessOrder(),
	}
	for _, s := range in.sightings {
		if !s.opposed {
			continue
		}
		if s.lost {
			facts.EnemyLost = true
			continue
		}
		if !s.current {
			facts.EnemyRemembered = true
			continue
		}
		facts.EnemySeen = true
		if s.standing && s.inReach && in.canAttack {
			facts.EnemyInReach = true
		}
	}
	narrowToOneBand(&facts)

	return facts
}

// factsFor projects one member's own holdings into the facts its table reads.
//
// THE MEMBER'S OWN HOLDINGS AND NOTHING ELSE (C2), the same call
// [Encounter.buildMonsterView] makes. Opposition is asked of the stance graph
// per subject, so a creature in no faction — a world NPC — reads `enemy:
// none` however crowded the room is, which is what keeps the neutral goblin
// from advancing on the party the first time it has time. Standing is the
// same down set [Encounter.buildMonsterView]'s route search reads.
func (e *Encounter) factsFor(id MemberID) (Facts, error) {
	self, ok := e.members[id]
	if !ok {
		return Facts{}, fmt.Errorf("facts: %q: %w", id, ErrNotMember)
	}
	holdings, err := e.memberIntel(id)
	if err != nil {
		return Facts{}, fmt.Errorf("facts: held by %q: %w", id, err)
	}
	// Reach is the sheet's, asked now (rpg-project#538): a weapon swapped
	// since the last question is the weapon this band is tested with.
	sheet, err := e.sheetOf(id)
	if err != nil {
		return Facts{}, fmt.Errorf("facts: %q: %w", id, err)
	}
	down, err := e.downNow()
	if err != nil {
		return Facts{}, fmt.Errorf("facts: %q: %w", id, err)
	}
	sounds, err := sound.Held(holdings)
	if err != nil {
		return Facts{}, fmt.Errorf("facts: heard by %q: %w", id, err)
	}

	in := factsInput{
		sounds: sounds,
		known:  e.world.knownFacts(id),
		// THE MEMBER'S OWN SITE STATUSES, from the sheet asked just above.
		statuses: sheet.Statuses,
		deeds:    heldDeedsAgainst(holdings, id),
		// THE TWO READINGS BESIDE THE FIRST (rpg-toolkit#1883, rpg-project#498).
		// Every deed a witness holds is ALREADY here — deeds land on every
		// witness, and the payload carries `Target` — so these are the same
		// holdings read two more ways, not a second fact source.
		//
		// ALLY IS THE STANCE GRAPH'S ANSWER, asked per deed at the moment it
		// is read: a disposition that changes changes this reading, and the
		// document never names a faction.
		allyDeeds: heldDeedsAgainstSide(e, holdings, id),
		ownDeeds:  heldDeedsBy(holdings, id),
		now:       uint64(e.clock.ToData().HighWater),
		// NOTHING A SOCIAL VERDICT CAN ANSWER WITH IS PAID OUT OF A TURN.
		// `fact`, `flee` and a bare line cost nothing a budget runs out of,
		// and the three budgeted words are refused under a social key at
		// every door a table comes in through ([validateTable]). Saying
		// "cannot" here would read as a creature with nothing left, which is
		// not what this projection knows or means.
		canAttack: true,
		canMove:   true,
	}

	for _, h := range holdings {
		if h.Channel != perception.Sight {
			continue
		}
		subject := MemberID(h.Subject)
		if _, ok := e.members[subject]; !ok {
			continue
		}
		location, ok := DecodeSightTestimony(h.Payload)
		if !ok || location.State == LocationUnknown {
			continue
		}
		current := h.CurrentOn(perception.Sight)
		in.sightings = append(in.sightings, factSighting{
			opposed:  e.opposed(id, subject),
			current:  current,
			lost:     location.State == LocationLost,
			standing: !down[subject],
			inReach:  current && e.withinReach(self, sheet.Actions, location.Position),
		})
	}

	return projectFacts(in), nil
}

// withinReach reports whether a cell is inside any of this member's own
// actions' reach — the SAME test [SeenMember.InReach] makes, so a table that
// says `attack` under `enemy: reach` can always land it.
//
// ANY ACTION, not the longest: InReach is per action and [attackIntent] takes
// the first one whose target is in reach, so "in reach" means "in reach of
// something I can do". The actions are the member's sheet answer of this
// moment ([Sheets]); nothing on the member record holds a reach.
func (e *Encounter) withinReach(m *memberRecord, actions []ActionView, cell spatial.Position) bool {
	own, placed := e.canvas.GetEntityPosition(string(m.ID))
	if !placed {
		return false
	}
	distance := e.Distance(own, cell)
	for _, a := range actions {
		if distance <= float64(CellsFromFeet(a.RangeFeet)) {
			return true
		}
	}

	return false
}

// narrowToOneBand keeps the enemy bands EXCLUSIVE: the nearest one that holds
// is the only one that holds.
//
// ENFORCED IN ONE PLACE, inside [projectFacts]. An author writes one entry per
// band and knows exactly one is on the table; a reader that re-derived the
// exclusion would be a second place it could stop being true.
func narrowToOneBand(facts *Facts) {
	if facts.EnemyInReach {
		facts.EnemySeen = false
		facts.EnemyRemembered = false
		facts.EnemyLost = false

		return
	}
	if facts.EnemySeen {
		facts.EnemyRemembered = false
		facts.EnemyLost = false

		return
	}
	if facts.EnemyRemembered {
		facts.EnemyLost = false
	}
}

// factsFromView is the driver's door into the same projection: a [Driver] is
// handed a [MonsterView] rather than the encounter.
//
// IT READS Opposed, Standing AND InReach OFF THE VIEW rather than asking the
// encounter, because a driver has nothing else to ask:
// [Encounter.buildMonsterView] fills them at the moment the view is built,
// which is the anti-wall-hack contract holding for opposition exactly as it
// holds for position.
func factsFromView(view MonsterView) Facts {
	in := factsInput{
		sounds:    view.Sounds,
		known:     view.Known,
		statuses:  view.Statuses,
		deeds:     view.Deeds,
		allyDeeds: view.AllyDeeds,
		ownDeeds:  view.OwnDeeds,
		now:       view.At,
		// AFFORDABILITY IS ELIGIBILITY (rpg-project#465, ruled on an
		// api-builder finding): what the creature can still pay for this turn
		// decides which entries are on the table at all. The view's actions are
		// its sheet's ([turnNumbers]), so a creature asked again after its swing is not handed
		// `attack` a second time — and on the world clock, where the budget
		// carries no attacks at all, a table's `attack` row is simply never a
		// candidate.
		canAttack: view.Budget.AttacksLeft > 0,
		canMove:   CellsFromFeet(view.Budget.MovementFeet) > 0,
	}
	for _, s := range view.Seen {
		// THE SAME REACH AN Attack IS TESTED AGAINST, read off the view the
		// encounter already computed it onto ([attackIntent] asks the same
		// map) — so `enemy: reach` and `attack: enemy` can never disagree
		// about whether the swing lands.
		inReach := false
		for _, a := range view.Actions {
			if s.InReach[a.Ref] {
				inReach = true
			}
		}
		in.sightings = append(in.sightings, factSighting{
			opposed: s.Opposed, current: true, standing: s.Standing, inReach: inReach,
		})
	}
	for _, r := range view.Remembered {
		in.sightings = append(in.sightings, factSighting{opposed: r.Opposed})
	}
	for _, l := range view.Lost {
		in.sightings = append(in.sightings, factSighting{opposed: l.Opposed, lost: true})
	}

	facts := projectFacts(in)
	// WHO THE CREATURE HOLDS PLACED, off its own sight testimony
	// (rpg-project#669): what `attacker` needs to name somebody. Seen means
	// in sight now and standing; in reach is the same reach `enemy: reach`
	// and an Attack are judged by; remembered is a placed memory, somewhere
	// to walk. Never anybody's live cell.
	for _, s := range view.Seen {
		if !s.Opposed || !s.Standing {
			continue
		}
		facts.SeenFoes = append(facts.SeenFoes, s.ID)
		for _, a := range view.Actions {
			if s.InReach[a.Ref] {
				facts.FoesInReach = append(facts.FoesInReach, s.ID)

				break
			}
		}
	}
	for _, r := range view.Remembered {
		if r.Opposed {
			facts.RememberedFoes = append(facts.RememberedFoes, r.ID)
		}
	}
	alliesFromView(&facts, view)

	// WHAT A MOVE BUYS, AND WHO ELSE COULD REACH WHERE A ROW LANDS
	// (rpg-project#671, dash.go). The driver's door only: a social verdict
	// carries no `when`, so the verb's own door never reads them.
	moveBuys(&facts, view)
	facts.Threat = threatJudge(view)

	// A RUN SPENDS THE ACTION (rpg-project#671, [behavior.Facts.CanDash]):
	// on a turn only while the swing is unspent, so a creature that swung is
	// never offered a run; on the world clock always, where there is no
	// swing to forfeit.
	facts.CanDash = view.Budget.AttacksLeft > 0 || view.Clock == ClockWorld

	// THE CREATURE'S OWN HIT POINTS (rpg-project#1131): the two numbers the
	// host told, carried verbatim. This module compares nothing; a maximum of
	// zero is "not told" and mind/behavior's condition then holds nothing.
	facts.HitPoints, facts.MaxHitPoints = view.HitPoints, view.MaxHitPoints

	// AFFORDABILITY IS ELIGIBILITY (ADR-0051): a row that activates is on the
	// table only for an ability the view says can be paid for now, in the
	// view's order. The view already folded the clock and the host into
	// Payable ([Encounter.buildMonsterView]); nothing else is read here.
	for _, a := range view.Abilities {
		if a.Payable {
			facts.CanActivate = append(facts.CanActivate, a.Word)
		}
	}

	return facts
}

// heldDeedsAgainst is every deed this creature holds that was done TO IT,
// freshest last is NOT promised — the list is sorted by actor so two
// identical situations read identically (C8), and [freshestDeed] is what
// picks by recency.
//
// AGAINST ITSELF, which is what a `when` condition asks. A creature that
// watched somebody else get hit holds that deed too; it is testimony about
// the room and not a thing that happened to the creature, and reading it as
// one would have a goblin retaliate for a blow it merely witnessed.
//
// THE WITNESSED DEED IS NOT THROWN AWAY, and this filter is where it stops
// being invisible: [heldDeedsAgainstSide] reads the SAME holdings for the
// blows that landed on this creature's own side, which is the reading
// `when: { <deed>: { … , on: ally } }` asks for (rpg-toolkit#1883).
func heldDeedsAgainst(holdings []perception.Holding, self MemberID) []HeldDeed {
	return heldDeedsWhere(holdings, func(d deed.Deed) bool { return d.Target == self })
}

// heldDeedsAgainstSide is every deed this creature holds that was done to ONE
// OF ITS OWN SIDE — the reading `on: ally` asks for.
//
// THE STANCE GRAPH ANSWERS "WHOSE", asked here, per deed, at the moment the
// facts are projected. That is what makes this reading follow a disposition
// that changes: a member who was an ally when the blow landed and is an enemy
// now is not counted, because the question is asked against the CURRENT
// graph, not against a list frozen into the document.
//
// SELF IS NOT ONE OF ITS OWN SIDE. A blow to the creature is [Deeds]'s
// reading, and counting it here too would make `on: ally` fire for a wound to
// the creature itself — the two readings would stop being different questions.
func heldDeedsAgainstSide(e *Encounter, holdings []perception.Holding, self MemberID) []HeldDeed {
	return heldDeedsWhere(holdings, func(d deed.Deed) bool {
		target := MemberID(d.Target)
		if target == "" || target == self {
			return false
		}
		// THE ALLIED EDGE, NOT "NOT HOSTILE": two neutral factions are
		// neither, so a blow to a neutral bystander is not a blow to my side.
		// That is the honest reading and it is what makes this follow a
		// disposition that changes.
		//
		// `known` IS DISCARDED ON PURPOSE, and the choice is named rather than
		// dropped (rpg-toolkit#1890 thread 4). It is false when either member
		// is no longer askable — `Exit` deletes from the roster — so a blow
		// against somebody who then LEFT holds no side and stops counting,
		// while a blow against a defeated-but-retained ally still counts. Fail
		// closed: a side this field can no longer ask about is not a side.
		allied, _ := e.IsAllied(self, target)

		return allied
	})
}

// heldDeedsBy is every deed this creature DID — the reading `as: actor` asks
// for, and what a pause is made of ("after I strike, stand still").
//
// THE ACTOR IS THE CREATURE, and nothing checks whether anyone was there to
// see it: a creature knows what it did. The deed is on this creature's own
// holdings because it was a witness to itself, which is how every deed lands
// on its actor as well as on the room.
func heldDeedsBy(holdings []perception.Holding, self MemberID) []HeldDeed {
	return heldDeedsWhere(holdings, func(d deed.Deed) bool { return d.Actor == self })
}

// heldDeedsWhere is the ONE walk every reading goes through: decode each
// holding on the deeds channel, keep the ones this reading asks for, and sort
// by actor so two identical situations read identically (C8).
//
// ONE WALK, THREE ANSWERS. The three readings are filters over the same
// holdings, so they cannot disagree about how old a deed is or which payload
// decodes — the failure a second decode loop would eventually produce.
func heldDeedsWhere(
	holdings []perception.Holding, keep func(deed.Deed) bool,
) []HeldDeed {
	var out []HeldDeed
	for _, h := range holdings {
		if h.Channel != deed.Channel {
			continue
		}
		d, err := deed.Decode(h.Payload)
		if err != nil {
			// A payload this module did not write, on the channel it reads.
			// Skipped rather than refused: a pick is not the place to
			// discover another module's wire change, and a deed nobody can
			// read is a condition that does not hold.
			continue
		}
		if !keep(d) {
			continue
		}
		// THE TARGET RIDES ALONG as the witness could vouch for it: who
		// fell is what a `fell: { who }` row reads ([behavior.When.Who]).
		out = append(out, HeldDeed{Kind: d.Verb, Actor: d.Actor, Target: d.Target, At: h.Confirmed})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Actor < out[j].Actor })

	return out
}

// freshestDeed is the most recent deed of a kind, and the actor who did it —
// what `attacker` and `actor` select. Ties break on the actor's id so two
// deeds landed in the same round pick the same one every run (C8).
//
// Returns ok=false when nothing of that kind is held, which is a decision
// rather than an error: a table that said `attack: attacker` and has never
// been attacked has nobody to swing at, and the entry still rolled.
func freshestDeed(deeds []HeldDeed, kind string) (HeldDeed, bool) {
	var best HeldDeed
	found := false
	for _, d := range deeds {
		if d.Kind != kind {
			continue
		}
		if !found || d.At > best.At || (d.At == best.At && d.Actor < best.Actor) {
			best = d
			found = true
		}
	}

	return best, found
}

// alliesFromView fills who `ally` can name off the view (rpg-project#717):
// every allied member in sight and standing, and every allied member
// remembered. The creature's own testimony and the graph's answer projected
// onto it ([SeenMember.Allied]), never anybody's live cell — a companion
// follows where it believes the party went.
func alliesFromView(facts *Facts, view MonsterView) {
	for _, s := range view.Seen {
		if s.Allied && s.Standing {
			facts.SeenAllies = append(facts.SeenAllies, s.ID)
		}
	}
	for _, r := range view.Remembered {
		if r.Allied {
			facts.RememberedAllies = append(facts.RememberedAllies, r.ID)
		}
	}
}
