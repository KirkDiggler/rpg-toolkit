// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strconv"

	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/play/pieces"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

// A WRITTEN GAME (rpg-project#1681, ruling 39): the table builds its game from
// the game the author wrote in keys, as the site compiled it
// (dungeonspec.CompiledWrittenGame, rpg-project#1680).
//
// THIS PACKAGE DOES NOT IMPORT dungeonspec: the compiled game arrives as the JSON
// it marshals to, read here into this file's own structs, whose keys are the
// author's. A key this file does not know is refused by name, so a compiler that
// grows a key this table cannot play is told at once.
//
// WHAT THE BUILD ADDS, and nothing else: for a game of pieces, the table's own
// scores (`rolls`, `watch-next`, `watch-marked`, and the made-count of each
// face-turning move, `<move>-made`). Those names are the table's: a game that
// writes one is refused by name.

// WrittenGameInput is the input to WrittenGame.
type WrittenGameInput struct {
	// ID and Name are the game's id (its key under `games:`) and name.
	ID, Name string
	// Written is the compiled written game as JSON.
	Written json.RawMessage
}

type writtenGame struct {
	Pieces           map[string]writtenPiece `json:"pieces"`
	Places           map[string]writtenPlace `json:"places"`
	EachPlayerStarts []writtenStart          `json:"eachPlayerStarts"`
	Scores           map[string]writtenScore `json:"scores"`
	Steps            []writtenStep           `json:"steps"`
	Moves            map[string]writtenMove  `json:"moves"`
	On               []writtenEffect         `json:"on"`
	Winner           *writtenWinner          `json:"winner"`
	Tie              string                  `json:"tie"`
	ShowBeatSeconds  int                     `json:"showBeatSeconds"`
	Words            map[string]Forms        `json:"words"`
}

type writtenPiece struct {
	Kind  string        `json:"kind"`
	Faces []writtenFace `json:"faces"`
}

type writtenFace struct {
	Face  int `json:"face"`
	Value int `json:"value"`
}

type writtenPlace struct {
	SeenBy string   `json:"seenBy"`
	Show   string   `json:"show"`
	Slots  []string `json:"slots"`
}

type writtenStart struct {
	Pieces int    `json:"pieces"`
	Of     string `json:"of"`
	In     string `json:"in"`
}

type writtenScore struct {
	Shared    bool `json:"shared"`
	PerPlayer bool `json:"perPlayer"`
	PerHand   bool `json:"perHand"`
	Start     int  `json:"start"`
}

type writtenTest struct {
	Place       string `json:"place"`
	Holds       *int   `json:"holds"`
	Empty       *bool  `json:"empty"`
	PlayersLeft *int   `json:"playersLeft"`
	Score       string `json:"score"`
	Reaches     *int   `json:"reaches"`
	Below       *int   `json:"below"`
}

type writtenStep struct {
	Open *struct {
		Cost string `json:"cost"`
		Into string `json:"into"`
	} `json:"open"`
	Turns *struct {
		Moves    []string      `json:"moves"`
		DoneWhen []writtenTest `json:"doneWhen"`
		EndsWhen []writtenTest `json:"endsWhen"`
	} `json:"turns"`
	Round *struct {
		Moves []string `json:"moves"`
	} `json:"round"`
	Repeat *struct {
		Until []writtenTest  `json:"until"`
		Raise map[string]int `json:"raise"`
		Steps []writtenStep  `json:"steps"`
	} `json:"repeat"`
	Settle *struct {
		From string `json:"from"`
	} `json:"settle"`
	Group *struct {
		Of     string `json:"of"`
		Method string `json:"method"`
		Beats  string `json:"beats"`
		Into   string `json:"into"`
	} `json:"group"`
}

type writtenMove struct {
	OnYourTurn  bool           `json:"onYourTurn"`
	OncePerHand bool           `json:"oncePerHand"`
	When        []writtenTest  `json:"when"`
	Does        *writtenDoes   `json:"does"`
	Asks        *writtenAsks   `json:"asks"`
	Sets        string         `json:"sets"`
	Pays        map[string]int `json:"pays"`
	OutBelow    string         `json:"outBelow"`
}

type writtenDoes struct {
	Roll    string `json:"roll"`
	Reveal  string `json:"reveal"`
	Move    string `json:"move"`
	Turn    string `json:"turn"`
	Into    string `json:"into"`
	Rest    string `json:"rest"`
	AtLeast *int   `json:"atLeast"`
	Pick    string `json:"pick"`
	To      []int  `json:"to"`
}

type writtenAsks struct {
	Skill string `json:"skill"`
	Save  string `json:"save"`
}

type writtenEffect struct {
	Moment string        `json:"moment"`
	Move   string        `json:"move"`
	To     string        `json:"to"`
	When   []writtenTest `json:"when"`
	Give   *struct {
		Status string          `json:"status"`
		Block  json.RawMessage `json:"block"`
	} `json:"give"`
}

type writtenWinner struct {
	Lowest  string `json:"lowest"`
	Highest string `json:"highest"`
	Of      string `json:"of"`
}

// The names the table's cup rules read a game of pieces by: its own rules
// (spelling page, section 1: the watch, the beat on a show, the cup).
var cupPlaces = []string{placeCold, placeCup, placeShown, placeKept}
var cupMoves = []string{moveRoll, moveShow, moveKeep, moveWatch}

// WrittenGame builds the game a table plays from a written game: the game as
// handplay rules, and, for a game of pieces, what the table's cup rules read
// off it (the dice, the faces' values, the slots, the beat and the face-turning
// moves as cheats). It refuses, with ErrBadSettings and the reason, a game the
// table or the engine cannot play. A game with no pieces is played by its own
// steps; one with pieces by the table's cup rules, whose names it must use.
func WrittenGame(in *WrittenGameInput) (Game, error) {
	if in == nil {
		return Game{}, fmt.Errorf("%w: WrittenGame", ErrNilInput)
	}
	fail := func(format string, args ...any) (Game, error) {
		return Game{}, fmt.Errorf("%w: written game %q: %s", ErrBadSettings, in.ID, fmt.Sprintf(format, args...))
	}
	var w writtenGame
	dec := json.NewDecoder(bytes.NewReader(in.Written))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&w); err != nil {
		return fail("%v", err)
	}
	b := &builder{w: w, id: in.ID}
	rules, err := b.rules()
	if err != nil {
		return fail("%v", err)
	}
	rules.Play.ID, rules.Play.Name = in.ID, in.Name
	out := Game{ID: in.ID, Name: in.Name, RollBeatSeconds: w.ShowBeatSeconds, Authored: &rules, Words: maps.Clone(w.Words)}
	if err := checkWords(out.Words); err != nil {
		return fail("%v", err)
	}
	if len(w.Pieces) > 0 {
		cup, err := b.cup(&rules)
		if err != nil {
			return fail("%v", err)
		}
		out.Slots = cup.slots
	}
	if err := rules.Check(); err != nil {
		return Game{}, fmt.Errorf("%w: written game %q: %w", ErrBadSettings, in.ID, err)
	}
	if out.hasPieces() {
		if err := factsOf(out).Rules.check(); err != nil {
			return fail("%v", err)
		}
	}

	return out, nil
}

type builder struct {
	w  writtenGame
	id string
}

// moveOrder is the moves in the order the steps list them, then the rest by name.
func (b *builder) moveOrder() []string {
	var out []string
	var walk func(steps []writtenStep)
	walk = func(steps []writtenStep) {
		for _, s := range steps {
			if s.Turns != nil {
				out = appendNew(out, s.Turns.Moves...)
			}
			if s.Round != nil {
				out = appendNew(out, s.Round.Moves...)
			}
			if s.Repeat != nil {
				walk(s.Repeat.Steps)
			}
		}
	}
	walk(b.w.Steps)

	return appendNew(out, sortedNames(b.w.Moves)...)
}

func appendNew(list []string, names ...string) []string {
	for _, n := range names {
		if n != "" && !slices.Contains(list, n) {
			list = append(list, n)
		}
	}

	return list
}

func sortedNames[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)

	return out
}

// placeOrder is the places in the order the game first names them.
func (b *builder) placeOrder() []string {
	var out []string
	for _, s := range b.w.EachPlayerStarts {
		out = appendNew(out, s.In)
	}
	for _, name := range b.moveOrder() {
		m := b.w.Moves[name]
		for _, t := range m.When {
			out = appendNew(out, t.Place)
		}
		if d := m.Does; d != nil {
			out = appendNew(out, d.Roll, d.Reveal, d.Move, d.Turn, d.Into, d.Rest)
		}
	}
	if b.w.Winner != nil {
		out = appendNew(out, b.w.Winner.Of)
	}

	return appendNew(out, sortedNames(b.w.Places)...)
}

// scoreOrder is the scores in the order the game first names them.
func (b *builder) scoreOrder() []string {
	var out []string
	var walk func(steps []writtenStep)
	walk = func(steps []writtenStep) {
		for _, s := range steps {
			if s.Open != nil {
				out = appendNew(out, s.Open.Into)
			}
			if s.Repeat != nil {
				out = appendNew(out, sortedNames(s.Repeat.Raise)...)
				walk(s.Repeat.Steps)
			}
			if s.Settle != nil {
				out = appendNew(out, s.Settle.From)
			}
			if g := s.Group; g != nil {
				out = appendNew(out, g.Of, g.Beats, g.Into)
			}
		}
	}
	walk(b.w.Steps)
	for _, name := range b.moveOrder() {
		m := b.w.Moves[name]
		for _, t := range m.When {
			out = appendNew(out, t.Score)
		}
		out = appendNew(out, m.Sets)
		out = appendNew(out, sortedNames(m.Pays)...)
		out = appendNew(out, m.OutBelow)
	}

	return appendNew(out, sortedNames(b.w.Scores)...)
}

func testsOf(in []writtenTest) ([]game.Test, error) {
	var out []game.Test
	for _, t := range in {
		if t.Reaches != nil && t.Below != nil {
			return nil, fmt.Errorf("a test names both reaches and below: write one of them: %+v", t)
		}
		switch {
		case t.Place != "" && t.Holds != nil:
			out = append(out, game.Test{Kind: game.TestHolds, Count: t.Place, N: *t.Holds})
		case t.Place != "" && t.Empty != nil && *t.Empty:
			out = append(out, game.Test{Kind: game.TestEmpty, Count: t.Place})
		case t.Place != "" && t.Empty != nil:
			out = append(out, game.Test{Kind: game.TestNotEmpty, Count: t.Place})
		case t.PlayersLeft != nil:
			out = append(out, game.Test{Kind: game.TestPlayersLeft, N: *t.PlayersLeft})
		case t.Score != "" && t.Reaches != nil:
			out = append(out, game.Test{Kind: game.TestReaches, Count: t.Score, N: *t.Reaches})
		case t.Score != "" && t.Below != nil:
			out = append(out, game.Test{Kind: game.TestBelow, Count: t.Score, N: *t.Below})
		default:
			return nil, fmt.Errorf("a test names no count the table reads: %+v", t)
		}
	}

	return out, nil
}

func stepsOf(in []writtenStep) ([]game.Step, error) {
	var out []game.Step
	for i, s := range in {
		switch {
		case s.Open != nil:
			out = append(out, game.Step{Word: game.StepOpen, Cost: s.Open.Cost, Into: s.Open.Into})
		case s.Turns != nil:
			done, err := testsOf(s.Turns.DoneWhen)
			if err != nil {
				return nil, err
			}
			until, err := testsOf(s.Turns.EndsWhen)
			if err != nil {
				return nil, err
			}
			out = append(out, game.Step{Word: game.StepTurns, Moves: slices.Clone(s.Turns.Moves), Done: done, Until: until})
		case s.Round != nil:
			out = append(out, game.Step{Word: game.StepRound, Moves: slices.Clone(s.Round.Moves)})
		case s.Repeat != nil:
			until, err := testsOf(s.Repeat.Until)
			if err != nil {
				return nil, err
			}
			inner, err := stepsOf(s.Repeat.Steps)
			if err != nil {
				return nil, err
			}
			step := game.Step{Word: game.StepRepeat, Until: until, Steps: inner}
			for _, name := range sortedNames(s.Repeat.Raise) {
				step.Raise = append(step.Raise, game.Raise{Score: name, Amount: s.Repeat.Raise[name]})
			}
			out = append(out, step)
		case s.Settle != nil:
			out = append(out, game.Step{Word: game.StepSettle, From: s.Settle.From})
		case s.Group != nil:
			out = append(out, game.Step{Word: game.StepGroup, Of: s.Group.Of, Method: game.GroupMethod(s.Group.Method), Beats: s.Group.Beats, Into: s.Group.Into})
		default:
			return nil, fmt.Errorf("step %d is written in no word", i)
		}
	}

	return out, nil
}

// rules is the game as handplay rules, with no table scores added.
func (b *builder) rules() (handplay.Rules, error) {
	steps, err := stepsOf(b.w.Steps)
	if err != nil {
		return handplay.Rules{}, err
	}
	def := game.Definition{Steps: steps, Tie: game.TieRule(b.w.Tie)}
	if wn := b.w.Winner; wn != nil {
		def.Winner = game.WinHighest
		if wn.Lowest != "" {
			def.Winner = game.WinLowest
		}
	}
	for _, name := range b.scoreOrder() {
		s, ok := b.w.Scores[name]
		if !ok {
			continue
		}
		def.Scores = append(def.Scores, game.Score{Name: name, PerPlayer: s.PerPlayer, PerHand: s.PerHand, Start: s.Start})
	}
	rules := handplay.Rules{}
	for _, name := range b.moveOrder() {
		m := b.w.Moves[name]
		tests, err := testsOf(m.When)
		if err != nil {
			return handplay.Rules{}, err
		}
		move := game.Move{Name: name, OnTurn: m.OnYourTurn, OncePerHand: m.OncePerHand, When: tests, Sets: m.Sets, OutBelow: m.OutBelow}
		switch a := m.Asks; {
		case a != nil && a.Skill != "":
			move.Ask = skillAsk(a.Skill)
		case a != nil:
			body, _ := json.Marshal(savingThrowBody{Ability: a.Save})
			move.Ask = &game.Request{Kind: KindSavingThrow, Body: body}
		}
		def.Moves = append(def.Moves, move)
		if d := m.Does; d != nil {
			verb := handplay.MoveVerbs{Move: name, To: d.Into, Rest: d.Rest, Pick: d.Pick, Faces: slices.Clone(d.To)}
			switch {
			case d.Roll != "":
				verb.Verb, verb.From = handplay.VerbRoll, []string{d.Roll}
			case d.Reveal != "":
				verb.Verb, verb.From = handplay.VerbReveal, []string{d.Reveal}
			case d.Move != "":
				verb.Verb, verb.From = handplay.VerbMove, []string{d.Move}
				if d.AtLeast != nil {
					verb.AtLeast = *d.AtLeast
				}
			default:
				verb.Verb, verb.From = handplay.VerbTurn, []string{d.Turn}
			}
			rules.Verbs = append(rules.Verbs, verb)
		}
	}
	for i, e := range b.w.On {
		when, err := testsOf(e.When)
		if err != nil {
			return handplay.Rules{}, fmt.Errorf("on[%d] (moment %q) writes a `when` the table cannot read: %w", i, e.Moment, err)
		}
		if e.Give == nil {
			return handplay.Rules{}, fmt.Errorf("an effect on %q gives nothing the table can hand out", e.Moment)
		}
		body, err := json.Marshal(struct {
			ID string `json:"id"`
		}{ID: e.Give.Status})
		if err != nil {
			return handplay.Rules{}, err
		}
		def.On = append(def.On, game.Effect{
			Moment: game.MilestoneKind(e.Moment), Move: e.Move, To: game.Receiver(e.To), When: when,
			Request: game.Request{Kind: KindGiveStatus, Body: body},
		})
	}
	rules.Play = def
	// the one check every door runs of a game's effects (the table carries out one shape)
	if err := checkEffects(rules, b.id); err != nil {
		return handplay.Rules{}, err
	}
	if len(b.w.Pieces) == 0 {
		return rules, b.pielessWordsRead()
	}
	for _, id := range sortedNames(b.w.Pieces) {
		p := b.w.Pieces[id]
		src := pieces.Source{ID: id, Kind: pieces.KindDie}
		for i, f := range p.Faces {
			if f.Face != i+1 {
				return handplay.Rules{}, fmt.Errorf("piece %q: the table counts faces from 1 in the order written, and face %d stands at place %d", id, f.Face, i+1)
			}
			src.Faces = append(src.Faces, pieces.Face{Name: strconv.Itoa(f.Face), Value: f.Value})
		}
		rules.Pieces.Sources = append(rules.Pieces.Sources, src)
	}
	for _, id := range b.placeOrder() {
		p, ok := b.w.Places[id]
		if !ok {
			continue
		}
		seen := pieces.Seen(p.SeenBy)
		rules.Pieces.Places = append(rules.Pieces.Places, pieces.Place{ID: id, Seen: seen, CountOnly: p.Show == "count"})
	}
	for _, s := range b.w.EachPlayerStarts {
		rules.Pieces.Start = append(rules.Pieces.Start, pieces.Holding{Source: s.Of, Count: s.Pieces, Place: s.In})
	}
	if b.w.Winner != nil {
		rules.Kept = b.w.Winner.Of
	}

	return rules, nil
}

// pielessWordsRead refuses, by the move, a word the table reads only in a game of
// pieces: `pays` (the table charges a face-turning move's uses) and `showBeatSeconds`
// (the beat before a show) mean nothing in a game with no pieces.
func (b *builder) pielessWordsRead() error {
	for _, name := range b.moveOrder() {
		if len(b.w.Moves[name].Pays) > 0 {
			return fmt.Errorf("the move %q writes pays, and the table charges pays on a face-turning move only, which a game with no pieces has none of: remove it", name)
		}
	}
	if b.w.ShowBeatSeconds != 0 {
		return fmt.Errorf("the game writes showBeatSeconds, the beat before a show, and a game with no pieces has no show: remove it")
	}

	return nil
}

type cupRead struct {
	slots []string
}

// cup is what the table's cup rules read off a game of pieces, and the table's
// own scores added to its rules.
func (b *builder) cup(rules *handplay.Rules) (cupRead, error) {
	// a step may list a move the game never wrote: only the written form says so
	for _, m := range cupMoves {
		if _, ok := b.w.Moves[m]; !ok {
			return cupRead{}, fmt.Errorf("the table plays a game of pieces by its cup rules, which read the move %q, and this game writes none", m)
		}
	}
	if err := cupShape(rules); err != nil {
		return cupRead{}, err
	}
	read := cupRead{slots: slices.Clone(b.w.Places[placeKept].Slots)}
	if dealt := rules.Pieces.Start[0].Count; len(read.slots) > 0 && len(read.slots) != dealt {
		return cupRead{}, fmt.Errorf("the place %q names %d slots and the game deals %d pieces: name one slot for each piece", placeKept, len(read.slots), dealt)
	}
	if err := b.cupMovesAsPlayed(); err != nil {
		return cupRead{}, err
	}
	var own []game.Score
	for _, name := range []string{scoreRolls, scoreWatchNext, scoreWatchMarked} {
		if _, taken := b.w.Scores[name]; taken {
			return cupRead{}, fmt.Errorf("the score %q is the table's own: name this game's score something else", name)
		}
	}
	own = []game.Score{
		{Name: scoreRolls, PerPlayer: true, PerHand: true},
		{Name: scoreWatchNext, PerPlayer: true},
		{Name: scoreWatchMarked, PerPlayer: true, PerHand: true},
	}
	var made []game.Score
	for _, v := range rules.Verbs {
		if v.Verb != handplay.VerbTurn {
			continue
		}
		if _, taken := b.w.Scores[madeScore(v.Move)]; taken {
			return cupRead{}, fmt.Errorf("the score %q is the table's own count of the face-turning move %q: name this game's score something else", madeScore(v.Move), v.Move)
		}
		made = append(made, game.Score{Name: madeScore(v.Move), PerPlayer: true, PerHand: true})
	}
	// The table's own scores sit beside the watch, the made-counts at the end.
	at := slices.IndexFunc(rules.Play.Scores, func(s game.Score) bool { return s.Name == scoreWatch })
	scores := slices.Clone(rules.Play.Scores[:at+1])
	scores = append(scores, own...)
	scores = append(scores, rules.Play.Scores[at+1:]...)
	rules.Play.Scores = append(scores, made...)

	return read, nil
}

// cupMovesAsPlayed refuses what only the written form can still say: the slots of a
// place the table does not read them from, and a face-turning move's `pays`. The rest
// of the cup's shape is [cupShape], which reads the compiled game and is the one check
// every door runs.
func (b *builder) cupMovesAsPlayed() error {
	for id, p := range b.w.Places {
		if id != placeKept && len(p.Slots) > 0 {
			return fmt.Errorf("the game names slots on the place %q, and the table names slots on %q only: move them there", id, placeKept)
		}
	}
	for _, name := range b.moveOrder() {
		m := b.w.Moves[name]
		if (m.Does == nil || m.Does.Turn == "") && len(m.Pays) > 0 {
			return fmt.Errorf("the move %q writes pays, and the table charges pays on a face-turning move only: remove it", name)
		}
		if m.Does == nil || m.Does.Turn == "" {
			continue
		}
		uses := usesScore(name)
		_, counted := b.w.Scores[uses]
		switch {
		case len(m.Pays) == 0 && counted:
			return fmt.Errorf("the score %q counts the uses of %q, and the move pays none of them: write `pays: { %s: 1 }`", uses, name, uses)
		case len(m.Pays) > 0 && (len(m.Pays) != 1 || m.Pays[uses] != 1):
			return fmt.Errorf("the face-turning move %q pays one use: write `pays: { %s: 1 }` (the table cannot yet charge another amount or score)", name, uses)
		case len(m.Pays) > 0 && !counted:
			return fmt.Errorf("the face-turning move %q pays %q, and the game writes no such score", name, uses)
		}
	}

	return nil
}

// cupShape is the one check of a game of pieces against the table's cup code, run at
// every door a game comes in by: WrittenGame, NewSitting and a load (all by
// [cupRules]). It reads the compiled game, so a game handed straight to a table, or
// found in a save, is judged as the page's own is. It refuses, by the move and with what
// to write, every cup move the table would play otherwise than it is written. NOTHING AN
// AUTHOR WRITES IS SILENTLY IGNORED: where the table reads a word from the game it reads
// it, and where it still plays a fixed one the game must write that one (what a piece
// game's author cannot yet vary is listed on rpg-toolkit#2947).
func cupShape(rules *handplay.Rules) error {
	for _, p := range cupPlaces {
		if !slices.ContainsFunc(rules.Pieces.Places, func(x pieces.Place) bool { return x.ID == p }) {
			return fmt.Errorf("the table plays a game of pieces by its cup rules, which read the place %q, and this game writes none", p)
		}
	}
	moves := map[string]game.Move{}
	for _, m := range rules.Play.Moves {
		moves[m.Name] = m
	}
	for _, m := range cupMoves {
		if _, ok := moves[m]; !ok {
			return fmt.Errorf("the table plays a game of pieces by its cup rules, which read the move %q, and this game writes none", m)
		}
	}
	if !slices.ContainsFunc(rules.Play.Scores, func(x game.Score) bool { return x.Name == scoreWatch }) {
		return fmt.Errorf("the table plays a game of pieces by its cup rules, which read the score %q, and this game writes none", scoreWatch)
	}
	if len(rules.Pieces.Start) != 1 || len(rules.Pieces.Sources) != 1 {
		return fmt.Errorf("the table's cup rules play one kind of piece, dealt once to each player")
	}
	verbs := map[string]handplay.MoveVerbs{}
	for _, v := range rules.Verbs {
		verbs[v.Move] = v
	}
	played := func(move, what string, ok bool) error {
		if !ok {
			return fmt.Errorf("the move %q is played as %s: write that", move, what)
		}
		return nil
	}
	roll, show, keep := verbs[moveRoll], verbs[moveShow], verbs[moveKeep]
	one := func(v handplay.MoveVerbs, verb handplay.Verb, from string) bool {
		return v.Verb == verb && len(v.From) == 1 && v.From[0] == from
	}
	if err := played(moveRoll, "`does: { roll: unrolled, into: cup }`", one(roll, handplay.VerbRoll, placeCold) && roll.To == placeCup); err != nil {
		return err
	}
	if err := played(moveShow, "`does: { reveal: cup, into: showing }`", one(show, handplay.VerbReveal, placeCup) && show.To == placeShown); err != nil {
		return err
	}
	if err := played(moveKeep, "`does: { move: showing, into: kept, rest: unrolled }`", one(keep, handplay.VerbMove, placeShown) && keep.To == placeKept && keep.Rest == placeCold); err != nil {
		return err
	}
	not := func(empty bool, place string) game.Test {
		if empty {
			return game.Test{Kind: game.TestEmpty, Count: place}
		}
		return game.Test{Kind: game.TestNotEmpty, Count: place}
	}
	for _, w := range []struct {
		move string
		want []game.Test
		text string
	}{
		{moveRoll, []game.Test{not(true, placeCup), not(true, placeShown), not(false, placeCold)}, "`when: [cup empty, showing empty, unrolled not empty]`"},
		{moveShow, []game.Test{not(false, placeCup)}, "`when: [cup not empty]`"},
		{moveKeep, []game.Test{not(false, placeShown)}, "`when: [showing not empty]`"},
	} {
		if !slices.Equal(moves[w.move].When, w.want) {
			return fmt.Errorf("the move %q is offered when %s: write that", w.move, w.text)
		}
	}
	for _, name := range []string{moveRoll, moveShow, moveKeep} {
		if !moves[name].OnTurn {
			return fmt.Errorf("the move %q is made on the seat's own go: write `onYourTurn: true`", name)
		}
	}
	watch := moves[moveWatch]
	if !watch.OncePerHand {
		return fmt.Errorf("the move %q is made once a hand: write `oncePerHand: true`", moveWatch)
	}
	if skill, ok := skillOf(watch); !ok || skill != askWatch {
		return fmt.Errorf("the move %q rolls perception: write `asks: { skill: %s }` (the table cannot yet roll another)", moveWatch, askWatch)
	}
	if watch.Sets != scoreWatch {
		return fmt.Errorf("the move %q keeps its roll in the score %q: write `sets: %s` (the table cannot yet keep it elsewhere)", moveWatch, scoreWatch, scoreWatch)
	}
	for _, v := range rules.Verbs {
		if v.Verb != handplay.VerbTurn {
			continue
		}
		if skill, ok := skillOf(moves[v.Move]); !ok || skill == "" {
			return fmt.Errorf("the face-turning move %q rolls a skill: write `asks: { skill: sleight-of-hand }` (the table makes every turn as a skill roll)", v.Move)
		}
	}
	if err := cupWordsRead(rules, moves, verbs); err != nil {
		return err
	}
	held := -1
	var walk func(steps []game.Step)
	walk = func(steps []game.Step) {
		for _, s := range steps {
			if s.Word == game.StepTurns {
				for _, t := range s.Done {
					if t.Kind == game.TestHolds && t.Count == placeKept {
						held = t.N
					}
				}
			}
			walk(s.Steps)
		}
	}
	walk(rules.Play.Steps)
	if dealt := rules.Pieces.Start[0].Count; held != dealt {
		return fmt.Errorf("the game deals %d pieces and a go is done when kept holds %d: the table's cup rules need the two equal", dealt, held)
	}

	return nil
}

// cupWordsRead refuses, by the move and with what to remove, a word a game of pieces
// writes on a move that the table's cup rules never read: a move that is no cup
// move and no face-turning move, and a word on a cup or face-turning move that the
// table plays no differently for. NOTHING AN AUTHOR WRITES IS SILENTLY IGNORED
// (rpg-project#1705): reading any of these is a later choice, and a refusal says
// what the table plays today.
func cupWordsRead(rules *handplay.Rules, moves map[string]game.Move, verbs map[string]handplay.MoveVerbs) error {
	for _, m := range rules.Play.Moves {
		v, moves := verbs[m.Name]
		switch {
		case m.Name == moveWatch:
			// the watch is the one roll that moves no piece, pressed on any go, any time
			switch {
			case moves:
				return fmt.Errorf("the move %q writes does, and the watch moves no piece: remove it", m.Name)
			case m.OnTurn:
				return fmt.Errorf("the move %q writes onYourTurn, and the table makes the watch on any go: remove it", m.Name)
			case len(m.When) > 0:
				return fmt.Errorf("the move %q writes when, and the table offers the watch whenever the seat may press it: remove it", m.Name)
			case m.OutBelow != "":
				return fmt.Errorf("the move %q writes outBelow, and the table puts no seat out by the watch: remove it", m.Name)
			}
		case !moves:
			if m.Ask != nil {
				return fmt.Errorf("the move %q asks a roll and moves no piece, and the table plays no such move in a game of pieces (the watch is the one roll that moves none): remove it", m.Name)
			}
		case v.Verb == handplay.VerbTurn:
			switch {
			case m.OncePerHand:
				return fmt.Errorf("the face-turning move %q writes oncePerHand, and its uses (`pays`) are its only limit: remove it", m.Name)
			case m.OutBelow != "":
				return fmt.Errorf("the face-turning move %q writes outBelow, and the table puts no seat out by a turn: remove it", m.Name)
			case m.Sets != "":
				return fmt.Errorf("the face-turning move %q writes sets, and the table keeps no turn's roll in a score: remove it", m.Name)
			case m.OnTurn:
				return fmt.Errorf("the face-turning move %q writes onYourTurn, and the table offers a turn on no go in particular: remove it", m.Name)
			}
		default: // roll, show, keep
			switch {
			case m.Ask != nil:
				return fmt.Errorf("the move %q writes asks, and the table's %s asks nothing: remove it", m.Name, m.Name)
			case m.OncePerHand:
				return fmt.Errorf("the move %q writes oncePerHand, and the table makes it as often as it is offered: remove it", m.Name)
			case m.Sets != "":
				return fmt.Errorf("the move %q writes sets, and the table's %s keeps no roll in a score: remove it", m.Name, m.Name)
			}
		}
	}
	switch rules.Kept {
	case placeKept:
	case "":
		return fmt.Errorf("the game writes no `of` on its winner, and the table sums the place %q for each total: write `winner: { ..., of: %s }`", placeKept, placeKept)
	default:
		return fmt.Errorf("the game sums the place %q for each total, and the table sums the place %q only: write `winner: { ..., of: %s }`", rules.Kept, placeKept, placeKept)
	}

	return nil
}

// skillOf is the skill a move's ask rolls, and whether the ask is a skill roll.
func skillOf(m game.Move) (string, bool) {
	if m.Ask == nil || m.Ask.Kind != KindSkillCheck {
		return "", false
	}
	var body skillBody
	if err := json.Unmarshal(m.Ask.Body, &body); err != nil {
		return "", false
	}

	return body.Skill, true
}
