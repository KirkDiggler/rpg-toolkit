package main

const partInPlayClaim = "A concentration recipe ends on a drop to zero, while its output appends a save question on a hit; " +
	"resolution reads no such question, as the concentrating status asks its own save."

const (
	bagField         = "Bag"
	absentValue      = "none"
	stateType        = "State"
	terminalField    = "Terminal"
	kindField        = "Kind"
	aboutField       = "About"
	reasonField      = "Reason"
	paramsField      = "Params"
	guardField       = "When"
	amountField      = "Amount"
	memberIDField    = "MemberID"
	refField         = "Ref"
	onField          = "On"
	outputsField     = "Outputs"
	transitionsField = "Transitions"
)

func partInPlay() figure {
	const (
		machine = "mechanics/effects/machine"
		effects = "mechanics/effects"
		events  = "rulebooks/dnd5e/events"
	)
	f := figure{name: "a-part-in-play", file: "docs/architecture/draw/a_part_in_play.go", claim: partInPlayClaim, width: 1260, height: 690}
	f.band(1, 10, 20, 1240, 360, "", "THE CONCENTRATION PART, FILLED IN", "")
	f.band(4, 14, 400, 1232, 270, "", "ONE HIT ON A HOLDER WHO STAYS ABOVE ZERO", "left to right")
	recipe := box{kind: exampleBox, ref: typeRef{machine, "Recipe"}, layer: 1, x: 30, y: 70, w: 252, nameWidth: 80, rows: []row{
		{name: refField, value: "input Ref"}, {name: "Initial", value: "active"}, {name: bagField, value: "{}"},
		{name: "Trackers", value: absentValue}, {name: "States", value: "active, ended"},
	}}
	active := box{kind: exampleBox, ref: typeRef{machine, stateType}, title: "machine.State: active", layer: 1, x: 330, y: 70, w: 250, nameWidth: 100, rows: []row{
		{name: outputsField, value: "1"}, {name: transitionsField, value: "1"}, {name: terminalField, value: "false"},
	}}
	ended := box{kind: exampleBox, ref: typeRef{machine, stateType}, title: "machine.State: ended", layer: 1, x: 330, y: 267, w: 250, nameWidth: 100, rows: []row{
		{name: terminalField, value: "true"},
	}}
	output := box{kind: exampleBox, ref: typeRef{effects, "Output"}, layer: 2, x: 640, y: 70, w: 270, nameWidth: 64, rows: []row{
		{name: kindField, value: "concentration"}, {name: paramsField, value: "owner; optional ability"}, {name: guardField, value: absentValue}, {name: amountField, value: absentValue},
	}}
	transition := box{kind: exampleBox, ref: typeRef{machine, "Transition"}, layer: 1, x: 640, y: 204, w: 270, nameWidth: 64, rows: []row{
		{name: onField, value: "dropped_to_zero"}, {name: aboutField, value: "holder"}, {name: guardField, value: absentValue},
		{name: "To", value: "ended"}, {name: "Do", value: absentValue}, {name: reasonField, value: "caster_down"},
	}}
	attach := box{kind: noteBox, title: "attachConcentration", layer: 3, x: 956, y: 70, w: 274, nameWidth: 65, rows: []row{
		{name: "Topic", value: "DamageTakenTopic", flag: 1}, {name: "If", value: "holder takes damage"}, {name: "And", value: "did not drop to zero"},
		{name: "Reacts", value: "output must be allowed"},
		{name: "DC", value: "max(10, Amount/2)"}, {name: "Adds", value: "a FollowUp"},
	}}
	hit := box{kind: exampleBox, ref: typeRef{events, "DamageTakenEvent"}, layer: 4, x: 30, y: 450, w: 258, nameWidth: 106, rows: []row{
		{name: memberIDField, value: "holder ID"}, {name: amountField, value: "6"}, {name: "DroppedToZero", value: "false"}, {name: "FollowUps", value: "empty at publish"},
	}}
	question := box{kind: exampleBox, ref: typeRef{events, "FollowUp"}, layer: 4, x: 315, y: 450, w: 290, nameWidth: 84, rows: []row{
		{name: "SaverID", value: "holder ID"}, {name: "Ability", value: "CON (default)"}, {name: "DC", value: "10"},
		{name: "Cause", value: "concentration"}, {name: "OnFailure", value: "owner; reason damage"},
	}}
	unread := box{kind: noteBox, title: "Resolution at this head", layer: 4, x: 645, y: 450, w: 585, nameWidth: 110, rows: []row{
		{name: "FollowUps", value: "not read: resolution carries held statuses", flag: 2},
		{name: "Instead", value: "concentrating asks its holder's save when hurt"},
		{name: "On failure", value: "concentrating ends, and its link with it"},
	}}
	f.boxes = []box{recipe, active, ended, output, transition, attach, hit, question, unread}
	f.curve(recipe.right(4), active.titleLeft(), "1")
	f.curve(recipe.right(4), ended.titleLeft(), "1")
	f.curve(active.right(0), output.titleLeft(), "2")
	f.curve(active.right(1), transition.titleLeft(), "1")
	f.curve(output.titleRight(), attach.titleLeft(), "4")
	f.curve(transition.left(3), ended.titleRight(), "n")
	f.curve(hit.right(3), question.titleLeft(), "1")
	f.curve(question.titleRight(), unread.titleLeft(), "4")
	return f
}
