package main

import "fmt"

const givingClaim = "One giving links its keeper's record to receiver records, and a giver-kept status has one resolution request with an answer for each receiver."

const (
	applicationField = "Application"
	roundsField      = "Rounds"
	statusField      = "Status"
	countField       = "Count"
	statusPackage    = "rulebooks/dnd5e/status"
	againName        = "Again"
)

func aGiving() figure {
	const conditions = "rulebooks/dnd5e/conditions"
	const resolution = "rulebooks/dnd5e/resolution"
	const encounter = "rulebooks/dnd5e/encounter"
	f := figure{name: "a-giving", file: "docs/architecture/draw/a_giving.go", claim: givingClaim, width: 1260, height: 1070}
	f.band(1, 10, 20, 1240, 195, "", "ONE GIVING, TWO KINDS OF RECORD", "")
	f.band(3, 10, 230, 1240, 230, "", "THE AUTHOR'S STATUS, THE SESSION'S ASK AND THE HOLDING ANSWER", "")
	f.band(5, 10, 475, 1240, 212, "", "ONE RESOLUTION REQUEST, ONE ANSWER FOR EACH RECEIVER", "")
	f.band(2, 14, 702, 1232, 350, "", "WHEN THE SAME GIVING IS ASKED FOR AGAIN", "")
	link := box{ref: typeRef{conditions, "LinkedCondition"}, layer: 1, x: 30, y: 70, w: 300, nameWidth: 100, rows: []row{
		{name: "member"}, {name: "application"}, {name: "role"}, {name: "bindings"},
	}}
	role := box{kind: constantsBox, ref: typeRef{conditions, "LinkedRole"}, layer: 1, x: 390, y: 70, w: 320, nameWidth: 142, rows: []row{
		{name: "LinkedCoordinator"}, {name: "LinkedRecipient"},
	}}
	placement := box{kind: noteBox, title: "Where the records sit", layer: 1, x: 770, y: 70, w: 460, nameWidth: 120, rows: []row{
		{name: "Coordinator", value: "one record; owns the shared lifetime"},
		{name: "Recipient", value: "one record per receiver; local parts"},
		{name: "Ordinary", value: "both on the receiver"},
		{name: "Kept by giver", value: "coordinator on giver, benefits on receivers"},
	}}
	compiled := box{ref: typeRef{statusPackage, "CompileOutput"}, layer: 3, x: 30, y: 280, w: 325, nameWidth: 108, rows: []row{
		{name: "KeptByGiver"}, {name: againName}, {name: "WhenGiven"}, {name: "Library"},
	}}
	ask := box{kind: noteBox, title: "giveStatusGroup / keptStatusApplicationID", layer: 3, x: 400, y: 280, w: 389, nameWidth: 100, rows: []row{
		{name: "Kept status", value: "ask once, even for one receiver"},
		{name: "ID includes", value: "session, status ID, giver"},
		{name: "Save", value: "land it before the next ask"},
	}}
	holding := box{ref: typeRef{"rulebooks/dnd5e/events", "ConditionHoldingProvider"}, layer: 3, x: 829, y: 280, w: 401, nameWidth: 155, rows: []row{
		{name: "IsHeldByHolder"},
	}}
	held := box{kind: noteBox, title: "heldStatusIDs / heldFacts", layer: 3, x: 829, y: 353, w: 401, nameWidth: 105, rows: []row{
		{name: "Recipient", value: "counts as holding"}, {name: "Coordinator", value: "keeps; does not count as holding"},
	}}
	input := box{ref: typeRef{resolution, "GiveStatusInput"}, layer: 5, x: 30, y: 525, w: 303, nameWidth: 112, rows: []row{
		{name: memberField}, {name: "Members"}, {name: "SourceID"}, {name: "ApplicationID"}, {name: againName},
	}}
	output := box{ref: typeRef{resolution, "GiveStatusOutput"}, layer: 5, x: 375, y: 525, w: 385, nameWidth: 103, rows: []row{
		{name: "Receivers"}, {name: "Effects"}, {name: "Resolved"},
	}}
	receiver := box{ref: typeRef{resolution, "GiveStatusReceiverOutcome"}, layer: 5, x: 804, y: 525, w: 426, nameWidth: 159, rows: []row{
		{name: memberField}, {name: "Address"}, {name: "AlreadyHeld"}, {name: "StartedOver"}, {name: "NotGivenGivingStands"},
	}}
	again := box{kind: constantsBox, ref: typeRef{statusPackage, againName}, layer: 2, x: 30, y: 752, w: 262, nameWidth: 124, rows: []row{
		{name: "AgainIgnored"}, {name: "AgainStartsOver"},
	}}
	ignored := box{kind: noteBox, title: "Leave the giving alone", layer: 2, x: 313, y: 752, w: 273, nameWidth: 89, rows: []row{
		{name: "Holders", value: "keep the giving"}, {name: "Newcomer", value: "gets nothing"}, {name: "Timer", value: "not reset"},
	}}
	starts := box{kind: noteBox, title: "Give it again", layer: 2, x: 606, y: 752, w: 315, nameWidth: 95, rows: []row{
		{name: "Same set", value: "keeps records; gives again"}, {name: "Changed set", value: "remakes for requested set"},
		{name: "Left out", value: "their record ends"}, {name: "Timer", value: "arms again if specified"},
	}}
	arm := box{ref: typeRef{encounter, "ArmStatusLapseInput"}, layer: 2, x: 955, y: 752, w: 275, nameWidth: 106, rows: []row{
		{name: memberField}, {name: statusField}, {name: applicationField}, {name: roundsField},
	}}
	caveats := box{kind: noteBox, title: "Recorded behavior, not chosen rules", layer: 2, x: 30, y: 900, w: 1200, nameWidth: 142, rows: []row{
		{name: "Two givers", value: "two givings; max-hit-point bonuses add", flag: 1},
		{name: "Changed set", value: "the old record ends; hit points can drop to the unraised maximum", flag: 2},
		{name: "State re-entry", value: "adjacent due grants may group across entries when receivers do not overlap", flag: 3},
		{name: "Top-level words", value: "the loader has a list separate from the rules compiler", flag: 4},
	}}
	f.boxes = []box{link, role, placement, compiled, ask, holding, held, input, output, receiver, again, ignored, starts, arm, caveats}
	f.curve(link.right(2), role.titleLeft(), "1")
	f.curve(compiled.titleRight(), ask.titleLeft(), "4")
	p, q := held.top(190), holding.bottom(190)
	f.path(fmt.Sprintf("M%d %d V%d", p.x, p.y, q.y+arrowSize), "3", p, q, up, "dash")
	f.label(p.x+12, 348, "asks whether held", "3")
	f.curve(input.titleRight(), output.titleLeft(), "4")
	f.curve(output.right(0), receiver.titleLeft(), "3")
	f.curve(starts.titleRight(), arm.titleLeft(), "4")
	return f
}
