// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"sort"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// statuses.go is A LINE'S ANSWER GIVES ITS STATUS EFFECT (rpg-project#1024).
//
// The encounter carries a status in the author's words and never applies it:
// a landed row returns it ([encounter.SpeakOutput.Statuses]). This file is the
// courier the encounter cannot be (C1): it compiles the author's block with
// the rules' [status.Compile], gives it with [resolution.GiveStatus] on the
// verb's own scope, and lands what that changed — exactly as the compelled
// driver hands a word to [resolution.Obey]. It owns no rule: what a status
// does, and whether a second giving changes anything, are the rules'.
//
// THE SAME ID IS THE SAME STATUS, FOR THE RUN: the application id is the
// session, the status and the member, so a second giving of one status to one
// member answers "already held" and the line still says its words.
//
// NO RECORD ENTRY OF ITS OWN. The composition's record has no beat for "a
// member was given a status by a line": the line's own answer is already in
// the record, and the sheet shows the status. Inventing a beat here would be
// a second author of the record; the day the composition has one, this is
// where it is written. That stays true of the GIVING: the pieces of a status
// below write their own entries, through the encounter's verbs.
//
// THE PIECES OF A STATUS ARE CARRIED OUT, IN THE ORDER WRITTEN
// (rpg-project#989, slice 6d2). A status's `when_given` is a list of pieces,
// each doing one thing, and the status is their combination. The resolver does
// the heals and hands back the whole list, every other piece marked for the
// caller; this file is that caller. For each member given the status, after
// the give is landed, each piece is one call on the verb's encounter: a fade
// or words is [encounter.Encounter.Show] (told to that member alone, its cause
// the status's own ref), `rounds` is [encounter.Encounter.PassRounds], and
// `relocate` sets the member down on the first free cell of the region
// ([encounter.Encounter.FreeCellsIn], then [encounter.Encounter.Relocate]).
// NO ORDER IS ENFORCED AND NO ARRANGEMENT JUDGED: the pieces run as written.
// A fight the rounds or the set down form, and the sight they change, are
// told by the encounter's own record entries; as the social verbs do for a
// row's own `relocate:`, nothing here reads them.
//
// A PIECE THE ENCOUNTER REFUSES ENDS ITS GIVING, NOT THE VERB: see [carryOut].
//
// A status that HOLDS NOTHING is given every time: there is no application
// to remember and no timer to arm or clear.

// statusSourceRef is the ref a given status names as its source: the site's
// status, in the `site:` namespace site content already uses for its refs.
func statusSourceRef(id string) core.Ref {
	return core.Ref{Module: "site", Type: "statuses", ID: id}
}

// relocationCause is the ref a relocation names to those who watch it: the
// one a row's own `relocate:` names (encounter/passage.go, `relocateCause`).
// It is told to every observer of either end, so it never spells the
// destination or the status: the status's own ref would tell someone who only
// saw a member leave where they went.
var relocationCause = core.Ref{Module: "dnd5e", Type: "consequences", ID: "relocate"}

// statusApplicationID is one status's identity on one member for one run.
func statusApplicationID(session, statusID string, member encounter.MemberID) string {
	return fmt.Sprintf("status:%s:%s:%s", session, statusID, member)
}

// giveStatuses gives each status a landed row returned to its member, on the
// verb's scope, mid-verb: the sheets it changed are saved, and the calling
// verb commits. source is who or what the line was said to or done to.
//
// SEVERAL RECEIVERS, ALL OR NOTHING (rpg-project#990): a row may give one
// status to each member of the speaker's party in sight. Every give is asked
// of the rules FIRST, and nothing is landed until all of them answered: a
// receiver the rules refuse (one with no sheet in the cast, say) refuses the
// whole line before any sheet is written, on a plain repository as on a
// fenced one. A receiver who already holds it answers "already held", and
// the others are still given it. Only then is each give landed. A failure
// while landing is a save failing: on a fenced repository nothing lands,
// because the verb never commits; on a plain one the sheets already saved
// stay saved and the [SaveError] names them, as for every verb that saves
// more than one sheet there.
//
// A member given two statuses by one row is the one exception to asking
// every give first: the second is asked against the sheet the first changed,
// so what was asked before it is landed first. Authored content never does
// this (a row gives one status), but the encounter allows it.
//
// A status that does not compile is refused here as it is at launch
// ([ErrUnknownContent]); launch refuses it first, so this is a site changed
// under a running session.
// askedStatus is one give the rules answered, not yet landed.
type askedStatus struct {
	grant encounter.GrantedStatus
	out   *resolution.GiveStatusOutput
	// holdsNothing is the status's own: it has no timer to arm or clear.
	holdsNothing bool
}

// armOrClear is a fresh giving arming or clearing its timer, and only a fresh
// one. The session does this, not the encounter, because only the rules know
// whether a giving was fresh. Clearing matters: a status ended early by
// another ending (a fight starting) leaves its timer behind, and the
// application id is reused when it is given again, so a stale timer would end
// the new giving early. A status that holds nothing is never asked: it has no
// timer.
func armOrClear(scope *writeScope, g encounter.GrantedStatus) error {
	application := statusApplicationID(scope.session, g.Grant.ID, g.Member)
	if g.Grant.Until != nil {
		if err := scope.enc.ArmStatusLapse(&encounter.ArmStatusLapseInput{
			Member: g.Member, Status: g.Grant.ID,
			Application: application, Rounds: g.Grant.Until.Rounds,
		}); err != nil {
			return fmt.Errorf("status %q for %q: %w", g.Grant.ID, g.Member, translate(err))
		}
	} else if err := scope.enc.ClearStatusLapse(&encounter.ClearStatusLapseInput{Application: application}); err != nil {
		return fmt.Errorf("status %q for %q: %w", g.Grant.ID, g.Member, translate(err))
	}
	return nil
}

// refuseNoRoomAhead is the one ahead-check of the pieces: before the first of
// these gives is landed, each region a `relocate` piece sets members down in
// is asked whether it holds the members who will be set down in it, and a
// region with too little room refuses the WHOLE line as [ErrNoRoom] (the
// refusal a row's own relocation gets), before any sheet is written and
// before anything is shown. A member already holding a status that holds
// something is carried out nothing, so is not counted. Several pieces of one
// member setting them down in one region count that member once.
func refuseNoRoomAhead(scope *writeScope, answered []askedStatus) error {
	holders := map[encounter.RegionID]map[encounter.MemberID]struct{}{}
	var regions []encounter.RegionID
	for _, a := range answered {
		if a.out.AlreadyHeld {
			continue
		}
		for _, act := range a.out.WhenGiven {
			if !act.ForCaller || act.Kind != status.WhenGivenRelocate {
				continue
			}
			region := encounter.RegionID(act.Text)
			if holders[region] == nil {
				holders[region] = map[encounter.MemberID]struct{}{}
				regions = append(regions, region)
			}
			holders[region][a.grant.Member] = struct{}{}
		}
	}
	for _, region := range regions {
		if _, err := scope.enc.FreeCellsIn(region, len(holders[region])); err != nil {
			return fmt.Errorf("status room in %q: %w", region, spokenRefusal(err))
		}
	}
	return nil
}

// carryOut carries out one member's pieces, in the order written: each piece
// the resolver did not do is one call on the verb's encounter (this file's
// doc). A piece that is already done (a heal) is skipped.
//
// A PIECE THE ENCOUNTER REFUSES ENDS THAT GIVING THERE AND DOES NOT FAIL THE
// VERB (rpg-project#989, amendment 1 of slice 6j): the pieces before it
// happened, the pieces after it are not carried out, and a fade out already
// shown is closed with one fade in (itself unwritten if the encounter refuses
// that too, a closed run). A fight is always a way out: rounds that form a
// fight around a member leave her in it where she stood, not set down. It
// holds for a line's status and for a state's.
//
// SWALLOWED: the error of [encounter.Encounter.Show], [encounter.Encounter.PassRounds],
// [encounter.Encounter.FreeCellsIn] and [encounter.Encounter.Relocate] when a
// piece calls them. RETURNED: a piece this build does not know
// ([ErrUnknownContent]); nothing else here can fail.
func carryOut(scope *writeScope, g encounter.GrantedStatus, pieces []resolution.WhenGivenDone) error {
	shown := statusSourceRef(g.Grant.ID)
	faded := false
	for _, piece := range pieces {
		if !piece.ForCaller {
			continue
		}
		var err error
		switch piece.Kind {
		case status.WhenGivenFadeOut:
			_, err = scope.enc.Show(&encounter.ShowInput{Member: g.Member, Show: encounter.ShowFadeOut, Cause: shown})
			faded = err == nil
		case status.WhenGivenWords:
			_, err = scope.enc.Show(&encounter.ShowInput{Member: g.Member, Show: encounter.ShowWords, Words: piece.Text, Cause: shown})
		case status.WhenGivenFadeIn:
			_, err = scope.enc.Show(&encounter.ShowInput{Member: g.Member, Show: encounter.ShowFadeIn, Cause: shown})
			faded = faded && err != nil
		case status.WhenGivenRounds:
			_, err = scope.enc.PassRounds(&encounter.PassRoundsInput{Members: []encounter.MemberID{g.Member}, Rounds: piece.Amount})
		case status.WhenGivenRelocate:
			err = relocateTo(scope, g.Member, encounter.RegionID(piece.Text))
		default:
			return fmt.Errorf("%w: status %q: when_given act %q is not carried out here", ErrUnknownContent, g.Grant.ID, piece.Kind)
		}
		if err != nil {
			if faded {
				// Closed once; if this is refused too nothing more is done.
				_, _ = scope.enc.Show(&encounter.ShowInput{Member: g.Member, Show: encounter.ShowFadeIn, Cause: shown})
			}
			return nil
		}
	}
	return nil
}

// relocateTo sets a member down on the first free cell of a region, asked
// after the last member set down, with NO words and NO rounds of its own
// (those are pieces of their own) and the fixed [relocationCause].
func relocateTo(scope *writeScope, member encounter.MemberID, region encounter.RegionID) error {
	cells, err := scope.enc.FreeCellsIn(region, 1)
	if err != nil {
		return spokenRefusal(err)
	}
	_, err = scope.enc.Relocate(&encounter.RelocateInput{
		Moves: []encounter.Relocation{{Member: member, To: cells[0]}},
		Cause: encounter.RelocationCause{Ref: relocationCause},
		Reach: InteractionReach,
	})
	return err
}

// untilOf is what the author wrote on a giving, in the rules' words; nil for
// a giving with no end of its own.
func untilOf(u *encounter.StatusUntil) *status.Until {
	if u == nil {
		return nil
	}
	return &status.Until{Rounds: u.Rounds}
}

func (m *Manager) giveStatuses(
	ctx context.Context, scope *writeScope, source string, granted []encounter.GrantedStatus,
) error {
	_, err := m.giveStatusGroup(ctx, scope, source, granted, false)
	return err
}

// errNotGiven is a due giving the ahead-checks refused: it is never an
// answer to a verb, only the word giveStatusGroup uses inside itself.
var errNotGiven = errors.New("session: a due status was not given")

// giveStatusGroup is [Manager.giveStatuses] told whether the givings are a
// state's (due true) and answering whether any was landed.
//
// A LINE'S STATUS (due false) is all or nothing and refuses the line. A
// STATE'S STATUS (due true) comes due inside a player's walk or a fight's
// turn, and a creature's machine must never be able to refuse a player's verb
// or wedge a fight: one the rules refuse, one with no room, one whose pieces
// the encounter would refuse (rounds or a set down for a receiver in a fight
// or while a walk is held) is NOT GIVEN, checked ahead so that nothing of it
// is shown or landed, and the answer is false with no error. A failure after
// a landing began is an error in both.
func (m *Manager) giveStatusGroup(
	ctx context.Context, scope *writeScope, source string, granted []encounter.GrantedStatus, due bool,
) (bool, error) {
	if len(granted) == 0 {
		return false, nil
	}
	roster, err := scope.enc.Members()
	if err != nil {
		return false, translate(err)
	}
	var answered []askedStatus
	landedAny := false
	landAll := func() error {
		// ROOM IS ASKED FIRST, before the first of these is landed.
		if due {
			if notGiven, err := refuseDueAhead(scope, answered); err != nil {
				return err
			} else if notGiven {
				return errNotGiven
			}
		} else if err := refuseNoRoomAhead(scope, answered); err != nil {
			return err
		}
		for _, a := range answered {
			if a.out.AlreadyHeld {
				continue
			}
			landedAny = true
			// Landed on the verb's encounter, mid-verb: the sheets are saved,
			// and the verb commits. Nothing is told and no concentration rides it.
			if _, err := m.land(ctx, scope, a.out.Resolved, &landing{Live: scope.enc}); err != nil {
				return fmt.Errorf("status %q for %q: %w", a.grant.Grant.ID, a.grant.Member, err)
			}
			if !a.holdsNothing {
				if err := armOrClear(scope, a.grant); err != nil {
					return err
				}
			}
			if err := carryOut(scope, a.grant, a.out.WhenGiven); err != nil {
				return err
			}
		}
		answered = nil
		return nil
	}
	// notGiven ends the group a state's status was refused ahead for: nothing
	// of it was shown or landed, and the verb goes on.
	notGiven := func(err error) (bool, error) {
		if errors.Is(err, errNotGiven) {
			return landedAny, nil
		}
		return landedAny, err
	}
	for _, g := range granted {
		if slices.ContainsFunc(answered, func(a askedStatus) bool { return a.grant.Member == g.Member }) {
			if err := landAll(); err != nil {
				return notGiven(err)
			}
		}
		compiled, err := status.Compile(&status.CompileInput{ID: g.Grant.ID, Status: g.Grant.Status, Until: untilOf(g.Grant.Until)})
		if err != nil {
			if due {
				return landedAny, nil
			}
			return false, fmt.Errorf("%w: status %q: %w", ErrUnknownContent, g.Grant.ID, err)
		}
		// THE CAST NOW, per status: what was landed a moment ago is on the
		// sheet the next one is admitted against.
		cast, err := announcerSeam{m: m, scope: scope}.boundaryCast(ctx, roster)
		if err != nil {
			return landedAny, err
		}
		out, err := resolution.GiveStatus(ctx, &resolution.GiveStatusInput{
			Interaction: m.resolutionInput(ctx, scope, resolutionAsk{
				// Machine is absent: giving a status is its own machine.
				Live:         scope.enc,
				Participants: cast,
			}),
			Member:        string(g.Member),
			Library:       compiled.Library,
			StatusID:      compiled.DefinitionID,
			HoldsNothing:  compiled.HoldsNothing,
			Name:          compiled.Name,
			SourceID:      source,
			Source:        statusSourceRef(g.Grant.ID),
			ApplicationID: statusApplicationID(scope.session, g.Grant.ID, g.Member),
			// What the status does once, on a first giving (a heal): resolution
			// runs it only on a fresh give, and the sheet it changed lands
			// with the rest of the give.
			WhenGiven: compiled.WhenGiven,
		})
		if err != nil {
			if due && ctx.Err() == nil {
				// THE RULES REFUSE THIS RECEIVER: the group is not given.
				return landedAny, nil
			}
			return landedAny, fmt.Errorf("status %q for %q: %w", g.Grant.ID, g.Member, translateResolution(err))
		}
		answered = append(answered, askedStatus{grant: g, out: out, holdsNothing: compiled.HoldsNothing})
	}
	return notGiven(landAll())
}

// maxDuePasses is how many times [Manager.giveDueStatuses] takes what is due
// and gives it in one call. Giving can make more come due (rounds pass,
// creatures wake, a relocation is seen), and two creatures whose states give
// each other's status would otherwise never stop.
const maxDuePasses = 8

// refuseDueAhead is the ahead-check of a state's status, asked before the
// first landing of a group: it answers true when the group is not given.
// Room is asked of every region a `relocate` piece names, as a line's is
// ([refuseNoRoomAhead]); and for a status with a `rounds` or a `relocate`
// piece, every receiver must be outside a fight and the encounter must not be
// paused, because the encounter refuses both there ([encounter.ErrInBubble],
// [encounter.ErrTurnPaused]). A receiver already holding a status that holds
// something is carried out nothing, so is not asked. Errors: only those that
// are not a refusal of the group.
func refuseDueAhead(scope *writeScope, answered []askedStatus) (bool, error) {
	if e := refuseNoRoomAhead(scope, answered); e != nil {
		return true, nil
	}
	for _, a := range answered {
		if a.out.AlreadyHeld {
			continue
		}
		for _, act := range a.out.WhenGiven {
			if !act.ForCaller || (act.Kind != status.WhenGivenRounds && act.Kind != status.WhenGivenRelocate) {
				continue
			}
			if scope.enc.Paused() {
				return true, nil
			}
			clock, err := scope.enc.ClockOf(&encounter.ClockOfInput{Member: a.grant.Member})
			if err != nil || ClockKind(clock.Kind) == ClockTurn {
				return true, nil
			}
		}
	}
	return false, nil
}

// giveDueStatuses gives what a creature's machine made due, at once: the
// statuses its states gave on entering them (rpg-project#989, slice 6j), taken
// from the verb's encounter and given as a line's status is, with the
// creature as the source. Givings from one creature entering one state are
// one group, given together as one row's are. Giving can make more come due,
// so it takes and gives again until nothing is due, at most [maxDuePasses]
// times; what is still due then is taken and NOT given.
//
// A due giving that cannot be carried out is not given and the verb goes on
// ([Manager.giveStatusGroup]). The answer is whether anything was given: a
// walk that gave stops there. A failure after a landing began is an error.
func (m *Manager) giveDueStatuses(ctx context.Context, scope *writeScope) (bool, error) {
	gave := false
	for pass := 0; pass < maxDuePasses; pass++ {
		due := scope.enc.TakeDueStatuses()
		if len(due) == 0 {
			return gave, nil
		}
		for _, group := range dueGroups(due) {
			granted := make([]encounter.GrantedStatus, len(group))
			for i, d := range group {
				granted[i] = d.Status
			}
			given, err := m.giveStatusGroup(ctx, scope, string(group[0].By), granted, true)
			if err != nil {
				return gave, err
			}
			gave = gave || given
		}
	}
	// THE BOUND: what is still due is taken, so a save cannot lose it, and not given.
	scope.enc.TakeDueStatuses()
	return gave, nil
}

// dueGroups splits what is due into the groups it is given in: adjacent
// givings from the same creature entering the same state, cut again where a
// receiver would repeat, so a group is asked of the rules whole before any of
// it is landed (the mid-group landing a line's row allows never happens here).
func dueGroups(due []encounter.DueStatus) [][]encounter.DueStatus {
	var groups [][]encounter.DueStatus
	for _, d := range due {
		last := len(groups) - 1
		if last >= 0 {
			cur := groups[last]
			if cur[0].By == d.By && cur[0].State == d.State &&
				!slices.ContainsFunc(cur, func(c encounter.DueStatus) bool { return c.Status.Member == d.Status.Member }) {
				groups[last] = append(cur, d)
				continue
			}
		}
		groups = append(groups, []encounter.DueStatus{d})
	}
	return groups
}

// StatusRefusal is one status a site's line can give that the rules refuse.
type StatusRefusal struct {
	// StatusID is the status's id under the site's `statuses:`.
	StatusID string
	// Path is where the status is set in the site file: `statuses.<id>`.
	Path string
	// Message is the rules' refusal, which names the place inside the status
	// (for example `changes[0].when.skill`) and the words allowed there.
	Message string
}

// CheckContentInput is a compiled site to check, as dungeonspec returns it.
type CheckContentInput struct {
	Dungeon *dungeonspec.Compiled
}

// CheckContentOutput is every refusal the content check found; empty when
// the site would launch.
type CheckContentOutput struct {
	Refusals []StatusRefusal

	// Items is every custom item the rules refuse, in item id order.
	Items []ItemRefusal

	// Templates is every stat block whose `lets` the rules refuse, in template
	// id order. A stat block that writes no `lets` is not asked about.
	Templates []TemplateRefusal

	// Activations is every word a table row activates that the rules have no
	// ability for, in word order. A word that IS an ability is never refused,
	// whoever runs the table: a row for an ability its creature lacks is
	// simply never offered.
	Activations []ActivationRefusal
}

// ActivationRefusal is one word a table row says after `activate` that names
// no ability the rules describe.
//
// It has no Path, on purpose: a compiled row no longer knows which line of the
// site file it came from (one behaviour definition compiles into every
// creature that uses it). The host that holds the file places the refusal on
// the row.
type ActivationRefusal struct {
	// Word is the word the row wrote.
	Word string
	// Message says so and lists the words that are abilities.
	Message string
}

// TemplateRefusal is one stat block whose `lets` the rules refuse.
type TemplateRefusal struct {
	// TemplateID is the block's id under the site's `templates:`.
	TemplateID string
	// Path is where it is set in the site file: `templates.<id>.lets`.
	Path string
	// Message is the rules' refusal, which names the stat block and the word.
	Message string
}

// ItemRefusal is one custom item a site can give that the rules refuse.
type ItemRefusal struct {
	// ItemID is the item's id under the site's `customItems:`.
	ItemID string
	// Path is where the item is set in the site file: `customItems.<id>`.
	Path string
	// Message is the rules' refusal, which names the item and the word.
	Message string
}

// CheckContent is the content check: what [Manager.Launch] refuses in a
// site's content, asked without launching anything, so a studio's save can
// refuse what a launch would. Today it is every status a line of the site
// can give, compiled with the rules ([status.Compile]); a status the rules
// refuse is one [StatusRefusal], in status id order. A status that
// compiles is then asked about the place each of its `relocate` pieces names:
// one that is no region of the site (the compiled field's regions) is one more
// [StatusRefusal] for that status, `when_given[N].relocate: "<text>" is not a
// region of this site`, in the order written. It also reads every
// custom item the site carries, on a creature's equipment or on a prop, once
// per item id, with [magicitems.Compile]; an item the rules refuse is one
// [ItemRefusal], in item id order. It also asks the rules ([monster.CheckLets])
// about every stat block that writes `lets`; one the rules refuse is one
// [TemplateRefusal], in template id order. Last it reads every table row of the
// site, a group's rows too, for the words it activates, once per distinct word,
// and asks the rules ([features.NamedAbility]); a word that is no ability is one
// [ActivationRefusal], in word order.
//
// Errors: a nil input or dungeon.
func CheckContent(in *CheckContentInput) (*CheckContentOutput, error) {
	if in == nil || in.Dungeon == nil {
		return nil, fmt.Errorf("check content: %w", ErrNilInput)
	}
	out := &CheckContentOutput{}
	grants := siteStatusGrants(in.Dungeon)
	// The regions of the site are the ids the compiled field lists
	// ([dungeonspec.Compiled].Field.Regions, each an [encounter.RegionInput]).
	regions := map[string]bool{}
	for _, r := range in.Dungeon.Field.Regions {
		regions[r.ID] = true
	}
	for _, id := range sortedGrantIDs(grants) {
		compiled, err := status.Compile(&status.CompileInput{ID: id, Status: grants[id].Status, Until: untilOf(grants[id].Until)})
		if err != nil {
			out.Refusals = append(out.Refusals, StatusRefusal{StatusID: id, Path: "statuses." + id, Message: err.Error()})
			continue
		}
		// Only a status that compiles is asked about its places: the rules
		// know none, so the site is the one that says which exist.
		for i, act := range compiled.WhenGiven {
			if act.Kind == status.WhenGivenRelocate && !regions[act.Text] {
				out.Refusals = append(out.Refusals, StatusRefusal{StatusID: id, Path: "statuses." + id,
					Message: fmt.Sprintf("when_given[%d].relocate: %q is not a region of this site", i, act.Text)})
			}
		}
	}
	items := siteItemGrants(in.Dungeon)
	ids := make([]string, 0, len(items))
	for id := range items {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		if _, err := magicitems.Compile(&magicitems.CompileInput{ID: id, Authored: items[id].Item}); err != nil {
			out.Items = append(out.Items, ItemRefusal{ItemID: id, Path: "customItems." + id, Message: err.Error()})
		}
	}
	templateIDs := make([]string, 0, len(in.Dungeon.Templates))
	for id, spec := range in.Dungeon.Templates {
		if len(spec.Lets) > 0 {
			templateIDs = append(templateIDs, id)
		}
	}
	sort.Strings(templateIDs)
	for _, id := range templateIDs {
		lets, err := letsOf(in.Dungeon.Templates[id])
		if err == nil {
			err = monster.CheckLets(&monster.CheckLetsInput{ID: id, Lets: lets})
		}
		if err != nil {
			out.Templates = append(out.Templates, TemplateRefusal{TemplateID: id, Path: "templates." + id + ".lets", Message: err.Error()})
		}
	}
	for _, word := range siteActivations(in.Dungeon) {
		if _, ok := features.NamedAbility(word); !ok {
			out.Activations = append(out.Activations, ActivationRefusal{
				Word: word,
				Message: fmt.Sprintf("a table row says `activate: %s`, and the rules describe no ability by that word; it is one of %s",
					word, strings.Join(features.NamedAbilities(), ", ")),
			})
		}
	}
	return out, nil
}

// refuseLaunchContent is the content check as launch asks it: the first
// refusal, statuses before items, then a table row's activation, as
// [ErrUnknownContent] naming the status, item or word and the rules' words.
// A stat block the rules cannot run is refused later, when its creature is
// assembled, as [ErrInvalidWorld]: that refusal is not this function's.
func refuseLaunchContent(dungeon *dungeonspec.Compiled) error {
	checked, err := CheckContent(&CheckContentInput{Dungeon: dungeon})
	if err != nil {
		return err
	}
	if len(checked.Refusals) > 0 {
		r := checked.Refusals[0]
		return fmt.Errorf("%w: status %q at %s: %s", ErrUnknownContent, r.StatusID, r.Path, r.Message)
	}
	if len(checked.Items) > 0 {
		r := checked.Items[0]
		return fmt.Errorf("%w: item %q at %s: %s", ErrUnknownContent, r.ItemID, r.Path, r.Message)
	}
	if len(checked.Activations) > 0 {
		r := checked.Activations[0]
		return fmt.Errorf("%w: %s", ErrUnknownContent, r.Message)
	}
	return nil
}

// siteActivations is every word a table row of the compiled site activates,
// once each, in word order. Rows are found by walking the compiled form for
// [encounter.Answer]; the walk does not descend into a match, so the rows
// inside a group row, to any depth, are walked by hand.
func siteActivations(dungeon *dungeonspec.Compiled) []string {
	words := map[string]struct{}{}
	var visit func(row encounter.Answer)
	visit = func(row encounter.Answer) {
		if row.Activate != "" {
			words[row.Activate] = struct{}{}
		}
		for _, inner := range row.Rows {
			visit(inner)
		}
	}
	walkCompiled(dungeon, reflect.TypeOf(encounter.Answer{}), func(v reflect.Value) {
		visit(v.Interface().(encounter.Answer))
	})
	return slices.Sorted(maps.Keys(words))
}

// siteStatusGrants is every status any line of the compiled site can give,
// by id: found by walking the compiled form for [encounter.StatusGrant], so a
// line on a creature, a faction or a thing is never missed.
func siteStatusGrants(dungeon *dungeonspec.Compiled) map[string]encounter.StatusGrant {
	found := map[string]encounter.StatusGrant{}
	walkCompiled(dungeon, reflect.TypeOf(encounter.StatusGrant{}), func(v reflect.Value) {
		g := v.Interface().(encounter.StatusGrant)
		found[g.ID] = g
	})
	return found
}

// siteItemGrants is every custom item the compiled site carries, by id: a
// creature's equipment and a placed prop's item, found the same way as the
// statuses. An item named twice is one entry.
func siteItemGrants(dungeon *dungeonspec.Compiled) map[string]encounter.ItemGrant {
	found := map[string]encounter.ItemGrant{}
	walkCompiled(dungeon, reflect.TypeOf(encounter.ItemGrant{}), func(v reflect.Value) {
		g := v.Interface().(encounter.ItemGrant)
		found[g.ID] = g
	})
	return found
}

// walkCompiled calls found for every value of type grantType in the compiled
// site, without descending into it.
func walkCompiled(dungeon *dungeonspec.Compiled, grantType reflect.Type, found func(reflect.Value)) {
	seen := map[uintptr]bool{}
	var walk func(v reflect.Value)
	walk = func(v reflect.Value) {
		switch v.Kind() {
		case reflect.Pointer:
			if v.IsNil() || seen[v.Pointer()] {
				return
			}
			seen[v.Pointer()] = true
			walk(v.Elem())
		case reflect.Interface:
			if !v.IsNil() {
				walk(v.Elem())
			}
		case reflect.Struct:
			if v.Type() == grantType {
				found(v)
				return
			}
			for i := 0; i < v.NumField(); i++ {
				if v.Type().Field(i).IsExported() {
					walk(v.Field(i))
				}
			}
		case reflect.Slice, reflect.Array:
			for i := 0; i < v.Len(); i++ {
				walk(v.Index(i))
			}
		case reflect.Map:
			iter := v.MapRange()
			for iter.Next() {
				walk(iter.Value())
			}
		}
	}
	walk(reflect.ValueOf(dungeon))
}

func sortedGrantIDs(grants map[string]encounter.StatusGrant) []string {
	ids := make([]string, 0, len(grants))
	for id := range grants {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}
