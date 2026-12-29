package main

const statusLivesClaim = "A game is the rulebook's statuses, written in Go, and the world's list, written in an author's words; " +
	"a site names a status by id; an entry compiles when first asked for, and a held one that cannot play loads inert by its reason."

const (
	displayNameField = "Name"
	memberField      = "Member"
)

func whereAStatusLives() figure {
	f := figure{name: "where-a-status-lives", file: "docs/architecture/draw/where_a_status_lives.go", claim: statusLivesClaim, width: 1260, height: 627}
	f.band(1, 10, 20, 1240, 193, "", "AN AUTHOR'S WORDS, COMPILED", statusPackage)
	f.band(3, 10, 228, 1240, 180, "", "WHAT A GAME HAS", "status.Game")
	f.band(5, 14, 423, 1232, 184, "", "A HELD STATUS THAT CANNOT PLAY", "")
	in := box{ref: typeRef{statusPackage, "CompileInput"}, layer: 1, x: 30, y: 70, w: 335, nameWidth: 90, rows: []row{
		{name: "ID"}, {name: statusField}, {name: "Until"},
	}}
	out := box{ref: typeRef{statusPackage, "CompileStatusOutput"}, layer: 1, x: 420, y: 70, w: 340, nameWidth: 90, rows: []row{
		{name: displayNameField}, {name: statusField}, {name: "KeeperID"}, {name: "Statuses"},
	}}
	authored := box{ref: typeRef{statusPackage, "Authored"}, layer: 1, x: 832, y: 70, w: 398, nameWidth: 90, rows: []row{
		{name: "ID"}, {name: statusField}, {name: "At"},
	}}
	game := box{kind: noteBox, title: "status.Game", layer: 3, x: 30, y: 278, w: 560, nameWidth: 140, rows: []row{
		{name: "the rulebook", value: "Go values, read once: RulebookGame()"},
		{name: "the world's list", value: "author's words by id: WithWorld(words)"},
		{name: "a site", value: "names a status by id; owns none"},
	}}
	doors := box{kind: noteBox, title: "Asked of a game", layer: 3, x: 640, y: 278, w: 590, nameWidth: 70, rows: []row{
		{name: "Has", value: "the rulebook's or the list's; a broken entry is had"},
		{name: "Give", value: "fills the holes; refuses in words"},
		{name: "Load", value: "gives a saved status again; one that cannot play is inert"},
	}}
	inert := box{kind: constantsBox, ref: typeRef{statusPackage, "InertReason"}, layer: 5, x: 30, y: 473, w: 335, nameWidth: 120, rows: []row{
		{name: "InertGone"}, {name: "InertBroken"}, {name: "InertChanged"}, {name: "InertClash"},
	}}
	meaning := box{kind: noteBox, title: "What each reason means", layer: 5, x: 446, y: 473, w: 784, nameWidth: 95, rows: []row{
		{name: "gone", value: "its id is on neither the rulebook nor the list"},
		{name: "broken", value: "its entry is on the list and does not compile (ErrBroken at a giving)"},
		{name: "changed", value: "it compiles, and no longer fits what was saved"},
		{name: "clash", value: "the rulebook now has its name"},
	}}
	f.boxes = []box{in, out, authored, game, doors, inert, meaning}
	f.curve(in.titleRight(), out.titleLeft(), "1")
	f.curve(game.titleRight(), doors.titleLeft(), "3")
	f.curve(inert.titleRight(), meaning.titleLeft(), "3")
	return f
}
