// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback_test

import (
	"flag"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"gopkg.in/yaml.v3"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec/readback"
)

const castlePath = "../testdata/world-builder-v4-castle.yaml"

// CastleSuite reads the castle back once and holds it to the file: every
// authored thing said or listed, every path real, and the gate said as ruled.
type CastleSuite struct {
	suite.Suite
	raw []byte
	doc *yaml.Node
	rb  *readback.ReadBack
}

func TestCastleSuite(t *testing.T) { suite.Run(t, new(CastleSuite)) }

func (s *CastleSuite) SetupSuite() {
	s.raw, s.rb = theCastle(s.T())
	var n yaml.Node
	s.Require().NoError(yaml.Unmarshal(s.raw, &n))
	s.doc = n.Content[0]
}

// theCastleOnce is the castle's read-back, built once per test binary and
// shared by every suite that only reads it: building it is the package's
// costliest step, and a suite that rebuilt it paid for it again.
var theCastleOnce struct {
	once sync.Once
	raw  []byte
	rb   *readback.ReadBack
	err  error
}

// castleSuites are the tests that read the shared castle.
var castleSuites = []string{
	"TestCastleSuite", "TestOneWordPreventsTheFold", "TestEveryNoteGivenOrReadSaysWho", "TestTheCastleTracesAdmitted", "TestEveryCastleConditionIDResolves", "TestEveryDeedRowIsPinned", "TestEveryCastleStepsWhenRebuildsFromItsConnections", "TestFoldEachSuite", "TestJoinsCastleSuite",
	"TestMachineCastleSuite", "TestThreadsSuite", "TestWaysCastleSuite", "TestAPassageThroughAConversationIsSaidAsItsCopy",
}

// TestMain builds the shared castle before any test runs, when the run's
// -run pattern can select a test that reads it, so no one test's clock
// carries the package's costliest step.
func TestMain(m *testing.M) {
	flag.Parse()
	pattern := flag.Lookup("test.run").Value.String()
	re, err := regexp.Compile(strings.SplitN(pattern, "/", 2)[0])
	if pattern == "" || err != nil || slices.ContainsFunc(castleSuites, re.MatchString) {
		buildTheCastle()
	}
	os.Exit(m.Run())
}

// buildTheCastle builds [theCastleOnce], once.
func buildTheCastle() {
	theCastleOnce.once.Do(func() {
		theCastleOnce.raw, theCastleOnce.err = os.ReadFile(castlePath)
		if theCastleOnce.err == nil {
			theCastleOnce.rb, theCastleOnce.err = readback.Of(theCastleOnce.raw)
		}
	})
}

// theCastle is the castle's source and its shared read-back. A test reads it
// and never changes it; a test about building it builds its own.
func theCastle(t *testing.T) ([]byte, *readback.ReadBack) {
	t.Helper()
	buildTheCastle()
	require.NoError(t, theCastleOnce.err)
	return theCastleOnce.raw, theCastleOnce.rb
}

// child is a mapping's value at key, or nil.
func child(n *yaml.Node, key string) *yaml.Node {
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return n.Content[i+1]
		}
	}
	return nil
}

// entries walks a mapping (by key) or a sequence (by index) under path.
func entries(n *yaml.Node, path string, fn func(*yaml.Node, string)) {
	if n == nil {
		return
	}
	switch n.Kind {
	case yaml.MappingNode:
		for i := 0; i+1 < len(n.Content); i += 2 {
			fn(n.Content[i+1], path+"."+n.Content[i].Value)
		}
	case yaml.SequenceNode:
		for i, c := range n.Content {
			fn(c, fmt.Sprintf("%s[%d]", path, i))
		}
	}
}

// authored is every path the read-back must account for, walked straight off
// the YAML with no help from the package under test: interactions, their
// approach, states, transitions and outcomes; every line, its check, each
// requirement, its advance, each answer row and each grant; every post and
// pass; every routine, state, wake and table row; every creature and what it
// holds, runs and waits on; every door, prop, exit, ending, record, side,
// stat block and bundle.
func (s *CastleSuite) authored() []string {
	var out []string
	add := func(p string) { out = append(out, p) }
	lines := func(n *yaml.Node, path string) {
		entries(n, path, func(o *yaml.Node, op string) {
			add(op)
			if child(o, "check") != nil {
				add(op + ".check")
			}
			if child(o, "advance") != nil {
				add(op + ".advance")
			}
			if r := child(o, "requires"); r != nil {
				if r.Kind == yaml.SequenceNode {
					entries(r, op+".requires", func(_ *yaml.Node, p string) { add(p) })
				} else {
					add(op + ".requires")
				}
			}
			for _, verdict := range []string{"success", "failure"} {
				entries(child(o, verdict), op+"."+verdict, func(row *yaml.Node, rp string) {
					add(rp)
					// A row's give is one note at `.give`, or a list of them
					// (rpg-project#1417), each said at its own `.give[n]`.
					if give := child(row, "give"); give != nil && give.Kind == yaml.SequenceNode {
						for n := range give.Content {
							add(fmt.Sprintf("%s.give[%d]", rp, n))
						}
					} else if give != nil {
						add(rp + ".give")
					}
				})
			}
		})
	}
	entries(child(s.doc, "interactions"), "interactions", func(in *yaml.Node, p string) {
		add(p)
		if child(in, "approach") != nil {
			add(p + ".approach")
		}
		entries(child(in, "outcomes"), p+".outcomes", func(list *yaml.Node, op string) {
			entries(list, op, func(c *yaml.Node, ip string) {
				if child(c, "give") != nil {
					ip += ".give"
				}
				if child(c, "arrest") != nil {
					ip += ".arrest"
				}
				if child(c, "jail") != nil {
					ip += ".jail"
				}
				add(ip)
			})
		})
		entries(child(child(in, "recipe"), "states"), p+".recipe.states", func(st *yaml.Node, sp string) {
			add(sp)
			entries(child(st, "transitions"), sp+".transitions", func(_ *yaml.Node, tp string) { add(tp) })
		})
	})
	entries(child(s.doc, "behaviorDefinitions"), "behaviorDefinitions", func(def *yaml.Node, p string) {
		add(p)
		entries(child(child(def, "recipe"), "states"), p+".recipe.states", func(st *yaml.Node, sp string) {
			add(sp)
			entries(child(st, "transitions"), sp+".transitions", func(_ *yaml.Node, tp string) { add(tp) })
		})
		entries(child(def, "table"), p+".table", func(rows *yaml.Node, kp string) {
			entries(rows, kp, func(_ *yaml.Node, rp string) { add(rp) })
		})
	})
	gp := child(child(s.doc, "room"), "room")
	entries(child(gp, "monsterDeclarations"), "room.room.monsterDeclarations", func(_ *yaml.Node, p string) { add(p) })
	entries(child(gp, "monsterBindings"), "room.room.monsterBindings", func(b *yaml.Node, p string) {
		for _, k := range []string{"holds", "arrives", "blockingStates"} {
			if child(b, k) != nil {
				add(p + "." + k)
			}
		}
		entries(child(b, "behaviors"), p+".behaviors", func(_ *yaml.Node, bp string) { add(bp) })
		entries(child(b, "posts"), p+".posts", func(post *yaml.Node, pp string) {
			add(pp)
			if child(post, "pass") != nil {
				add(pp + ".pass")
			}
		})
		lines(child(b, "options"), p+".options")
	})
	entries(child(gp, "doorBindings"), "room.room.doorBindings", func(_ *yaml.Node, p string) { add(p) })
	entries(child(gp, "propBindings"), "room.room.propBindings", func(b *yaml.Node, p string) {
		add(p)
		lines(child(b, "options"), p+".options")
	})
	entries(child(s.doc, "factions"), "factions", func(f *yaml.Node, p string) {
		add(p)
		lines(child(f, "options"), p+".options")
	})
	for _, list := range []string{"exits", "endings", "intel", "dispositions", "templates", "bundles"} {
		entries(child(s.doc, list), list, func(_ *yaml.Node, p string) { add(p) })
	}
	return out
}

// TestNothingSkippedSilently holds every authored thing to the read-back: it
// is the path of a statement or it is in the not-yet-said list.
func (s *CastleSuite) TestNothingSkippedSilently() {
	said := map[string]bool{}
	for _, st := range s.rb.Statements() {
		said[st.Path] = true
	}
	for _, u := range s.rb.NotYetSaid {
		said[u.Path] = true
	}
	authored := s.authored()
	s.Require().Greater(len(authored), 400, "the walk found the castle's authored things")
	for _, p := range authored {
		s.True(said[p], "authored %s is neither said nor listed as not yet said", p)
	}
}

// TestEveryPathIsWhereItIsSet holds every statement's path to the file: it
// names a node the author wrote.
func (s *CastleSuite) TestEveryPathIsWhereItIsSet() {
	for _, st := range s.rb.Statements() {
		if st.Path == readback.EngineRule {
			continue
		}
		s.NotNil(resolve(s.doc, st.Path), "statement %q names %s, which the file does not have", st.Sentence, st.Path)
	}
}

// resolve walks a refusal-form path through the authored tree.
func resolve(n *yaml.Node, path string) *yaml.Node {
	for _, part := range strings.Split(path, ".") {
		key, rest, _ := strings.Cut(part, "[")
		if key != "" {
			n = child(n, key)
		}
		for rest != "" {
			var idx int
			if _, err := fmt.Sscanf(rest, "%d]", &idx); err != nil || n == nil || n.Kind != yaml.SequenceNode || idx >= len(n.Content) {
				return nil
			}
			n = n.Content[idx]
			_, rest, _ = strings.Cut(rest, "[")
		}
		if n == nil {
			return nil
		}
	}
	return n
}

// statement finds the one statement at path of kind, failing when absent.
func (s *CastleSuite) statement(kind readback.Kind, path string) readback.Statement {
	for _, st := range s.rb.Statements() {
		if st.Kind == kind && st.Path == path {
			return st
		}
	}
	s.Require().Failf("no statement", "no %s statement at %s", kind, path)
	return readback.Statement{}
}

// TestThreeGuardsHoldTheGate: every gate guard holds the gate door and lets
// through whom it has noted `admitted` about.
func (s *CastleSuite) TestThreeGuardsHoldTheGate() {
	for _, post := range []struct{ who, state, name string }{
		{"gate-1", "posted", "Guard (gate-1)"},
		{"gate-2", "ready", "Guard (gate-2)"},
		{"captain", "ready", "Guard Captain (captain)"},
	} {
		at := fmt.Sprintf("room.room.monsterBindings.%s.posts.%s", post.who, post.state)
		hold := s.statement(readback.KindPost, at)
		s.Contains(hold.Sentence, post.name+" holds the door `gate-wall-door`")
		s.Contains(hold.Sentence, "every creature not allied with "+post.name+" is barred")
		pass := s.statement(readback.KindPass, at+".pass")
		s.Contains(pass.Sentence, post.name+" lets a walker through that post, as an ally walks, when "+
			post.name+" has noted `admitted` about the walker.")
	}
}

// TestTheAlarmIsShoutedAndTeachesWhomItReaches: the castle's alarm rows are
// authored `shout` (rpg-project#933), and the read-back says so, and says the
// fact goes to whoever the words reach, seen or not.
func (s *CastleSuite) TestTheAlarmIsShoutedAndTeachesWhomItReaches() {
	found := false
	for _, st := range s.rb.Statements() {
		if st.Kind != readback.KindRoutineRow || !strings.Contains(st.Sentence, "learns the fact `alarm-raised`") {
			continue
		}
		found = true
		s.Contains(st.Sentence, "shouts “", "an alarm row is shouted: %s", st.Sentence)
		s.Contains(st.Sentence, "'s room and the next room over")
		s.Contains(st.Sentence, "whether or not they see")
		s.NotContains(st.Sentence, "or hears the voice", "the old sight-or-voice audience is gone")
	}
	s.True(found, "the castle's alarm rows are said")
}

// TestALineSaysItsLoudnessAndWhoPerceivesWhat: every line says how loudly it
// is said and the rule every member's version follows (rpg-project#933).
func (s *CastleSuite) TestALineSaysItsLoudnessAndWhoPerceivesWhat() {
	st := s.statement(readback.KindLine, "room.room.monsterBindings.captain.options[0]")
	s.Contains(st.Sentence, "It is said at `speak` (the default): its words reach everyone in the speaker's room")
	s.Contains(st.Sentence, fmt.Sprintf("and anyone in the next room within %d feet of the speaker by the way through an open doorway",
		encounter.SpeechCarryFeet), "the spoken reach through a doorway, from the engine's own constant (rpg-project#953)")
	s.Contains(st.Sentence, "and whoever it is said to, wherever they stand")
	s.Contains(st.Sentence, "whoever the words reach and does not see the speaker hears the words — and which line it was, "+
		"the roll, whether it worked and what it taught — from someone unnamed")
	s.Contains(st.Sentence, "whoever only sees it said learns neither the words, which line it was, whether it worked, nor what it taught")
}

// TestTheCaptainGoesIn: the captain's routine wakes on the topic and walks
// to the hall.
func (s *CastleSuite) TestTheCaptainGoesIn() {
	wake := s.statement(readback.KindRoutineWake, "behaviorDefinitions.captain-policy.recipe.states.ready.transitions[2]")
	s.Contains(wake.Sentence, "In the state `ready`, when Guard Captain (captain) notes a topic about someone")
	s.Contains(wake.Sentence, "if Guard Captain (captain) has noted `admitted` about anyone")
	s.Contains(wake.Sentence, "Guard Captain (captain) moves to the state `in-hall`")
	walk := s.statement(readback.KindRoutineRow, "behaviorDefinitions.captain-policy.table.in-hall[0]")
	s.Contains(walk.Sentence, "Guard Captain (captain) walks toward the cell q 3, r -9")
	tick := s.statement(readback.KindRoutineWake, "behaviorDefinitions.captain-policy.recipe.states.in-hall.transitions[2]")
	s.Contains(tick.Sentence, "acts from its own `in-hall` rows")
}

// TestTheFoldedFormDropsNothing: every statement is stood for by a folded
// entry that carries its path.
func (s *CastleSuite) TestTheFoldedFormDropsNothing() {
	carried := map[string]bool{}
	var walk func(it readback.Item)
	walk = func(it readback.Item) {
		for _, p := range it.Paths {
			carried[p] = true
		}
		for _, c := range it.Items {
			walk(c)
		}
	}
	for _, sec := range s.rb.Folded() {
		for _, it := range sec.Items {
			walk(it)
		}
	}
	for _, st := range s.rb.Statements() {
		s.True(carried[st.Path], "statement at %s (%s) has no folded entry", st.Path, st.Kind)
	}
}

// TestTheFoldedFormIsNarrow: no folded line is wider than 160 columns.
func (s *CastleSuite) TestTheFoldedFormIsNarrow() {
	for _, line := range strings.Split(s.rb.FoldedText(), "\n") {
		s.LessOrEqual(len([]rune(line)), 160, line)
	}
}

// TestTheDoorSaysAllItsHolders: a door with several posts says that one
// holder's pass is not enough while another posted holder bars the walker.
func (s *CastleSuite) TestTheDoorSaysAllItsHolders() {
	door := s.statement(readback.KindDoorHold, "room.room.doorBindings.gate-wall-door").Sentence
	s.Contains(door, "held by the posts of Guard (gate-1), Guard (gate-2) and Guard Captain (captain)")
	s.Contains(door, "stays barred to a walker while any one posted holder not allied with the walker does not let that walker through")
	s.Contains(s.rb.FoldedText(), "but the door has other holders, and stays barred")
}

// TestTheGuardsAnswerShoutsNotTalk: the read-back says the raised voice a
// post and a knight answer (rpg-project#933), as the engine judges it.
func (s *CastleSuite) TestTheGuardsAnswerShoutsNotTalk() {
	wake := s.statement(readback.KindRoutineWake, "behaviorDefinitions.gate-1-policy.recipe.states.posted.transitions[5]")
	s.Contains(wake.Sentence, "when Guard (gate-1) hears a sound (a line a character says is heard at once, as it is said), if it happened within 6 cells of Guard (gate-1) and "+
		"(NOT (what Guard (gate-1) heard was a `voice`), or what Guard (gate-1) heard was a voice at `shout` or louder "+
		"(a clang, a crash or a boom is at no loudness)), Guard (gate-1) moves to the state `alert`")
	row := s.statement(readback.KindRoutineRow, "behaviorDefinitions.keep-1-policy.table.time[5]")
	s.Contains(row.Sentence, "heard a `voice` sound at `shout` or louder within the last 3 rounds")
}

// TestTheShoutAtTheGateSaysItsReach: the stranger's shouted line
// (rpg-project#933) says it is shouted and reaches the next room — the
// gatehouse, whose guards catch it unseen.
func (s *CastleSuite) TestTheShoutAtTheGateSaysItsReach() {
	st := s.statement(readback.KindLine, "room.room.monsterBindings.pedlar.options[1]")
	s.Contains(st.Sentence, "“Oi! Pedlar! What have you got to sell?” (`hail-the-pedlar`)")
	s.Contains(st.Sentence, "It is said at `shout` (authored): its words reach everyone in the speaker's room and the next room over")
	s.Contains(st.Sentence, "It is a plain line")
}

// TestTheFoldedShoutSaysItIsShouted: the folded form the operator reads says
// a line authored louder than speech is (rpg-project#933), and a spoken line
// says nothing of its loudness.
func (s *CastleSuite) TestTheFoldedShoutSaysItIsShouted() {
	var shouted, spoken string
	for _, line := range strings.Split(strings.Join(strings.Fields(s.rb.FoldedText()), " "), " - ") {
		switch {
		case strings.Contains(line, "(`hail-the-pedlar`), said to"):
			shouted = line
		case strings.Contains(line, "(`tonight`), said to"):
			spoken = line
		}
	}
	s.Contains(shouted, "said to the commoner; shouted: its words reach the next room over; plain: rolls nothing")
	s.NotEmpty(spoken, "precondition: the stranger's spoken line is folded too")
	s.NotContains(spoken, "shouted", "a spoken line says nothing of its loudness")
	s.NotContains(spoken, "its words reach")
}

// TestAWatcherOfTheCaptainsAnswerIsToldOnlyThatHeAnswered: the read-back
// says what the engine does (rpg-project#948, castletest's
// TestMadKingTheStandAsidesPickTellsAWatcherNothing): one who sees the
// captain answer the stand-aside and caught none of it is told only that he
// answered.
func (s *CastleSuite) TestAWatcherOfTheCaptainsAnswerIsToldOnlyThatHeAnswered() {
	found := false
	for _, st := range s.rb.Statements() {
		if st.Kind == readback.KindLineRow && strings.Contains(st.Sentence, "Stand aside or bleed.") {
			found = true
			s.Contains(st.Sentence, "whoever sees Guard Captain (captain) answer and caught none of the line is told only that "+
				"Guard Captain (captain) answered and what Guard Captain (captain) is seen doing, and, if they see the speaker, sees the line said without its words")
		}
	}
	s.True(found, "the stand-aside's answer rows are said")
}

// TestAStateChangeReachesTheWholeRun: a routine's state change says that the
// change and its reason reach every member of the run, wherever they are,
// whether or not they saw or heard what caused it (rpg-project#948) — true
// against the engine (castletest's TestMadKingAStateChangeReachesTheWholeRun:
// a watcher who caught none of the stand-aside, and a member in the great
// hall who saw nothing of it, are both told the captain's `ready -> cowed`,
// "stood aside").
func (s *CastleSuite) TestAStateChangeReachesTheWholeRun() {
	found := false
	for _, st := range s.rb.Statements() {
		if st.Kind == readback.KindRoutineWake && strings.Contains(st.Sentence, "Guard Captain (captain) moves to the state `cowed`") &&
			strings.Contains(st.Sentence, "“stood aside”") {
			found = true
			s.Contains(st.Sentence, "the change and its reason reach every member of the run, wherever they are, "+
				"whether or not they saw or heard what caused it")
		}
	}
	s.True(found, "the captain's stand-aside transition is said")
}

// TestTheGrateIsDoneNotSaid (rpg-project#959): the grate's way up says back
// as something done — seen, not heard — with the words a witness shown it is
// told, and its row as done, not said.
func (s *CastleSuite) TestTheGrateIsDoneNotSaid() {
	const base = "room.room.propBindings.grate.options[0]"
	line := s.statement(readback.KindLine, base).Sentence
	s.Contains(line, "offers something to do")
	s.Contains(line, "Nobody hears it")
	s.Contains(s.statement(readback.KindConcealment, "concealments.kitchen-passage").Sentence, "seeing someone use something it hides")
	s.Contains(line, "“lifts the grate by the hearth and climbs down into the dark”")
	s.NotContains(line, "can say")
	s.Contains(line, "a watcher who sees it done, and sees where it stands, comes to know the secret by sight")
	s.NotContains(s.statement(readback.KindLine, "room.room.propBindings.altar.options[0]").Sentence, "secret",
		"the altar hides nothing")
	s.Contains(s.statement(readback.KindLineGrant, base+".success[0].relocate").Sentence, "is done,")
}

// TestTheCaptainLeavesOnALie: the read-back says the captain's step on a
// line heard (rpg-project#1000) in plain words — the line heard at once, a
// claim that failed, and what he holds about the one he heard, whom he
// knows only by seeing — with the topic it asks for as a connection.
func (s *CastleSuite) TestTheCaptainLeavesOnALie() {
	wake := s.statement(readback.KindRoutineWake, "behaviorDefinitions.captain-policy.recipe.states.in-hall.transitions[1]")
	s.Contains(wake.Sentence, "In the state `in-hall`, when Guard Captain (captain) hears a sound (a line a character says is heard at once, as it is said), "+
		"if what Guard Captain (captain) heard was a claim that failed and Guard Captain (captain) has noted `admitted` about the one "+
		"Guard Captain (captain) heard (Guard Captain (captain) knows who only by seeing them), Guard Captain (captain) moves to the state `back-to-gate`")
	s.True(connected(wake, "topic", "admitted", "asks"), wake.Sentence)
	s.True(connected(wake, readback.ConnCondition, "heard.claim", "asks"), "the claim it hears is drawn: %v", wake.Connects)
	walk := s.statement(readback.KindRoutineRow, "behaviorDefinitions.captain-policy.table.back-to-gate[0]")
	s.Contains(walk.Sentence, "Guard Captain (captain) walks toward the cell q -4, r 8")
	// Back at the gate he keeps it: the same post as in `ready`.
	post := s.statement(readback.KindPost, "room.room.monsterBindings.captain.posts.back-to-gate")
	s.Contains(post.Sentence, "Guard Captain (captain) holds the door `gate-wall-door`")
	pass := s.statement(readback.KindPass, "room.room.monsterBindings.captain.posts.back-to-gate.pass")
	s.Contains(pass.Sentence, "when Guard Captain (captain) has noted `admitted` about the walker")
}

// THE COOK'S STATUSES ARE SAID (rpg-project#1024, rpg-project#1932): each
// status the site names once, by id, at the first path it is named at, and
// under the `help` and `taste` lines' wins the grant, connected to it. Its
// words are the world's, so the read-back says the id, never a name.
func (s *CastleSuite) TestTheCooksStatusesAreSaid() {
	for _, tc := range []struct{ id, path string }{
		{"warmed-up", "room.room.monsterBindings.cook.options[4].success[0].apply_status"},
		{"feasted", "room.room.monsterBindings.cook.options[5].success[0].apply_status"},
	} {
		var declared, given *readback.Statement
		for _, st := range s.rb.Statements() {
			switch {
			case st.Kind == readback.KindStatus && st.About.ID == tc.id:
				declared = &st
			case st.Kind == readback.KindLineGrant && st.Path == tc.path:
				given = &st
			}
		}
		s.Require().NotNil(declared, "the named status %s is said", tc.id)
		s.Equal(tc.path+".status", declared.Path)
		s.Contains(declared.Sentence, "The status `"+tc.id+"` is named by this site at `"+tc.path+".status`; the world's list holds its words")
		s.Require().NotNil(given, "the row that gives %s is said", tc.id)
		s.Contains(given.Sentence, "the speaker, whether or not anyone sees them, is given the status `"+tc.id+"`. The rules")
		s.Contains(given.Connects, readback.Connection{Kind: readback.ConnStatus, ID: tc.id, Role: readback.RoleGives})
		s.Contains(given.Connects, readback.Connection{Kind: readback.ConnWho, ID: "speaker", Role: readback.RoleReceives, At: tc.id})
	}
}

// THE CHAPEL'S PRAYER IS SAID (rpg-project#1036): the named status `prayed`
// has its statement, and the altar's `pray` row says the speaker is given it.
func (s *CastleSuite) TestTheAltarsPrayerStatusIsSaid() {
	const path = "room.room.propBindings.altar.options[1].success[0].apply_status"
	var declared, given *readback.Statement
	for _, st := range s.rb.Statements() {
		switch {
		case st.Kind == readback.KindStatus && st.About.ID == "prayed":
			declared = &st
		case st.Kind == readback.KindLineGrant && st.Path == path:
			given = &st
		}
	}
	s.Require().NotNil(declared, "the named status prayed is said")
	s.Equal(path+".status", declared.Path)
	s.Require().NotNil(given, "the altar's pray row is said")
	s.Contains(given.Sentence, "the one who did it, whether or not anyone sees them, is given the status `prayed`. The rules")
	s.Contains(given.Connects, readback.Connection{Kind: readback.ConnStatus, ID: "prayed", Role: readback.RoleGives})
	s.Contains(given.Connects, readback.Connection{Kind: readback.ConnWho, ID: "speaker", Role: readback.RoleReceives, At: "prayed"})
}

// THE HALL GUARD HOLDS WHOM HE SEES (rpg-project#990): `push-past` missed
// gives `held` to the speaker's party in his sight, said in plain words and
// connected to the who-word that receives it.
func (s *CastleSuite) TestTheHallGuardsHoldSaysWhoReceivesIt() {
	const path = "room.room.monsterBindings.hall-1.options[0].failure[0].apply_status"
	var given *readback.Statement
	for _, st := range s.rb.Statements() {
		if st.Kind == readback.KindLineGrant && st.Path == path {
			given = &st
		}
	}
	s.Require().NotNil(given, "the row that holds the party is said")
	s.Contains(given.Sentence, "each member of the speaker's party that")
	s.Contains(given.Sentence, "sees at that moment (the speaker too, if seen) is given the status `held`. The rules")
	s.Contains(given.Connects, readback.Connection{Kind: readback.ConnWho, ID: "party_in_sight", Role: readback.RoleReceives, At: "held"})
}
