package main

import "fmt"

const statusLivesClaim = "A part has a key but no display name; the rulebook names Poisoned in code, and the Asleep site fixture supplies its own name."

const (
	displayNameField = "Name"
	memberField      = "Member"
	endScopeField    = "OnTerminal"
)

func whereAStatusLives() figure {
	const effects = "rulebooks/dnd5e/effects"
	const conditions = "rulebooks/dnd5e/conditions"
	f := figure{name: "where-a-status-lives", file: "docs/architecture/draw/where_a_status_lives.go", claim: statusLivesClaim, width: 1260, height: 665}
	f.band(1, 10, 20, 1240, 193, "", "A PART HAS A KEY, NOT A DISPLAY NAME", "")
	f.band(3, 10, 228, 1240, 180, "", "A CONDITION THE RULEBOOK NAMES IN CODE", "")
	f.band(5, 14, 423, 1232, 222, "", "A STATUS A SITE NAMES IN ITS CONTENT", "Asleep test fixture")
	part := box{ref: typeRef{effects, "PartDeclaration"}, layer: 1, x: 30, y: 70, w: 335, nameWidth: 90, rows: []row{
		{name: "Key"}, {name: kindField}, {name: paramsField}, {name: endScopeField},
	}}
	taken := box{kind: constantsBox, ref: typeRef{effects, "Taken"}, layer: 1, x: 446, y: 70, w: 295, nameWidth: 113, rows: []row{
		{name: "TakenAct"}, {name: "TakenMove"}, {name: "TakenSpeak"}, {name: "TakenNotice"},
	}}
	answer := box{ref: typeRef{conditions, "TakenAwayOutput"}, layer: 1, x: 832, y: 70, w: 398, nameWidth: 90, rows: []row{{name: "Taken"}}}
	named := box{kind: exampleBox, ref: typeRef{conditions, "Display"}, title: "Display: Poisoned", layer: 3, x: 30, y: 278, w: 300, nameWidth: 82, rows: []row{
		{name: displayNameField, value: "Poisoned"},
	}}
	poison := box{kind: noteBox, title: "poisonedParts", layer: 3, x: 395, y: 278, w: 373, nameWidth: 96, rows: []row{
		{name: "attacks", value: "holder's attacks: disadvantage"},
		{name: "checks", value: "ability checks: disadvantage"},
		{name: "cure", value: "ends when given antidote"},
	}}
	reserved := box{kind: exampleBox, ref: typeRef{"core", "Ref"}, title: "Ref without a registered condition", layer: 9, x: 840, y: 278, w: 390, nameWidth: 85, rows: []row{
		{name: "ID", value: "incapacitated", flag: 1},
	}}
	site := box{kind: noteBox, title: "asleepStatus: site fixture", layer: 5, x: 30, y: 473, w: 335, nameWidth: 108, rows: []row{
		{name: "name", value: "Asleep"}, {name: "changes", value: "cannot: [act, speak]"},
		{name: "maintenance", value: "ends_on: run"}, {name: "again", value: "ignored"},
	}}
	compiled := box{kind: exampleBox, ref: typeRef{"rulebooks/dnd5e/status", "CompileOutput"}, layer: 5, x: 446, y: 473, w: 295, nameWidth: 95, rows: []row{
		{name: displayNameField, value: "Asleep"},
	}}
	refusal := box{ref: typeRef{"rulebooks/dnd5e/session", "CannotActError"}, layer: 5, x: 832, y: 473, w: 398, nameWidth: 95, rows: []row{
		{name: memberField}, {name: "HeldBy"},
	}}
	f.boxes = []box{part, taken, answer, named, poison, reserved, site, compiled, refusal}
	f.curve(part.right(2), taken.titleLeft(), "1")
	f.curve(answer.left(0), taken.titleRight(), "1")
	p, q := named.titleRight(), poison.titleLeft()
	f.path(fmt.Sprintf("M%d %d H%d", p.x, p.y, q.x-arrowSize), "3", p, q, right, "dash")
	f.label(346, 283, "uses", "3")
	f.curve(site.titleRight(), compiled.titleLeft(), "4")
	f.curve(compiled.titleRight(), refusal.titleLeft(), "4")
	return f
}
