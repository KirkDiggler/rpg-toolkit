// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/events"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	dndfx "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/effects"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// The story bench. A scenario is a short list of steps; running it prints a
// story in plain words and checks the whole story against a file under
// testdata/stories. Run with -update to write the files.

var update = flag.Bool("update", false, "rewrite the story files under testdata/stories")

// storyEnd is the last line of every story: what the bench stands in for.
const storyEnd = "(At the rules level: the bench gives the status and raises its events as the game's resolution does.)"

// startingHitPoints is what each bench holder has before anything damages them.
const startingHitPoints = 20

// step is one thing that happens in a story.
type step func(b *bench)

// bench is one running story: two holders on one bus, the application binding
// over them, and the story told so far.
type bench struct {
	t       *testing.T
	ctx     context.Context
	bus     events.EventBus
	binding *conditions.ApplicationBinding
	sheets  map[string]*character.Character // by holder name
	ids     map[string]string               // holder name by character id
	hp      map[string]int
	story   strings.Builder
	// members are the people this story is about, in the order they are told.
	members []string
	// kept is, by condition address, who keeps up the giving a receiver's record
	// belongs to, when it is not the receiver.
	kept     map[string]string
	known    map[string]string // status name by condition address, ever seen
	apps     map[string]string // application id by holder and status name
	gave     int
	removals []dndevents.ConditionRemovedEvent
	// keptHP and merged are facts the bench keeps itself; a story that used
	// either says so in its closing lines.
	keptHP, merged, reloaded bool
	// dice are the dice a story gives the bench to roll for a member, in the
	// order they are asked for; rolled is whether the bench rolled any.
	dice   map[string][]int
	rolled bool
	// ownRecord is whether a story left out a giving's own record for a member
	// who holds both of its records.
	ownRecord bool
	// asked is whether a story asked a sheet what it cannot do.
	asked bool
	// keptTold is whether a story told a giving kept up by someone else.
	keptTold bool
	// hitRolled is whether the bench rolled a die for a hit's saving throw;
	// replaced is whether it ended an older concentration of one keeper.
	hitRolled, replaced, replacedInGroup bool
	// hitEnded is whether a success on a hit's saving throw ended something, and
	// namedAsks whether a hit asked several questions and the bench said whose each was.
	hitEnded, namedAsks bool
	// askedSeen is whether a story asked a sheet how its holder is seen.
	askedSeen bool
	// statusOf is the name of each status given, by the id it was given under.
	statusOf map[string]string
	clock    *storyRoundClock // only the round stories play the keeper of world time
}

// holders are the two people every story is about.
var holders = []string{"Alice", "Bob"}

// newBenchFor is a bench for the given people, told in that order.
func newBenchFor(t *testing.T, members []string) *bench {
	t.Helper()
	b := &bench{t: t, ctx: context.Background(), bus: events.NewEventBus(), members: members, kept: map[string]string{},
		sheets: map[string]*character.Character{}, ids: map[string]string{}, hp: map[string]int{},
		known: map[string]string{}, apps: map[string]string{}, statusOf: map[string]string{}}
	var sheets []*character.Character
	for _, name := range members {
		id := strings.ToLower(name)
		c, err := character.Load(b.ctx, &character.Data{ID: id, PlayerID: "player-" + id, Name: name, Level: 1, ProficiencyBonus: 2,
			ClassID: classes.Fighter, RaceID: races.Human, HitPoints: startingHitPoints, MaxHitPoints: startingHitPoints,
			AbilityScores: shared.AbilityScores{abilities.STR: 16, abilities.DEX: 14, abilities.CON: 14, abilities.INT: 10, abilities.WIS: 12, abilities.CHA: 8}})
		require.NoError(t, err)
		b.sheets[name], b.ids[id], b.hp[name] = c, name, startingHitPoints
		sheets = append(sheets, c)
	}
	b.wire(sheets)
	t.Cleanup(func() { require.NoError(t, b.binding.Close(b.ctx)) })
	return b
}

// wire puts the sheets on the bench's bus: the application binding over all of
// them, each attached, and the watch on endings. A save and a load wires again.
func (b *bench) wire(sheets []*character.Character) {
	binding, err := conditions.BindApplications(&conditions.BindApplicationsInput{Participants: b.held(sheets), Bus: b.bus})
	require.NoError(b.t, err)
	b.binding = binding
	if b.clock != nil {
		b.clock.watch()
	}
	for _, c := range sheets {
		require.NoError(b.t, character.Attach(b.ctx, c, b.bus))
	}
	_, err = dndevents.ConditionRemovedTopic.On(b.bus).Subscribe(b.ctx, func(_ context.Context, e dndevents.ConditionRemovedEvent) error {
		b.removals = append(b.removals, e)
		return nil
	})
	require.NoError(b.t, err)
}

func (b *bench) held(sheets []*character.Character) []conditions.ParticipantConditions {
	var out []conditions.ParticipantConditions
	for _, c := range sheets {
		out = append(out, conditions.ParticipantConditions{MemberID: c.GetID(), Conditions: c.GetConditions()})
	}
	return out
}

func (b *bench) all() []conditions.ParticipantConditions {
	var sheets []*character.Character
	for _, name := range b.members {
		sheets = append(sheets, b.sheets[name])
	}
	return b.held(sheets)
}

// say adds one line to the story at an indent of depth steps.
func (b *bench) say(depth int, format string, args ...any) {
	fmt.Fprintf(&b.story, "%s%s\n", strings.Repeat("  ", depth), fmt.Sprintf(format, args...))
}

// name is a condition's reading, by the rules' own description of it.
func (b *bench) describe(c dndevents.ConditionBehavior) *conditions.DescribeConditionOutput {
	out, err := conditions.DescribeCondition(&conditions.DescribeConditionInput{Condition: c})
	require.NoError(b.t, err)
	require.NotEmpty(b.t, out.Display.Name, "a held condition must have a name the story can say")
	return out
}

// remember records the name of everything held now, so an ending can be told
// by name after the condition has gone.
func (b *bench) remember() {
	for _, name := range b.members {
		for _, c := range b.sheets[name].GetConditions() {
			d := b.describe(c)
			key := addressKey(conditions.ConditionAddressOf(b.sheets[name].GetID(), c))
			b.known[key] = d.Display.Name
			if d.Display.Keeper != "" {
				b.kept[key] = b.ids[d.Display.Keeper]
			}
		}
	}
}

func addressKey(a dndevents.ConditionAddress) string {
	return a.MemberID + "|" + a.ConditionRef + "|" + a.SourceID
}

// told finishes a step: every ending it caused, then what each holder holds.
func (b *bench) told() {
	seen := map[string]bool{}
	for _, e := range b.removals {
		if b.keeperOnlyBecauseTheLastLeft(e) {
			// The giving's own record ended on the member who held the recipient's
			// record too, only because its last recipient left: the recipient's
			// ending, told in this happening, is the one ending.
			b.ownRecord = true
			continue
		}
		name, ok := b.known[addressKey(e.Address())]
		require.True(b.t, ok, "an ending the story cannot name")
		said, err := dndfx.SayEndReason(&dndfx.SayEndReasonInput{Reason: e.Reason})
		require.NoError(b.t, err)
		line := fmt.Sprintf("%s ends on %s: %s.", name, b.ids[e.MemberID], said.Words)
		if keeper, kept := b.kept[addressKey(e.Address())]; kept {
			// A receiver's record ends because the record its keeper holds did.
			line = fmt.Sprintf("%s ends on %s: %s, who kept it up, ended it: %s.", name, b.ids[e.MemberID], keeper, said.Words)
		}
		if seen[line] {
			b.merged = true
			continue
		}
		seen[line] = true
		b.say(1, "%s", line)
	}
	b.removals = nil
	for _, name := range b.members {
		b.holds(name)
	}
	b.remember()
}

// keeperOnlyBecauseTheLastLeft is whether this ending is a giving's own record
// ending on a member because its last recipient left (members empty), while
// the recipient's record of the same giving ends on the same member in the same
// happening for another reason. Any other reason, or another member, is told.
func (b *bench) keeperOnlyBecauseTheLastLeft(e dndevents.ConditionRemovedEvent) bool {
	if e.Reason != "members_empty" {
		return false
	}
	for _, other := range b.removals {
		if other.MemberID == e.MemberID && other.ApplicationID == e.ApplicationID && other.Reason != "members_empty" {
			return true
		}
	}
	return false
}

// lastLeftWords is what a giving's own record says of its last recipient
// leaving, as the rules say it.
const lastLeftWords = "when the last one sharing it has left"

// holds says what one holder holds now: each status once, by its name, then
// what its parts say: what it does, what ends it, what it has left. One giving
// is two held records (the changing parts sit on one, the ending parts on the
// other), so the words of every record of one name are joined.
func (b *bench) holds(who string) {
	type said struct {
		does, ends, left []string
		// readable is whether the condition is read part by part; detail is what
		// the rules say of one that is not.
		readable bool
		detail   string
		// keeper is who keeps up the giving this record belongs to, when it is
		// not the member who holds it.
		keeper string
	}
	// keepsFor is a giving this member keeps up for others: its name, for
	// whom, and what ends it.
	type keeping struct {
		name            string
		receivers, ends []string
	}
	var keeps []keeping
	var names []string
	byName := map[string]*said{}
	add := func(into *[]string, words []string) {
		for _, w := range words {
			if !slices.Contains(*into, w) {
				*into = append(*into, w)
			}
		}
	}
	// A member who holds both records of one giving is its own keeper: what the
	// giving's own record says of its last recipient leaving is left out of the
	// line (a keeper who is not a recipient still reads it).
	recipientOf := map[string]bool{}
	for _, c := range b.sheets[who].GetConditions() {
		if linked, ok := c.(*conditions.LinkedCondition); ok && linked.LinkedApplicationInfo().Role == conditions.LinkedRecipient {
			recipientOf[linked.LinkedApplicationInfo().ID] = true
		}
	}
	for _, c := range b.sheets[who].GetConditions() {
		d := b.describe(c)
		if linked, ok := c.(*conditions.LinkedCondition); ok && linked.LinkedApplicationInfo().Role == conditions.LinkedCoordinator && !recipientOf[linked.LinkedApplicationInfo().ID] {
			// The giving's own record of a member who is not a receiver of it: it
			// keeps the giving up for others. What ends it is about its keeper.
			info := linked.LinkedApplicationInfo()
			k := keeping{name: d.Display.Name}
			for _, member := range info.Members {
				k.receivers = append(k.receivers, b.ids[member.Address.MemberID])
			}
			for _, words := range d.Ends {
				k.ends = append(k.ends, strings.ReplaceAll(words, "its holder", "its keeper"))
			}
			keeps = append(keeps, k)
			b.keptTold = true
			continue
		}
		if linked, ok := c.(*conditions.LinkedCondition); ok && linked.LinkedApplicationInfo().Role == conditions.LinkedCoordinator && recipientOf[linked.LinkedApplicationInfo().ID] {
			kept := d.Ends[:0:0]
			for _, words := range d.Ends {
				if words == lastLeftWords {
					b.ownRecord = true
					continue
				}
				kept = append(kept, words)
			}
			d.Ends = kept
		}
		s, ok := byName[d.Display.Name]
		if !ok {
			_, linked := c.(*conditions.LinkedCondition)
			s = &said{readable: linked, detail: d.Display.Detail}
			if d.Display.Keeper != "" {
				s.keeper = b.ids[d.Display.Keeper]
				b.keptTold = true
			}
			byName[d.Display.Name] = s
			names = append(names, d.Display.Name)
		}
		add(&s.does, d.Does)
		add(&s.ends, d.Ends)
		add(&s.left, d.Left)
	}
	if len(names) == 0 && len(keeps) == 0 {
		b.say(1, "%s holds: nothing.", who)
		return
	}
	if len(names) > 0 {
		b.say(1, "%s holds:", who)
	}
	for _, name := range names {
		s := byName[name]
		// "changes nothing" is said only of a condition read part by part whose
		// parts say nothing; one that cannot be read so is said by what the
		// rules say of it, or by the plain fact that it cannot be read here.
		does := "changes nothing"
		switch {
		case len(s.does) > 0:
			does = strings.Join(s.does, "; ")
		case !s.readable && s.detail != "":
			does = strings.TrimSuffix(s.detail, ".")
		case !s.readable:
			does = "a condition of the rules; its parts cannot be read here"
		}
		line := name + ": " + does + "."
		if len(s.ends) > 0 {
			line += " Ends " + strings.Join(s.ends, ", or ") + "."
		}
		if len(s.left) > 0 {
			line += " " + strings.Join(s.left, ". ") + "."
		}
		if s.keeper != "" {
			line += " Kept up by " + s.keeper + "."
		}
		b.say(2, "%s", line)
	}
	if len(keeps) > 0 {
		b.say(1, "%s keeps up:", who)
		for _, k := range keeps {
			b.say(2, "%s, for %s: Ends %s.", k.name, strings.Join(k.receivers, " and "), strings.Join(k.ends, ", or "))
		}
	}
}

// storyFile is where a story's text is kept.
func storyFile(name string) string { return filepath.Join("testdata", "stories", name+".txt") }

// runStory plays the steps, then checks the whole story against its file.
func runStory(t *testing.T, name, title string, steps ...step) {
	t.Helper()
	runStoryWith(t, holders, name, title, steps...)
}

// runStoryWith is runStory about the given people instead of the two every
// story is about.
func runStoryWith(t *testing.T, members []string, name, title string, steps ...step) {
	t.Helper()
	b := newBenchFor(t, members)
	b.say(0, "%s", title)
	b.say(0, "")
	for _, s := range steps {
		s(b)
	}
	b.say(0, "")
	b.say(0, "%s", storyEnd)
	if b.clock != nil {
		b.say(0, "(The test keeps world time, arms the giver's rounds, takes the rules' begin and scale messages, and publishes a lapse when a count is up.)")
	}
	if b.keptHP {
		b.say(0, "(The bench keeps the hit points and decides when a hit is the last one; in the game, resolution applies the damage and says so.)")
	}
	if b.reloaded {
		b.say(0, "(The bench saves and loads every sheet in it together, on a fresh bus, as a game that starts again would.)")
	}
	if b.rolled {
		b.say(0, "(The bench rolls a bare die and adds nothing, then removes what the answer says; at a turn's end it publishes the turn's end first, so a count runs before anything is asked. In the game the resolution will roll the real saving throw, which is the next piece.)")
	}
	if b.hitRolled && !b.hitEnded {
		b.say(0, "(The bench rolls a bare die for a hit's saving throw and adds nothing, and ends what a failure says ends; a success ends nothing. In the game the resolution rolls the real saving throw.)")
	}
	if b.hitRolled && b.hitEnded {
		b.say(0, "(The bench rolls a bare die for a hit's saving throw and adds nothing, and ends what the question says the answer ends, as it does at a turn's end. In the game the resolution rolls the real saving throw.)")
	}
	if b.replaced {
		b.say(0, "(When a giving is prepared and the rules name an older concentration of the same keeper, the bench ends the older one first, with the reason the resolution gives, before the new giving is delivered.)")
	}
	if b.namedAsks {
		b.say(0, "(When one hit asks several questions, the bench asks them in the order the held parts ask, and says which giving each belongs to.)")
	}
	if b.replacedInGroup {
		b.say(0, "(When a giving is prepared and the rules name an older giving of the same group by the same keeper, the bench ends the older one first, with the reason the resolution gives, before the new giving is delivered.)")
	}
	for _, who := range b.members {
		if len(b.dice[who]) > 0 {
			b.say(0, "(The bench had %d left to roll for %s: nothing asked for them.)", len(b.dice[who]), who)
		}
	}
	if b.keptTold {
		b.say(0, "(For a giving kept up by someone else, the bench says \"its keeper\" where the rules' own words say \"its holder\", for the giving's own record is the keeper's, and says whose it is: what ends it is about the one who keeps it up, and a receiver holds only what it changes.)")
	}
	if b.asked {
		b.say(0, "(The bench asks the sheet and says its answers. Nothing above the rules reads them yet: stopping an action, a creature not seeing or hearing, and a line that cannot be said are later pieces.)")
	}
	if b.askedSeen {
		b.say(0, "(The bench asks the sheet how its holder is seen and says its answer, each id by its last part. Nothing above the rules reads it yet: carrying it to whoever sees the creature, and playing it, are later pieces.)")
	}
	if b.ownRecord {
		b.say(0, "(When one member holds both records of a giving, the bench tells the recipient's ending, and leaves out that the giving's own record ends when its last recipient leaves.)")
	}
	if b.merged {
		b.say(0, "(The bench tells an ending once when the rules end both records of one giving with the same reason.)")
	}
	got := b.story.String()
	require.NotEmpty(t, got, "a story is never empty")
	for _, banned := range []string{"_", "{", "}", "[", "]"} {
		require.NotContains(t, got, banned, "a story is plain words")
	}
	path := storyFile(name)
	if *update {
		// got is known to be non-empty above: an empty story is never written.
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(got), 0o644))
		return
	}
	want, err := os.ReadFile(path)
	require.NoError(t, err, "no story file: run with -update once")
	if string(want) != got {
		t.Fatalf("the story differs from %s\n--- the file says\n%s\n--- the bench told\n%s", path, want, got)
	}
}

// ---------------------------------------------------------------------------
// Giving.

// gives gives a status, written in an author's words, to a holder, for a
// number of rounds when rounds is above zero.
func gives(who, statusName, authored string, rounds int) step {
	return givesFor(who, statusName, authored, rounds, 0)
}

// givesFor is gives, for a number of the holder's own turns too when turns is
// above zero: the status then keeps that count itself.
func givesFor(who, statusName, authored string, rounds, turns int) step {
	return givesUntil(who, statusName, authored, rounds, turns, nil)
}

// givesSaving is givesFor, and the holder may throw it off: a saving throw at
// the end of each of its own turns (the giver's `until: { save }`).
func givesSaving(who, statusName, authored string, rounds, turns int, save status.UntilSave) step {
	return givesUntil(who, statusName, authored, rounds, turns, &save)
}

func givesUntil(who, statusName, authored string, rounds, turns int, save *status.UntilSave) step {
	return func(b *bench) {
		in := &status.CompileInput{AllowUnreleased: true, ID: strings.ToLower(strings.ReplaceAll(statusName, " ", "-")), Status: json.RawMessage(authored)}
		if rounds > 0 || turns > 0 || save != nil {
			in.Until = &status.Until{Rounds: rounds, Save: save}
		}
		if turns > 0 {
			in.Until.Turns = &turns
		}
		compiled, err := status.Compile(in)
		require.NoError(b.t, err)
		said, err := status.Say(&status.SayInput{AllowUnreleased: true, ID: in.ID, Status: in.Status})
		require.NoError(b.t, err)
		switch {
		case rounds > 0 && turns > 0:
			b.say(0, "%s is given %s for %d of %s's turns and %d rounds.", who, compiled.Name, turns, who, rounds)
		case turns > 0:
			b.say(0, "%s is given %s for %d of %s's turns.", who, compiled.Name, turns, who)
		case rounds > 0:
			b.say(0, "%s is given %s for %d rounds.", who, compiled.Name, rounds)
		default:
			b.say(0, "%s is given %s.", who, compiled.Name)
		}
		b.say(1, "%s", said.Sentence)
		if compiled.HoldsNothing {
			b.doesWhenGiven(who, compiled)
			b.told()
			return
		}
		b.give(who, compiled)
		b.told()
	}
}

// givesFrom is one member giving a status to another: the giver is the user
// of the definition and the receiver its recipient. A status that says it is
// kept up by its giver has the giving's own record on the giver.
func givesFrom(giver, who, statusName, authored string) step {
	return func(b *bench) {
		in := &status.CompileInput{AllowUnreleased: true, ID: strings.ToLower(strings.ReplaceAll(statusName, " ", "-")), Status: json.RawMessage(authored)}
		compiled, err := status.Compile(in)
		require.NoError(b.t, err)
		said, err := status.Say(&status.SayInput{AllowUnreleased: true, ID: in.ID, Status: in.Status})
		require.NoError(b.t, err)
		b.say(0, "%s gives %s %s.", giver, who, compiled.Name)
		b.say(1, "%s", said.Sentence)
		b.giveFrom(giver, who, compiled)
		b.told()
	}
}

// givesLibrary gives a status that was not written by an author: a definition
// as the rulebook's own code composes it.
func givesLibrary(who, statusName, id, library string) step {
	return func(b *bench) {
		b.say(0, "%s is given %s.", who, statusName)
		b.give(who, &status.CompileOutput{Name: statusName, Library: json.RawMessage(library), DefinitionID: id})
		b.told()
	}
}

// givesRulebook gives a condition the rulebook's own code makes, by its id, as
// the rules give one: made from its ref and handed to the holder's sheet.
func givesRulebook(who, id string) step {
	return func(b *bench) {
		ref := core.Ref{Module: "dnd5e", Type: "conditions", ID: id}
		made, err := conditions.CreateFromRef(&conditions.CreateFromRefInput{
			Ref: ref.String(), MemberID: b.sheets[who].GetID(), SourceRef: "dnd5e:features:story"})
		require.NoError(b.t, err)
		b.say(0, "%s is given %s.", who, b.describe(made.Condition).Display.Name)
		require.NoError(b.t, dndevents.ConditionAppliedTopic.On(b.bus).Publish(b.ctx, dndevents.ConditionAppliedEvent{
			Target: b.sheets[who], Source: dndevents.ConditionSourceFeature, Condition: made.Condition}))
		b.told()
	}
}

// doesWhenGiven says what a status that only acts once did: the engine heals
// by itself; every other act it only hands back to whoever is giving.
func (b *bench) doesWhenGiven(who string, compiled *status.CompileOutput) {
	handed, healed := false, false
	for _, act := range compiled.WhenGiven {
		if act.Kind == status.WhenGivenHeal {
			b.say(1, "The engine heals %s for %d hit points.", who, act.Amount)
			healed = true
			continue
		}
		handed = true
	}
	switch {
	case handed && healed:
		b.say(1, "The engine does none of the rest itself: it hands them back to whoever is giving the status.")
	case handed:
		b.say(1, "The engine does none of this itself: it hands it back to whoever is giving the status.")
	}
	b.say(1, "Nothing is given to hold.")
}

// give does what resolution's giving does at this level: bind, admit, apply
// the coordinator, then each recipient, finishing each.
func (b *bench) give(who string, compiled *status.CompileOutput) { b.giveFrom(who, who, compiled) }

// giveFrom is give from one member to another: the giver is the definition's
// user and the receiver its recipient. The coordinator's event is about the
// member who holds the giving's own record, the recipient's about the receiver,
// as resolution publishes them.
func (b *bench) giveFrom(giver, who string, compiled *status.CompileOutput) {
	b.gave++
	applicationID := fmt.Sprintf("giving-%d", b.gave)
	b.apps[who+"|"+compiled.Name] = applicationID
	b.statusOf[compiled.DefinitionID] = compiled.Name
	defs, err := conditions.CompileDefinitions(&conditions.CompileDefinitionsInput{Data: compiled.Library})
	require.NoError(b.t, err)
	holderID := b.sheets[who].GetID()
	origin := dndevents.ConditionOrigin{Ref: core.Ref{Module: "site", Type: "statuses", ID: compiled.DefinitionID}, EntityID: "site"}
	bound, err := conditions.BindDefinition(&conditions.BindDefinitionInput{Definitions: defs.Definitions, DefinitionID: compiled.DefinitionID,
		UserID: b.sheets[giver].GetID(), RecipientID: holderID, ApplicationID: applicationID, Origin: origin})
	require.NoError(b.t, err)
	b.sayParts(compiled, bound.Spec)
	prepared, err := conditions.PrepareApplication(&conditions.PrepareApplicationInput{ID: applicationID, CoordinatorID: bound.CoordinatorID,
		Spec: bound.Spec, Origin: origin, Existing: b.all()})
	require.NoError(b.t, err)
	if old, exists := prepared.Replacement(); exists {
		// As the resolution does before it delivers: the older concentration of
		// the same keeper is ended by its owner's removal, with the reason
		// conditions.ConcentrationEndedRecast.
		if b.concentrates(old) {
			b.replaced = true
		} else {
			b.replacedInGroup = true
		}
		b.publish(dndevents.ConditionRemovedTopic.On(b.bus).Publish(b.ctx, dndevents.ConditionRemovedEvent{
			MemberID: old.MemberID, ConditionRef: old.ConditionRef, SourceID: old.SourceID, Reason: conditions.ConcentrationEndedRecast}))
	}
	owner, err := conditions.CreateApplication(&conditions.CreateApplicationInput{Prepared: prepared})
	require.NoError(b.t, err)
	holder := b.sheets[who]
	require.NoError(b.t, dndevents.ConditionAppliedTopic.On(b.bus).Publish(b.ctx, dndevents.ConditionAppliedEvent{
		Target: b.sheets[giver], Source: dndevents.ConditionSourceSite, Condition: owner.Condition, ApplicationID: applicationID}))
	for i := range bound.Spec.Recipients {
		made, err := conditions.CreateRecipient(&conditions.CreateRecipientInput{Prepared: prepared, SpecIndex: i})
		require.NoError(b.t, err)
		require.NoError(b.t, dndevents.ConditionAppliedTopic.On(b.bus).Publish(b.ctx, dndevents.ConditionAppliedEvent{
			Target: holder, Source: dndevents.ConditionSourceSite, Condition: made.Condition, ApplicationID: applicationID}))
		_, err = b.binding.FinalizeRecipient(b.ctx, &conditions.FinalizeRecipientInput{ApplicationID: applicationID, Key: made.Candidate.Key, Delivered: true})
		require.NoError(b.t, err)
	}
	require.NoError(b.t, b.binding.CheckComplete())
}

// concentrates is whether the giving's own record at an address is a
// concentration, which the rules read from the record.
func (b *bench) concentrates(address dndevents.ConditionAddress) bool {
	for _, held := range b.all() {
		if held.MemberID != address.MemberID {
			continue
		}
		for _, c := range held.Conditions {
			linked, ok := c.(*conditions.LinkedCondition)
			if !ok || conditions.ConditionAddressOf(held.MemberID, c) != address {
				continue
			}
			info, err := linked.MaintenanceInfo()
			require.NoError(b.t, err)
			return info.Concentration != nil
		}
	}
	require.Fail(b.t, "the replaced giving is not held by its keeper")
	return false
}

// sayParts says whether anything counts for the status, from the compiled
// definition and the rules' own description of its parts.
func (b *bench) sayParts(compiled *status.CompileOutput, spec conditions.ApplicationSpec) {
	described, err := dndfx.DescribeMaintenance(&dndfx.DescribeMaintenanceInput{Parts: spec.CoordinatorParts})
	require.NoError(b.t, err)
	var counts []string
	for _, d := range described.Durations {
		counts = append(counts, fmt.Sprintf("It counts its own turn ends: %d.", d.Duration.TurnEnds))
	}
	for _, p := range spec.CoordinatorParts {
		if p.Kind == dndfx.KindDuration {
			var halved struct {
				HalvedBy []string `json:"halved_by"`
			}
			require.NoError(b.t, json.Unmarshal(p.Params, &halved))
			for _, name := range halved.HalvedBy {
				counts = append(counts, fmt.Sprintf("Each time its holder is given %s, it halves the turns it has left.", name))
			}
		}
		if p.Kind == dndfx.KindEndOnSave {
			var save struct {
				Ability string `json:"ability"`
				DC      int    `json:"dc"`
				On      string `json:"on"`
				DCFrom  string `json:"dc_from"`
				EndsOn  string `json:"ends_on"`
			}
			require.NoError(b.t, json.Unmarshal(p.Params, &save))
			ability, err := abilities.GetByID(save.Ability)
			require.NoError(b.t, err)
			moment, difficulty := "At the end of each of its holder's turns", fmt.Sprintf("%d", save.DC)
			if save.On == "damaged" {
				moment = "When its holder takes damage"
			}
			if save.DCFrom == "damage" {
				difficulty = "10 or half the damage, the higher"
			}
			line := fmt.Sprintf("%s it asks for a %s saving throw of %s.", moment, strings.ToLower(ability.Display()), difficulty)
			if save.On != "" || save.EndsOn != "" {
				// Settings the giver's own save never has: say which answer ends it.
				answer := "success"
				if save.EndsOn == "failure" {
					answer = "failure"
				}
				line += " A " + answer + " ends it."
			}
			counts = append(counts, line)
		}
		if p.Kind == dndfx.KindLapse {
			counts = append(counts, "Its rounds are counted for it, from outside: the world says when they are up.")
		}
		if p.Kind == dndfx.KindEndAfterGiven {
			var waits struct {
				Given  string `json:"given"`
				Turns  int    `json:"turns"`
				Rounds int    `json:"rounds"`
			}
			require.NoError(b.t, json.Unmarshal(p.Params, &waits))
			if waits.Rounds > 0 {
				counts = append(counts, fmt.Sprintf("It waits for its holder to be given %s, then asks world time to count %d rounds.", waits.Given, waits.Rounds))
			} else {
				counts = append(counts, fmt.Sprintf("It waits for its holder to be given %s, then counts its own turn ends: %d.", waits.Given, waits.Turns))
			}
		}
	}
	if len(counts) == 0 {
		counts = append(counts, "Nothing in it counts for itself.")
	}
	for _, c := range counts {
		b.say(1, "%s", c)
	}
}

// ---------------------------------------------------------------------------
// Happenings.

func turnEnds(who string) step {
	return func(b *bench) {
		b.say(0, "%s's turn ends.", who)
		b.publish(dndevents.TurnEndTopic.On(b.bus).Publish(b.ctx, dndevents.TurnEndEvent{SubjectID: b.sheets[who].GetID(), Round: 1}))
		b.told()
	}
}

func rests(who string) step {
	return func(b *bench) {
		b.say(0, "%s rests.", who)
		b.publish(dndevents.RestTopic.On(b.bus).Publish(b.ctx, dndevents.RestEvent{CharacterID: b.sheets[who].GetID(), RestType: coreResources.ResetLongRest}))
		b.told()
	}
}

// saved is a sheet written down and read back: every sheet in the bench is
// saved, the old bus is dropped, and each is loaded onto a fresh bus.
func saved(who string) step { return savedBeforeAttach(who, nil) }

// savedBeforeAttach can install observers on the fresh bus before reattaching.
func savedBeforeAttach(who string, observe func(*bench)) step {
	return func(b *bench) {
		b.say(0, "%s's sheet is saved and loaded.", who)
		datas := map[string]*character.Data{}
		for _, name := range b.members {
			d, err := b.sheets[name].ToData()
			require.NoError(b.t, err)
			datas[name] = d
		}
		require.NoError(b.t, b.binding.Close(b.ctx))
		b.bus = events.NewEventBus()
		if observe != nil {
			observe(b)
		}
		var sheets []*character.Character
		for _, name := range b.members {
			c, err := character.Load(b.ctx, datas[name])
			require.NoError(b.t, err)
			b.sheets[name] = c
			sheets = append(sheets, c)
		}
		b.wire(sheets)
		b.reloaded = true
		b.told()
	}
}

func fightEnds(who string) step {
	return func(b *bench) {
		b.say(0, "The fight ends for %s.", who)
		b.publish(dndevents.CombatEndTopic.On(b.bus).Publish(b.ctx, dndevents.CombatEndEvent{SubjectID: b.sheets[who].GetID()}))
		b.told()
	}
}

// takesDamage is a hit for amount hit points; it says the holder dropped to zero when
// the hit takes the last hit point, as resolution reports it.
func takesDamage(who string, amount int) step { return takesDamageWith(who, amount, false) }

// takesDamageAsking takes damage, and the story says when nothing was asked of the one
// the holder takes damage. Anything a held part asks of a hit is answered either way.
func takesDamageAsking(who string, amount int) step { return takesDamageWith(who, amount, true) }

// hasHitPoints is the bench's own say of how many hit points a member has.
func hasHitPoints(who string, n int) step {
	return func(b *bench) {
		b.hp[who] = n
		b.keptHP = true
		b.say(0, "(The bench says: %s has %d hit points.)", who, n)
	}
}

func takesDamageWith(who string, amount int, sayNothingAsked bool) step {
	return func(b *bench) {
		before := b.hp[who]
		after := max(before-amount, 0)
		b.hp[who] = after
		b.say(0, "%s takes %d damage.", who, amount)
		b.keptHP = true
		b.say(1, "(The bench says: %s has %d hit points left.)", who, after)
		hit := &dndevents.DamageTakenEvent{MemberID: b.sheets[who].GetID(), Amount: amount, DroppedToZero: before > 0 && after == 0}
		b.publish(dndevents.DamageTakenTopic.On(b.bus).Publish(b.ctx, hit))
		if len(hit.FollowUps) == 0 && sayNothingAsked {
			b.say(1, "Nothing is asked of %s.", who)
		}
		b.answerHit(hit)
		b.told()
	}
}

// answerHit answers each follow-up a held part appended to a hit, as the
// resolution's runFollowUps does: the next die the story gave for the saver is
// the saving throw, and only a failure ends what the follow-up says it ends.
func (b *bench) answerHit(hit *dndevents.DamageTakenEvent) {
	for _, up := range hit.FollowUps {
		b.hitRolled = true
		queue := b.dice[b.ids[up.SaverID]]
		require.NotEmpty(b.t, queue, "the story gave the bench no die for %s", up.SaverID)
		die := queue[0]
		b.dice[b.ids[up.SaverID]] = queue[1:]
		ability, err := abilities.GetByID(string(up.Ability))
		require.NoError(b.t, err)
		outcome := "succeeds"
		if die < up.DC {
			outcome = "fails"
		}
		whose := ""
		if len(hit.FollowUps) > 1 {
			// Several questions on one hit: say which giving each belongs to.
			b.namedAsks = true
			name, ok := b.statusOf[up.Cause.EffectRef.ID]
			require.True(b.t, ok, "a question the bench cannot name")
			whose = ", for " + name
		}
		b.say(1, "%s is asked for a %s saving throw against %d%s. The bench rolls %d: it %s.", b.ids[up.SaverID], strings.ToLower(ability.Display()), up.DC, whose, die, outcome)
		// The consequence the question names for the answer, as the resolution's
		// turn-end code does: a failure's for a failure, a success's for a success.
		answer := up.OnFailure
		if die >= up.DC {
			answer = up.OnSuccess
		}
		if answer.Owner.MemberID == "" {
			continue
		}
		if die >= up.DC {
			b.hitEnded = true
		}
		b.publish(dndevents.ConditionRemovedTopic.On(b.bus).Publish(b.ctx, dndevents.ConditionRemovedEvent{
			MemberID: answer.Owner.MemberID, ConditionRef: answer.Owner.ConditionRef, SourceID: answer.Owner.SourceID, Reason: answer.Reason}))
	}
}

// asks asks a member's sheet for each of the four things a status can take
// away, and says its answers in one line: what it cannot do, with the names of
// the statuses that take it away, and what it can. The bench reads the sheet's
// own answers (Character.CannotMove, CannotAct, CannotNotice, CannotSpeak).
func asks(who string) step {
	return func(b *bench) {
		sheet := b.sheets[who]
		b.asked = true
		type answer struct {
			thing   string
			cannot  bool
			sources []string
		}
		var got []answer
		move, err := sheet.CannotMove()
		require.NoError(b.t, err)
		got = append(got, answer{"move", move.CannotMove, move.Sources})
		act, err := sheet.CannotAct()
		require.NoError(b.t, err)
		got = append(got, answer{"act", act.CannotAct, act.Sources})
		notice, err := sheet.CannotNotice()
		require.NoError(b.t, err)
		got = append(got, answer{"notice", notice.CannotNotice, notice.Sources})
		speak, err := sheet.CannotSpeak()
		require.NoError(b.t, err)
		got = append(got, answer{"speak", speak.CannotSpeak, speak.Sources})

		var cannot, can, names []string
		for _, a := range got {
			if !a.cannot {
				can = append(can, a.thing)
				continue
			}
			cannot = append(cannot, a.thing)
			for _, name := range a.sources {
				if !slices.Contains(names, name) {
					names = append(names, name)
				}
			}
		}
		line := who
		if len(cannot) > 0 {
			line += " cannot " + listWith(cannot, "or") + ": " + listWith(names, "and")
		}
		if len(cannot) > 0 && len(can) > 0 {
			line += ", and"
		}
		if len(can) > 0 {
			line += " can " + listWith(can, "and")
		}
		b.say(0, "The bench asks %s's sheet.", who)
		b.say(1, "%s.", line)
	}
}

// seenAs asks a member's sheet how it is seen and says its answer: what its body
// does (the one that plays, and any waiting behind it) and what is drawn on it,
// each with the statuses that say so; or that it is seen as nothing. The bench
// reads conditions.SeenAs over the sheet's held conditions.
func seenAs(who string) step {
	return func(b *bench) {
		b.askedSeen = true
		seen, err := conditions.SeenAs(&conditions.SeenAsInput{Conditions: b.sheets[who].GetConditions()})
		require.NoError(b.t, err)
		last := dndfx.SeenWords
		b.say(0, "The bench asks %s's sheet how %s is seen.", who, who)
		if len(seen.Body) == 0 && len(seen.Drawn) == 0 {
			b.say(1, "%s is seen as nothing.", who)
			return
		}
		if len(seen.Body) > 0 {
			b.say(1, "%s's body does %s, said by %s.", who, last(seen.Body[0].Activity), seen.Body[0].Source)
		}
		if len(seen.Body) > 1 {
			var waiting []string
			for _, doing := range seen.Body[1:] {
				waiting = append(waiting, fmt.Sprintf("%s, said by %s", last(doing.Activity), doing.Source))
			}
			b.say(1, "Waiting behind it: %s.", strings.Join(waiting, "; "))
		}
		if len(seen.Drawn) > 0 {
			var drawn []string
			for _, d := range seen.Drawn {
				drawn = append(drawn, fmt.Sprintf("%s, said by %s", last(d.Visual), listWith(d.Sources, "and")))
			}
			b.say(1, "Drawn on %s: %s.", who, strings.Join(drawn, "; "))
		}
	}
}

// listWith joins words as a person says them: "a", "a or b", "a, b or c".
func listWith(words []string, joiner string) string {
	if len(words) == 1 {
		return words[0]
	}
	return strings.Join(words[:len(words)-1], ", ") + " " + joiner + " " + words[len(words)-1]
}

// length is how long the one who gives a condition says it lasts: what is said
// of it, and the coordinator parts that carry it (a count of the holder's
// turns, a rest). The condition holds no length of its own.
type length struct {
	words string
	parts []dndfx.PartDeclaration
}

// untilEmpty is the part every giving of a shared condition carries beside its
// length (a spell's maintenance has it too): the giving ends when the last
// member it was given to has left.
var untilEmpty = dndfx.PartDeclaration{Key: "empty", Kind: dndfx.KindUntilEmpty, OnTerminal: generic.EndApplication}

// forTurns is a length of a number of its holder's own turns.
func forTurns(n int) length {
	return length{words: fmt.Sprintf("for %d of the holder's turns", n),
		parts: []dndfx.PartDeclaration{{Key: "turns", Kind: dndfx.KindDuration, OnTerminal: generic.EndApplication,
			Params: json.RawMessage(fmt.Sprintf(`{"turn_ends":%d}`, n))}, untilEmpty}}
}

// untilARest is a length that ends at a rest.
func untilARest() length {
	return length{words: "until a rest",
		parts: []dndfx.PartDeclaration{{Key: "rest", Kind: dndfx.KindEndOn, OnTerminal: generic.EndApplication,
			Params: json.RawMessage(`{"beat":"rest","reason":"rested"}`)}, untilEmpty}}
}

// givesCondition gives a condition of the rulebook BY ITS REF through a real
// application, as a spell gives one: the recipient names the ref, and the
// giver's length is the coordinator's parts. The story holds the real
// condition, not a stand-in.
func givesCondition(who string, ref *core.Ref, name string, howLong length) step {
	return func(b *bench) {
		b.gave++
		applicationID := fmt.Sprintf("giving-%d", b.gave)
		b.apps[who+"|"+name] = applicationID
		holderID := b.sheets[who].GetID()
		b.say(0, "%s is given %s %s.", who, name, strings.ReplaceAll(howLong.words, "the holder's", who+"'s"))
		origin := dndevents.ConditionOrigin{Ref: core.Ref{Module: "site", Type: "givers", ID: "story"}, EntityID: "site"}
		spec := conditions.ApplicationSpec{Name: name, CoordinatorParts: howLong.parts,
			Recipients: []conditions.RecipientSpec{{MemberID: holderID, Ref: ref.String(), AddressSourceID: holderID, Lifetime: conditions.LifetimeShared}}}
		prepared, err := conditions.PrepareApplication(&conditions.PrepareApplicationInput{ID: applicationID, CoordinatorID: holderID,
			Spec: spec, Origin: origin, Existing: b.all()})
		require.NoError(b.t, err)
		b.sayParts(nil, spec)
		owner, err := conditions.CreateApplication(&conditions.CreateApplicationInput{Prepared: prepared})
		require.NoError(b.t, err)
		holder := b.sheets[who]
		require.NoError(b.t, dndevents.ConditionAppliedTopic.On(b.bus).Publish(b.ctx, dndevents.ConditionAppliedEvent{
			Target: holder, Source: dndevents.ConditionSourceSite, Condition: owner.Condition, ApplicationID: applicationID}))
		for i := range spec.Recipients {
			made, err := conditions.CreateRecipient(&conditions.CreateRecipientInput{Prepared: prepared, SpecIndex: i})
			require.NoError(b.t, err)
			require.NoError(b.t, dndevents.ConditionAppliedTopic.On(b.bus).Publish(b.ctx, dndevents.ConditionAppliedEvent{
				Target: holder, Source: dndevents.ConditionSourceSite, Condition: made.Condition, ApplicationID: applicationID}))
			_, err = b.binding.FinalizeRecipient(b.ctx, &conditions.FinalizeRecipientInput{ApplicationID: applicationID, Key: made.Candidate.Key, Delivered: true})
			require.NoError(b.t, err)
		}
		require.NoError(b.t, b.binding.CheckComplete())
		b.told()
	}
}

// benchRolls gives the bench the dice to roll for a member, in the order the
// member is asked for saving throws. The bench rolls a bare die and adds
// nothing.
func benchRolls(who string, dice ...int) step {
	return func(b *bench) {
		if b.dice == nil {
			b.dice = map[string][]int{}
		}
		b.dice[who] = append(b.dice[who], dice...)
		words := make([]string, 0, len(dice))
		for _, d := range dice {
			words = append(words, strconv.Itoa(d))
		}
		b.say(0, "The bench will roll %s for %s.", listWith(words, "then"), who)
	}
}

// turnEndsAsking is a member's turn ending as the rules will have it: the
// turn's end is published first, so every count runs; then the topic that asks
// is published, and each follow-up a held status appended is answered with the
// next die the story gave, a success doing what the follow-up says a success
// does and a failure what it says a failure does.
func turnEndsAsking(who string) step {
	return func(b *bench) {
		b.say(0, "%s's turn ends.", who)
		b.publish(dndevents.TurnEndTopic.On(b.bus).Publish(b.ctx, dndevents.TurnEndEvent{SubjectID: b.sheets[who].GetID(), Round: 1}))
		asked := &dndevents.TurnEndChecksEvent{SubjectID: b.sheets[who].GetID(), Round: 1}
		b.publish(dndevents.TurnEndChecksTopic.On(b.bus).Publish(b.ctx, asked))
		if len(asked.FollowUps) == 0 {
			b.say(1, "Nothing is asked of %s.", who)
		}
		for _, up := range asked.FollowUps {
			b.rolled = true
			queue := b.dice[b.ids[up.SaverID]]
			require.NotEmpty(b.t, queue, "the story gave the bench no die for %s", up.SaverID)
			die := queue[0]
			b.dice[b.ids[up.SaverID]] = queue[1:]
			ability, err := abilities.GetByID(string(up.Ability))
			require.NoError(b.t, err)
			consequence, outcome := up.OnFailure, "fails"
			if die >= up.DC {
				consequence, outcome = up.OnSuccess, "succeeds"
			}
			b.say(1, "The bench rolls %d for %s's %s saving throw against %d: it %s.", die, b.ids[up.SaverID], strings.ToLower(ability.Display()), up.DC, outcome)
			if consequence.Owner.MemberID != "" {
				b.publish(dndevents.ConditionRemovedTopic.On(b.bus).Publish(b.ctx, dndevents.ConditionRemovedEvent{
					MemberID: consequence.Owner.MemberID, ConditionRef: consequence.Owner.ConditionRef, SourceID: consequence.Owner.SourceID, Reason: consequence.Reason}))
			}
		}
		b.told()
	}
}

// hitForNothing is a hit that lands for no damage: the rules report it, and
// the damage beat drops it, so no part reacts.
func hitForNothing(who string) step {
	return func(b *bench) {
		b.say(0, "%s is hit for nothing.", who)
		b.publish(dndevents.DamageTakenTopic.On(b.bus).Publish(b.ctx, &dndevents.DamageTakenEvent{
			MemberID: b.sheets[who].GetID(), Amount: 0}))
		b.told()
	}
}

// turnStarts is a holder's turn starting.
func turnStarts(who string) step {
	return func(b *bench) {
		b.say(0, "%s's turn starts.", who)
		b.publish(dndevents.TurnStartTopic.On(b.bus).Publish(b.ctx, dndevents.TurnStartEvent{SubjectID: b.sheets[who].GetID()}))
		b.told()
	}
}

// roundsUp is the world saying that the rounds a holder's status was given for
// are up.
func roundsUp(who, statusName string) step {
	return func(b *bench) {
		id, ok := b.apps[who+"|"+statusName]
		require.True(b.t, ok, "that status was never given to that holder")
		b.say(0, "The world says %s's rounds are up on %s.", statusName, who)
		b.publish(dndevents.StatusLapsedTopic.On(b.bus).Publish(b.ctx, dndevents.StatusLapsedEvent{SubjectID: b.sheets[who].GetID(), ApplicationID: id}))
		b.told()
	}
}

func (b *bench) publish(err error) {
	b.t.Helper()
	require.NoError(b.t, err)
}
