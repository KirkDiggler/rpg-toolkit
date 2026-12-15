package main

import "fmt"

const takenClaim = "Four sheet answers feed the encounter's move, act and speech checks and keep an unnoticing listener from catching a line."

func whatAStatusTakesAway() figure {
	const ss = dnd5ePath + "session"
	const en = dnd5ePath + "encounter"
	const takenType = "Taken"
	const member = "alice"
	const asleep = `[]string{"Asleep"}`
	f := figure{name: "what-a-status-takes-away", file: "docs/architecture/draw/what_a_status_takes_away.go", claim: takenClaim, width: 1260, height: 1110}
	f.band(2, 10, 20, 1240, 171, "", "THE RULEBOOK'S FOUR RESTRICTIONS", "")
	f.band(5, 10, 205, 1240, 224, "", "MOVE", "")
	f.band(5, 10, 441, 1240, 161, "", "ACT", "")
	f.band(5, 10, 614, 1240, 275, "", "SPEAK", "")
	f.band(5, 10, 901, 1240, 190, "", "NOTICE", "")
	taken := box{kind: constantsBox, ref: typeRef{dnd5ePath + "effects", takenType}, layer: 2, x: 30, y: 59, w: 375, nameWidth: 125, rows: []row{
		{name: "TakenMove"}, {name: "TakenAct"}, {name: "TakenSpeak"}, {name: "TakenNotice"},
	}}
	facts := func(field string, y int) box {
		return box{ref: typeRef{en, "SheetFacts"}, layer: 5, x: 30, y: y, w: 285, nameWidth: 128, rows: []row{{name: field}}}
	}
	note := func(title string, x, y, w, col int, rows ...row) box {
		return box{kind: noteBox, title: title, layer: 5, x: x, y: y, w: w, nameWidth: col, rows: rows}
	}
	refusal := func(typ, field, id, held string, y int) box {
		return box{kind: exampleBox, ref: typeRef{ss, typ}, layer: 5, x: 923, y: y, w: 307, nameWidth: 92, rows: []row{
			{name: field, value: id}, {name: "HeldBy", value: held},
		}}
	}
	move := facts("CannotMove", 251)
	moveDoor := note("encounter: refuseCannotMove / stayHeld", 413, 251, 408, 75,
		row{name: "Refuse", value: "Step; cast that would move its caster"},
		row{name: "Cast", value: "refuseHeldCaster checks the route"},
		row{name: "Driven", value: "clocks hand the held walk to stayHeld"})
	moveErr := refusal("CannotMoveError", memberField, `"`+member+`"`, `[]string{"Held"}`, 271)
	stayed := note("Driven walk", 923, 370, 307, 62, row{name: "Stayed", value: "cannot move: Held"})
	actFacts := facts("CannotAct", 487)
	actDoor := note("encounter: refuseCannotAct", 413, 487, 408, 77,
		row{name: "Refuse", value: "Unlock, Loot, Interact, and other checks"})
	actErr := refusal("CannotActError", memberField, `"`+member+`"`, asleep, 507)
	speech := facts("CannotSpeak", 660)
	speechDoor := note("encounter: Speak / lineSite (creature)", 413, 660, 408, 100,
		row{name: "Speaker", value: "CannotSpeak on the actor"},
		row{name: "Addressee", value: "CannotSpeak on the target"})
	speakErr := refusal("CannotSpeakError", memberField, `"`+member+`"`, asleep, 680)
	answerErr := refusal("CannotAnswerError", "Target", `"cook"`, asleep, 788)
	notice := facts("CannotNotice", 947)
	noticeDoor := note("encounter: perceive a spoken line", 413, 947, 408, 84,
		row{name: "Listener", value: "unnoticing facet gets nothing"})
	noticeOut := note("No refusal for noticing", 923, 947, 307, 89,
		row{name: "Listener", value: "doesn't catch the line"},
		row{name: "Sight", value: "zero sight range"},
		row{name: "Perception", value: "zero passive Perception"})
	f.boxes = []box{taken, move, moveDoor, moveErr, stayed, actFacts, actDoor, actErr,
		speech, speechDoor, speakErr, answerErr, notice, noticeDoor, noticeOut}

	rowLink := func(p, q point, label string) {
		mid := (p.x + q.x) / 2
		f.path(fmt.Sprintf("M%d %d C%d %d,%d %d,%d %d", p.x, p.y, mid, p.y, mid, q.y, q.x-arrowSize, q.y), "4", p, q, right, dashedLine)
		f.label(p.x+8, p.y-7, label, "4")
	}
	const reads = "read by"
	const refuses = "refuses as"
	rowLink(move.right(0), moveDoor.left(0), reads)
	rowLink(moveDoor.right(0), moveErr.titleLeft(), refuses)
	rowLink(moveDoor.right(2), stayed.left(0), "stays as")
	rowLink(actFacts.right(0), actDoor.left(0), reads)
	rowLink(actDoor.right(0), actErr.titleLeft(), refuses)
	rowLink(speech.right(0), speechDoor.left(0), reads)
	rowLink(speechDoor.right(0), speakErr.titleLeft(), refuses)
	rowLink(speechDoor.right(1), answerErr.titleLeft(), refuses)
	rowLink(notice.right(0), noticeDoor.left(0), reads)
	rowLink(noticeDoor.right(0), noticeOut.left(0), "withholds")
	f.label(931, 362, "You are Held; you cannot move.", "4")
	f.label(931, 597, "You are Asleep; you cannot act.", "4")
	f.label(931, 770, "You are Asleep; you cannot speak.", "4")
	f.label(931, 878, "They are Asleep; they cannot answer.", "4")
	return f
}
