package main

const saveAskedClaim = "The hit and turn boundary supply dice for a status save; the ordinary save is told to the saver and those who can see them."

func aSaveAskedByAStatus() figure {
	const rs = dnd5ePath + "resolution"
	const ev = dnd5ePath + "events"
	const en = dnd5ePath + "encounter"
	const ss = dnd5ePath + "session"
	f := figure{name: "a-save-asked-by-a-status", file: "docs/architecture/draw/a_save_asked_by_a_status.go", claim: saveAskedClaim, width: 1260, height: 923}
	f.band(4, 10, 20, 1240, 514, "", "ASK AND ROLL", "")
	f.band(5, 10, 550, 1240, 355, "", "TELL THE ROLL THAT ALREADY HAPPENED", "")
	strike := box{ref: typeRef{rs, "StrikeInput"}, layer: 4, x: 30, y: 67, w: 215, nameWidth: 77, rows: []row{{name: rollerField}}}
	boundary := box{ref: typeRef{rs, "BoundaryInput"}, layer: 4, x: 30, y: 163, w: 215, nameWidth: 77, rows: []row{{name: rollerField}}}
	follow := box{ref: typeRef{ev, "FollowUp"}, layer: 4, x: 535, y: 67, w: 310, nameWidth: 121, rows: []row{
		{name: saverIDField}, {name: abilityField}, {name: "DC"}, {name: causeField}, {name: "OnSuccess"}, {name: "OnFailure"},
	}}
	roll := box{ref: typeRef{rs, "SaveInput"}, layer: 4, x: 886, y: 67, w: 332, nameWidth: 103, rows: []row{
		{name: saverIDField}, {name: abilityField}, {name: "DC"}, {name: rollerField},
	}}
	damage := box{ref: typeRef{ev, "DamageTakenEvent"}, layer: 4, x: 280, y: 67, w: 224, nameWidth: 101, rows: []row{{name: followUpsField}}}
	turn := box{ref: typeRef{ev, "TurnEndChecksEvent"}, layer: 4, x: 280, y: 163, w: 224, nameWidth: 101, rows: []row{{name: followUpsField}}}
	part := box{ref: typeRef{dnd5ePath + "effects", "endOnSaveParams"}, layer: 4, x: 30, y: 276, w: 410, nameWidth: 110, rows: []row{
		{name: abilityField}, {name: "DC"}, {name: "On"}, {name: "DCFrom"}, {name: "EndsOn"},
	}}
	outcome := box{ref: typeRef{rs, "SaveOutcome"}, layer: 4, x: 535, y: 276, w: 310, nameWidth: 84, rows: []row{{name: "Result"}}}
	removal := box{ref: typeRef{rs, "ConditionRemoval"}, layer: 4, x: 886, y: 276, w: 332, nameWidth: 86, rows: []row{{name: "Owner"}, {name: reasonField}}}
	limit := box{kind: noteBox, title: "No pause on a hit", layer: 4, x: 30, y: 434, w: 1178, nameWidth: 128, rows: []row{
		{name: "Damage path", value: "these follow-up saves do not stop for a reaction", flag: 1},
	}}
	output := box{ref: typeRef{rs, "SaveToTell"}, layer: 5, x: 30, y: 601, w: 335, nameWidth: 99, rows: []row{{name: "Source"}, {name: saveField}}}
	tell := box{ref: typeRef{en, "TellSavedInput"}, layer: 5, x: 446, y: 601, w: 354, nameWidth: 86, rows: []row{{name: "Saved"}}}
	read := box{ref: typeRef{ss, "SaveResult"}, layer: 5, x: 884, y: 601, w: 334, nameWidth: 95, rows: []row{
		{name: "Saver"}, {name: abilityField}, {name: "Source"}, {name: "Roll"},
	}}
	ordinary := box{kind: noteBox, title: "TellSaved", layer: 5, x: 30, y: 757, w: 560, nameWidth: 93, rows: []row{
		{name: "Actor", value: "the saver"}, {name: "Audience", value: "the saver and those who see them"},
	}}
	concentrate := box{kind: noteBox, title: "Concentration", layer: 5, x: 640, y: 757, w: 578, nameWidth: 93, rows: []row{
		{name: "Roll", value: "in a check or a break, not Saved"}, {name: "Audience", value: "the whole encounter"},
	}}
	f.boxes = []box{strike, boundary, damage, turn, follow, roll, part, outcome, removal, limit, output, tell, read, ordinary, concentrate}
	f.curve(strike.titleRight(), damage.titleLeft(), "4")
	f.curve(boundary.titleRight(), turn.titleLeft(), "4")
	f.curve(damage.right(0), follow.titleLeft(), "4")
	f.curve(turn.right(0), follow.titleLeft(), "4")
	f.curve(follow.titleRight(), roll.titleLeft(), "4")
	f.curve(outcome.titleRight(), removal.titleLeft(), "4")
	f.curve(output.titleRight(), tell.titleLeft(), "4")
	f.curve(tell.titleRight(), read.titleLeft(), "4")
	return f
}
