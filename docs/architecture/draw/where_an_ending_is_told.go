package main

const endingToldClaim = "When an ordinary status ends, its own name and reason travel with the removal; a concentration break has its own report."

func whereAnEndingIsTold() figure {
	const rs = dnd5ePath + "resolution"
	const en = dnd5ePath + "encounter"
	f := figure{name: "where-an-ending-is-told", file: "docs/architecture/draw/where_an_ending_is_told.go", claim: endingToldClaim, width: 1260, height: 770}
	f.band(4, 10, 20, 1240, 411, "", "WHAT RESOLUTION HANDS BACK", "")
	f.band(5, 10, 446, 1240, 307, "", "WHERE THE SESSION TELLS IT", "")
	out := func(name string, x, y int, fields ...string) box {
		b := box{ref: typeRef{rs, name}, layer: 4, x: x, y: y, w: 346, nameWidth: 105}
		for _, field := range fields {
			b.rows = append(b.rows, row{name: field})
		}
		return b
	}
	boundary := out("BoundaryOutcome", 30, 70, endedField)
	give := out("GiveStatusOutput", 30, 174, "Resolved")
	strike := out("StrikeOutcome", 30, 278, "Conditions")
	condition := out("ConditionOutcome", 450, 278, "Imposed", "Contest")
	contest := out("ContestOutcome", 884, 359, "Imposed")
	result := out(outputType, 450, 174, endedField)
	short := out("ShortRestOutput", 884, 70, endedField)
	long := out("LongRestOutput", 884, 174, endedField)
	depart := out("DepartOutput", 884, 278, endedField)
	tell := box{ref: typeRef{en, "TellEndedInput"}, layer: 5, x: 30, y: 495, w: 343, nameWidth: 105, rows: []row{{name: endedField}}}
	removal := box{ref: typeRef{en, "ActivationResult"}, layer: 5, x: 450, y: 495, w: 346, nameWidth: 95, rows: []row{
		{name: "Address"}, {name: displayNameField}, {name: reasonField},
	}}
	audience := box{kind: noteBox, title: "How the ending is told", layer: 5, x: 884, y: 495, w: 346, nameWidth: 87, rows: []row{
		{name: "Ordinary", value: "holder and those who see them"},
		{name: "Rest", value: "holder and those who see them"},
		{name: "Departure", value: "whole encounter, on leave or end"},
		{name: "Break", value: "concentration: whole encounter"},
	}}
	f.boxes = []box{boundary, give, strike, condition, contest, result, short, long, depart, tell, removal, audience}
	f.curve(give.right(0), result.titleLeft(), "4")
	f.curve(strike.right(0), condition.titleLeft(), "4")
	f.curve(condition.right(1), contest.titleLeft(), "4")
	f.curve(tell.right(0), removal.titleLeft(), "4")
	return f
}
