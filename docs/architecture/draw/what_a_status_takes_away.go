package main

const takenClaim = "Both sheets answer four restrictions; the encounter checks the relevant answer before allowing " +
	"a move, action, or line of speech, and excludes members who cannot notice from perception."

const actWord = "Act"

func whatAStatusTakesAway() figure {
	const ss = dnd5ePath + "session"
	const takenType = "Taken"
	f := figure{name: "what-a-status-takes-away", file: "docs/architecture/draw/what_a_status_takes_away.go", claim: takenClaim, width: 1260, height: 785}
	f.band(2, 10, 20, 1240, 201, "", "WHAT THE SHEET ANSWERS", "")
	f.band(5, 10, 235, 1240, 530, "", "WHO ASKS AND WHAT THE PLAYER IS TOLD", "")
	taken := box{kind: constantsBox, ref: typeRef{dnd5ePath + "effects", takenType}, layer: 2, x: 30, y: 65, w: 270, nameWidth: 116, rows: []row{
		{name: "TakenMove"}, {name: "TakenAct"}, {name: "TakenSpeak"}, {name: "TakenNotice"},
	}}
	sheets := box{ref: typeRef{dnd5ePath + "encounter", "SheetFacts"}, layer: 2, x: 392, y: 65, w: 350, nameWidth: 128, rows: []row{
		{name: "CannotMove"}, {name: "CannotAct"}, {name: "CannotSpeak"}, {name: "CannotNotice"},
	}}
	doors := box{kind: noteBox, title: "Where the encounter asks", layer: 5, x: 30, y: 285, w: 550, nameWidth: 95, rows: []row{
		{name: "Move", value: "Step, before a voluntary move"},
		{name: actWord, value: "paying doors, e.g. Loot, Unlock, Interact"},
		{name: "Speak", value: "Speak: check speaker, then addressee"},
		{name: "Notice", value: "perception and who catches a spoken line"},
	}}
	errBox := func(name, subject string, y int) box {
		return box{ref: typeRef{ss, name}, layer: 5, x: 648, y: y, w: 545, nameWidth: 95, rows: []row{{name: subject}, {name: "HeldBy"}}}
	}
	words := box{kind: noteBox, title: "One refusal of each kind", layer: 5, x: 30, y: 465, w: 550, nameWidth: 104, rows: []row{
		{name: "Move", value: "You are Held; you cannot move."},
		{name: actWord, value: "You are Asleep; you cannot act."},
		{name: "Speak", value: "You are Asleep; you cannot speak."},
		{name: "Answer", value: "They are Asleep; they cannot answer."},
	}}
	f.boxes = []box{taken, sheets, doors, words,
		errBox("CannotMoveError", memberField, 285), errBox("CannotActError", memberField, 395),
		errBox("CannotSpeakError", memberField, 505), errBox("CannotAnswerError", "Target", 615)}
	f.curve(taken.titleRight(), sheets.titleLeft(), "4")
	return f
}
