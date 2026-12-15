package main

const saysItselfClaim = "A held record supplies its display and part text, but an ending carries its reason as a code rather than a sentence."

func aStatusSaysItself() figure {
	const co = dnd5ePath + "conditions"
	f := figure{name: "a-status-says-itself", file: "docs/architecture/draw/a_status_says_itself.go", claim: saysItselfClaim, width: 1260, height: 409}
	f.band(2, 10, 20, 1240, 224, "", "THE WORDS OF A HELD RECORD", "")
	f.band(5, 10, 259, 1240, 130, "", "THE ENDING", "")
	out := box{ref: typeRef{co, "DescribeConditionOutput"}, layer: 2, x: 30, y: 68, w: 335, nameWidth: 105, rows: []row{
		{name: displayType}, {name: "Does"}, {name: "Ends"}, {name: "Left"},
	}}
	display := box{ref: typeRef{co, displayType}, layer: 2, x: 437, y: 68, w: 250, nameWidth: 89, rows: []row{
		{name: displayNameField}, {name: "Detail"}, {name: "Keeper"},
	}}
	parts := box{ref: typeRef{dnd5ePath + "effects", "SayPartOutput"}, layer: 2, x: 764, y: 68, w: 450, nameWidth: 89, rows: []row{
		{name: "Does"}, {name: "Ends"}, {name: "Left"},
	}}
	ending := box{kind: noteBox, title: "Reason passed upward", layer: 5, x: 30, y: 307, w: 1184, nameWidth: 113, rows: []row{
		{name: reasonField, value: "e.g. given_antidote; the rules can say it in words, but production does not call that renderer", flag: 1},
	}}
	f.boxes = []box{out, display, parts, ending}
	f.curve(out.right(0), display.titleLeft(), "4")
	return f
}
