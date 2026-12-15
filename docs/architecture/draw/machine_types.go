package main

import "fmt"

const machineTypesClaim = "The base machine Recipe drawn as boxes of real fields and types, " +
	"with lines to the shapes it is assembled of, the Output stored inside a State, and the rulebook piece built on the Output."

func machineTypes() figure {
	const (
		machine    = "mechanics/effects/machine"
		effects    = "mechanics/effects"
		rulebook   = "rulebooks/dnd5e/effects"
		teal       = "t1"
		gold       = "t2"
		violet     = "t3"
		whenField  = "When"
		amountName = "Amount"
	)
	f := figure{
		name: "machine-types", file: "docs/architecture/draw/machine_types.go",
		claim: machineTypesClaim, width: 1260, height: 1040,
	}
	f.band(1, 10, 20, 1240, 480, "1", "THE MACHINE", machine)
	f.band(2, 10, 520, 1240, 220, "2", "THE OUTPUT", effects)
	f.band(3, 10, 760, 1240, 260, "3", "THE PIECE", rulebook)

	recipe := box{ref: typeRef{machine, "Recipe"}, layer: 1, x: 30, y: 70, w: 260, nameWidth: 84, rows: []row{
		{name: "Ref"}, {name: "Stacks"}, {name: "Initial"}, {name: "Bag"}, {name: "Trackers", tone: teal}, {name: "States", tone: teal},
	}}
	vocabulary := box{ref: typeRef{machine, "Vocabulary"}, layer: 1, x: 30, y: 300, w: 260, nameWidth: 60, rows: []row{
		{name: "Facts", tone: violet}, {name: "Beats", tone: violet},
	}}
	state := box{ref: typeRef{machine, "State"}, layer: 1, x: 350, y: 70, w: 270, nameWidth: 100, rows: []row{
		{name: "Outputs", tone: gold}, {name: "Transitions", tone: teal}, {name: "Terminal"},
	}}
	tracker := box{ref: typeRef{machine, "Tracker"}, layer: 1, x: 350, y: 230, w: 270, nameWidth: 60, rows: []row{
		{name: "On", tone: violet}, {name: "About", tone: violet}, {name: "Set"},
	}}
	transition := box{ref: typeRef{machine, "Transition"}, layer: 1, x: 680, y: 70, w: 240, nameWidth: 70, rows: []row{
		{name: "On", tone: violet}, {name: "About", tone: violet}, {name: whenField, tone: teal},
		{name: "To", tone: "tn"}, {name: "Do", tone: teal}, {name: "Reason"},
	}}
	act := box{ref: typeRef{machine, "Act"}, layer: 1, x: 680, y: 290, w: 250, nameWidth: 142, rows: []row{
		{name: "AnchorRound", flag: 2}, {name: "DeriveTurnsActive", flag: 2}, {name: "ClearFlags"}, {name: "Set"}, {name: "Add"}, {name: "Scale"},
	}}
	guard := box{ref: typeRef{machine, "Guard"}, layer: 1, x: 990, y: 70, w: 240, nameWidth: 92, rows: []row{
		{name: "All", tone: teal}, {name: "Any", tone: teal}, {name: "Not", tone: teal}, {name: "Fact", tone: violet},
		{name: "Bag"}, {name: "Flag"}, {name: "Rounds", flag: 2}, {name: "ClassLevel", flag: 1},
	}}
	output := box{ref: typeRef{effects, "Output"}, layer: 2, x: 680, y: 570, w: 240, nameWidth: 64, rows: []row{
		{name: whenField, tone: teal}, {name: amountName, tone: gold}, {name: "Kind"}, {name: "Params"},
	}}
	amount := box{ref: typeRef{effects, amountName}, layer: 2, x: 990, y: 570, w: 240, nameWidth: 122, rows: []row{
		{name: "Fixed"}, {name: "Dice"}, {name: "ByClassLevel"}, {name: "AbilityModifier"},
	}}
	part := box{ref: typeRef{rulebook, "PartDeclaration"}, layer: 3, x: 680, y: 810, w: 240, nameWidth: 86, rows: []row{
		{name: "Key"}, {name: "Kind"}, {name: "Params"}, {name: whenField, tone: teal},
		{name: amountName, tone: gold}, {name: "OnTerminal", tone: gold},
	}}
	// Count the entries in the rulebook effects vocabulary, not the encounter vocabulary.
	rulebookVocabulary := box{kind: noteBox, title: "machineVocabulary", layer: 3, x: 30, y: 810, w: 260, nameWidth: 70, rows: []row{
		{name: "Beats", value: "14: turn_end, rest, ..."}, {name: "Facts", value: "14: action.melee, ..."}, {name: "Selector", value: "holder"},
	}}
	f.boxes = []box{recipe, vocabulary, state, tracker, transition, act, guard, output, amount, part, rulebookVocabulary}

	f.curve(recipe.right(5), state.titleLeft(), "1")
	f.curve(recipe.right(4), tracker.titleLeft(), "1")
	f.curve(state.right(1), transition.titleLeft(), "1")
	f.curve(transition.right(2), guard.titleLeft(), "1")
	f.hook(transition.right(4), act.titleRight(), "1", 42)

	p, q := state.right(0), output.top(120)
	f.path(fmt.Sprintf("M%d %d H650 V548 H%d V%d", p.x, p.y, q.x, q.y-arrowSize), "2", p, q, down, "dash")
	f.label(662, 541, "carried as bytes the machine never reads", "2")

	p, q = output.right(0), guard.bottom(120)
	f.path(fmt.Sprintf("M%d %d H962 V310 H%d V%d", p.x, p.y, q.x, q.y+arrowSize), "1", p, q, up, "")
	f.label(1000, 334, "an output's When is\nthe machine's own Guard", "1")
	f.curve(output.right(1), amount.titleLeft(), "2")

	p, q = part.top(120), output.bottom(120)
	f.path(fmt.Sprintf("M%d %d V%d", p.x, p.y, q.y+arrowSize), "3", p, q, up, "dash")
	f.label(812, 752, "an Output's four fields, plus Key and OnTerminal", "3")

	p, q = rulebookVocabulary.top(130), vocabulary.bottom(130)
	f.path(fmt.Sprintf("M%d %d V%d", p.x, p.y, q.y+arrowSize), "3", p, q, up, "dash")
	f.label(172, 600, "the rulebook plugs in\nits beats and facts", "3")
	f.flag(172, 640, 3)

	p, q = transition.left(3), state.top(230)
	f.path(fmt.Sprintf("M%d %d H664 V50 H%d V%d", p.x, p.y, q.x, q.y-arrowSize), "n", p, q, down, "name")
	f.label(474, 45, "To is the name of a State in the same Recipe", "n")
	return f
}
