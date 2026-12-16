package main

const twoClocksClaim = "A next-turn part can end on its holder's fight turn or on a one-round deadline kept by the encounter."

func twoClocks() figure {
	const (
		encounter     = "rulebooks/dnd5e/encounter"
		events        = "rulebooks/dnd5e/events"
		resolution    = "rulebooks/dnd5e/resolution"
		cause         = "Cause"
		applicationID = "ApplicationID"
		countName     = "CountName"
		subjectID     = "SubjectID"
	)
	f := figure{name: "two-clocks", file: "docs/architecture/draw/two_clocks.go", claim: twoClocksClaim, width: 1260, height: 1100}
	f.band(1, 10, 20, 1240, 177, "", "A HOLDER'S TURNS AND THE WORLD'S ROUNDS", "")
	f.band(3, 10, 212, 1240, 212, "", "THE ENCOUNTER OWNS THE WORLD-ROUND DEADLINE", "")
	f.band(4, 10, 439, 1240, 212, "", "A RECORD ASKS; WORLD TIME ANSWERS", "")
	f.band(4, 10, 666, 1240, 194, "", "A NEXT-TURN WAIT USES THE HOLDER'S CLOCK", "")
	f.band(2, 14, 875, 1232, 205, "", "WHAT A SITE CAN WRITE", "")
	turn := box{ref: typeRef{events, "TurnEndEvent"}, layer: 1, x: 30, y: 70, w: 273, nameWidth: 90, rows: []row{{name: subjectID}, {name: "Round"}}}
	duration := box{kind: noteBox, title: "bindDurationPart", layer: 1, x: 345, y: 70, w: 387, nameWidth: 90, rows: []row{
		{name: "Keeps", value: "remaining turns in the part's bag"}, {name: "Decrements", value: "at its holder's turn end"},
		{name: "Free roam", value: "no turn-end save", flag: 1},
	}}
	world := box{kind: noteBox, title: "Encounter.WorldRound", layer: 1, x: 790, y: 70, w: 440, nameWidth: 100, rows: []row{
		{name: "Reads", value: "the world clock's high-water mark"}, {name: "Advances", value: "with a world pace or fight round"}, {name: "Rest", value: "can cross a deadline in one jump"},
	}}
	arm := box{ref: typeRef{encounter, "ArmStatusLapseInput"}, layer: 3, x: 30, y: 262, w: 256, nameWidth: 100, rows: []row{
		{name: memberField}, {name: applicationField}, {name: countField}, {name: roundsField},
	}}
	deadline := box{ref: typeRef{encounter, "StatusLapseData"}, layer: 3, x: 317, y: 262, w: 260, nameWidth: 102, rows: []row{
		{name: memberField}, {name: applicationField}, {name: countField}, {name: "At"},
	}}
	scale := box{ref: typeRef{encounter, "ScaleStatusLapseInput"}, layer: 3, x: 617, y: 262, w: 282, nameWidth: 104, rows: []row{
		{name: applicationField}, {name: countField}, {name: "Times"}, {name: "Over"}, {name: cause},
	}}
	scaled := box{ref: typeRef{encounter, "ScaleStatusLapseOutput"}, layer: 3, x: 936, y: 262, w: 294, nameWidth: 96, rows: []row{{name: "Found"}, {name: "RoundsLeft"}}}
	request := box{ref: typeRef{events, "StatusRoundCountChangedEvent"}, layer: 4, x: 30, y: 489, w: 306, nameWidth: 116, rows: []row{
		{name: applicationID}, {name: countName}, {name: roundsField}, {name: "Numerator"}, {name: "Denominator"},
	}}
	change := box{ref: typeRef{resolution, "StatusRoundCountChange"}, layer: 4, x: 360, y: 489, w: 288, nameWidth: 116, rows: []row{
		{name: memberField}, {name: applicationID}, {name: countName}, {name: roundsField}, {name: "RoundDown"},
	}}
	lapse := box{ref: typeRef{resolution, "Lapse"}, layer: 4, x: 676, y: 489, w: 243, nameWidth: 115, rows: []row{
		{name: memberField}, {name: applicationID}, {name: countName}, {name: cause},
	}}
	lapsed := box{ref: typeRef{events, "StatusLapsedEvent"}, layer: 4, x: 956, y: 489, w: 274, nameWidth: 115, rows: []row{
		{name: subjectID}, {name: applicationID}, {name: countName}, {name: cause},
	}}
	wait := box{ref: typeRef{events, "NextTurnAwaitedEvent"}, layer: 4, x: 30, y: 716, w: 306, nameWidth: 116, rows: []row{
		{name: subjectID}, {name: applicationID}, {name: countName},
	}}
	awaited := box{ref: typeRef{resolution, "NextTurnAwaited"}, layer: 4, x: 360, y: 716, w: 288, nameWidth: 116, rows: []row{
		{name: memberField}, {name: applicationID}, {name: countName},
	}}
	landWait := box{kind: noteBox, title: "Session lands the next-turn wait", layer: 4, x: 676, y: 716, w: 554, nameWidth: 134, rows: []row{
		{name: "World clock", value: "arm one round under this application and count"},
		{name: "Fight clock", value: "arm nothing for a wait announced in a fight"},
		{name: "Fight ends first", value: "arm on the world clock if still waiting"},
		{name: "Late joiner", value: "carried timer can lapse before first turn", flag: 2},
		{name: "Reason", value: "next_turn on either clock"},
	}}
	after := box{kind: noteBox, title: "ends_after_given", layer: 2, x: 30, y: 925, w: 400, nameWidth: 120, rows: []row{
		{name: "Site word", value: "{status: coffee, rounds: 4}"}, {name: "First coffee", value: "starts a named round count"},
		{name: "Later coffee", value: "does not restart that count"}, {name: "At deadline", value: "reason: rounds_after_given_coffee"},
	}}
	half := box{kind: noteBox, title: "rounds_halve_when_given", layer: 2, x: 458, y: 925, w: 369, nameWidth: 93, rows: []row{
		{name: "Site word", value: "coffee"}, {name: "Effect", value: "halve the giving's own count"},
		{name: "Odd", value: "round down"}, {name: "One left", value: "ends in the giving verb"}, {name: "No count", value: "nothing to scale"},
	}}
	words := box{kind: noteBox, title: "Held back from sites", layer: 2, x: 857, y: 925, w: 373, nameWidth: 61, rows: []row{
		{name: "After", value: "ends_after_given with turns"}, {name: "Halve", value: "turns_halve_when_given"},
	}}
	f.boxes = []box{turn, duration, world, arm, deadline, scale, scaled, request, change, lapse, lapsed, wait, awaited, landWait, after, half, words}
	f.curve(turn.titleRight(), duration.titleLeft(), "4")
	f.curve(arm.titleRight(), deadline.titleLeft(), "4")
	f.curve(scale.titleRight(), scaled.titleLeft(), "4")
	f.curve(request.titleRight(), change.titleLeft(), "4")
	f.curve(lapse.titleRight(), lapsed.titleLeft(), "4")
	f.curve(wait.titleRight(), awaited.titleLeft(), "4")
	f.curve(awaited.titleRight(), landWait.titleLeft(), "4")
	f.label(677, 632, "When due, the session sends a Lapse for the count that expired.", "4")
	return f
}
