package main

import "fmt"

const saveAskedClaim = "Parts ask and resolution rolls; a hit-based status asks only on positive damage that does not drop its holder to zero."

func aSaveAskedByAStatus() figure {
	const rs = dnd5ePath + "resolution"
	const ev = dnd5ePath + "events"
	const en = dnd5ePath + "encounter"
	const ss = dnd5ePath + "session"
	const fx = dnd5ePath + "effects"
	f := figure{name: "a-save-asked-by-a-status", file: "docs/architecture/draw/a_save_asked_by_a_status.go", claim: saveAskedClaim, width: 1260, height: 1030}
	f.band(4, 10, 20, 1240, 614, "", "THE PART ASKS; RESOLUTION ROLLS", "")
	f.band(5, 10, 650, 1240, 360, "", "RECORD THE ROLL, THEN READ THE STORY", "")
	strike := box{ref: typeRef{rs, "StrikeInput"}, layer: 4, x: 30, y: 67, w: 215, nameWidth: 77, rows: []row{{name: rollerField}}}
	boundary := box{ref: typeRef{rs, "BoundaryInput"}, layer: 4, x: 30, y: 163, w: 215, nameWidth: 77, rows: []row{{name: rollerField}}}
	damage := box{ref: typeRef{ev, "DamageTakenEvent"}, layer: 4, x: 280, y: 67, w: 224, nameWidth: 101, rows: []row{{name: followUpsField}}}
	turn := box{ref: typeRef{ev, "TurnEndChecksEvent"}, layer: 4, x: 280, y: 163, w: 224, nameWidth: 101, rows: []row{{name: followUpsField}}}
	part := box{ref: typeRef{fx, "endOnSaveParams"}, layer: 2, x: 30, y: 276, w: 400, nameWidth: 110, rows: []row{
		{name: abilityField}, {name: "DC"}, {name: "On"}, {name: "DCFrom"}, {name: "EndsOn"},
	}}
	conc := box{ref: typeRef{fx, "concentrationParams"}, layer: 2, x: 30, y: 433, w: 400, nameWidth: 110, rows: []row{{name: abilityField}}}
	follow := box{ref: typeRef{ev, "FollowUp"}, layer: 4, x: 662, y: 210, w: 286, nameWidth: 105, rows: []row{
		{name: saverIDField}, {name: abilityField}, {name: "DC"}, {name: causeField}, {name: "OnSuccess"}, {name: "OnFailure"},
	}}
	roll := box{ref: typeRef{rs, "SaveInput"}, layer: 4, x: 990, y: 210, w: 228, nameWidth: 75, rows: []row{
		{name: saverIDField}, {name: abilityField}, {name: "DC"}, {name: rollerField},
	}}
	contest := box{ref: typeRef{rs, "ContestInput"}, layer: 4, x: 990, y: 340, w: 228, nameWidth: 75, rows: []row{
		{name: "Gate"}, {name: rollerField},
	}}
	outcome := box{ref: typeRef{rs, "SaveOutcome"}, layer: 4, x: 490, y: 462, w: 310, nameWidth: 84, rows: []row{{name: "Result"}}}
	removal := box{ref: typeRef{rs, "ConditionRemoval"}, layer: 4, x: 884, y: 462, w: 334, nameWidth: 84, rows: []row{{name: "Owner"}, {name: reasonField}}}
	limit := box{kind: noteBox, title: "On damage", layer: 4, x: 30, y: 538, w: 780, nameWidth: 128, rows: []row{
		{name: "Ask only if", value: "positive damage to the holder, without a drop to zero"},
		{name: "Resolution", value: "these follow-up saves do not pause for reactions", flag: 1},
	}}
	output := box{ref: typeRef{rs, "SaveToTell"}, layer: 5, x: 30, y: 700, w: 335, nameWidth: 99, rows: []row{{name: "Source"}, {name: saveField}}}
	tell := box{ref: typeRef{en, "TellSavedInput"}, layer: 5, x: 446, y: 700, w: 354, nameWidth: 86, rows: []row{{name: "Saved"}}}
	read := box{ref: typeRef{ss, "SaveResult"}, layer: 5, x: 884, y: 700, w: 334, nameWidth: 95, rows: []row{
		{name: "Saver"}, {name: abilityField}, {name: "Source"}, {name: "Roll"},
	}}
	ordinary := box{kind: noteBox, title: "Ordinary save", layer: 5, x: 30, y: 850, w: 575, nameWidth: 101, rows: []row{
		{name: "Recorded", value: "for the saver and those who see them"},
		{name: "Shared view", value: "also read through party friends' stories"},
	}}
	concentrate := box{kind: noteBox, title: "Concentration", layer: 5, x: 640, y: 850, w: 578, nameWidth: 93, rows: []row{
		{name: "Roll", value: "in a check or a break, not Saved"}, {name: "Recorded", value: "for the whole encounter"},
	}}
	f.boxes = []box{strike, boundary, damage, turn, part, conc, follow, roll, contest, outcome, removal, limit, output, tell, read, ordinary, concentrate}
	f.curve(strike.titleRight(), damage.titleLeft(), "4")
	f.curve(boundary.titleRight(), turn.titleLeft(), "4")
	f.curve(damage.right(0), point{follow.x, follow.y + 7}, "4")
	f.curve(turn.right(0), point{follow.x, follow.y + 13}, "4")
	for i, ask := range []struct {
		from  box
		label string
	}{{part, "appends a save question"}, {conc, "appends a contest question"}} {
		p, q := ask.from.titleRight(), point{follow.x, follow.y + 19 + i*6}
		via := 590 + i*20
		f.path(fmt.Sprintf("M%d %d H%d V%d H%d", p.x, p.y, via, q.y, q.x-arrowSize), "4", p, q, right, dashedLine)
		f.label(p.x+8, p.y-8, ask.label, "4")
	}
	f.curve(follow.titleRight(), roll.titleLeft(), "4")
	f.curve(point{follow.x + follow.w, follow.y + 24}, contest.titleLeft(), "4")
	f.curve(outcome.titleRight(), removal.titleLeft(), "4")
	f.curve(output.titleRight(), tell.titleLeft(), "4")
	f.curve(tell.titleRight(), read.titleLeft(), "4")
	return f
}
