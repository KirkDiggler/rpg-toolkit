package main

import "fmt"

const toldClaim = "One rule answers a frame twice: before an attack to tell the player, and at the roll to change it; " +
	"the answer is spelled three ways, and the registry entry says how each condition answers."

const (
	answerField      = "Answer"
	effectsField     = "Effects"
	sourceRowName    = "Source"
	maintenanceField = "Maintenance"
	recipientField   = "Recipient"
	coordinatorField = "Coordinator"
	setField         = "Set"
	targetField      = "Target"
)

func toldBeforeAndAppliedAtTheRoll() figure {
	const (
		contributionsDir = dnd5ePath + "contributions"
		spelledThreeWays = 1
		onlyAnAttack     = 2
		noRuleToAsk      = 3
		heldUnasked      = 4
	)
	f := figure{
		name: "told-before-and-applied-at-the-roll", file: "docs/architecture/draw/told_before_and_applied_at_the_roll.go",
		claim: toldClaim, width: 1320, height: 1010,
	}
	f.band(4, 10, 20, 1300, 480, "", "THE QUESTION AND ITS ANSWER", contributionsDir)
	f.band(2, 10, 515, 1300, 215, "", "WHO ASKS, AND WHEN", "")
	f.band(1, 10, 745, 1300, 245, "", "HOW AN ENTRY SAYS IT ANSWERS", "conditions/descriptor.go")

	assessor := box{ref: typeRef{contributionsDir, "ActionAssessor"}, layer: 4, x: 30, y: 70, w: 480, nameWidth: 100, rows: []row{
		{name: "AssessAction"},
	}}
	output := box{ref: typeRef{contributionsDir, "AssessActionOutput"}, layer: 4, x: 30, y: 150, w: 480, nameWidth: 110, rows: []row{
		{name: answerField, tone: "t4"},
	}}
	answer := box{ref: typeRef{contributionsDir, answerField}, layer: 4, x: 30, y: 230, w: 480, nameWidth: 110, rows: []row{
		{name: "Decision", tone: "t4"}, {name: "Benefit"}, {name: "AttackMode"}, {name: "Damage"}, {name: rollField},
	}}
	decision := box{ref: typeRef{contributionsDir, "Decision"}, layer: 4, x: 30, y: 395, w: 480, nameWidth: 110, rows: []row{
		{name: "Applicability", tone: "t4"}, {name: reasonField},
	}}
	applicability := box{kind: constantsBox, ref: typeRef{contributionsDir, "Applicability"}, layer: 4, x: 560, y: 70, w: 300, nameWidth: 120, rows: []row{
		{name: "Applies", flag: spelledThreeWays}, {name: "DoesNotApply"}, {name: "Depends"},
	}}
	state := box{kind: constantsBox, ref: typeRef{contributionsDir, "EffectState"}, layer: 4, x: 560, y: 195, w: 300, nameWidth: 135, rows: []row{
		{name: "StateApplies", flag: spelledThreeWays}, {name: "StateDoesNotApply"}, {name: "StateDepends"}, {name: "StateUnavailable"},
	}}
	verdict := box{kind: constantsBox, ref: typeRef{"mechanics/effects/machine", "Verdict"}, layer: 4, x: 560, y: 340, w: 300, nameWidth: 120, rows: []row{
		{name: "Applies", flag: spelledThreeWays}, {name: "DoesNotApply"}, {name: "Depends"},
	}}
	effect := box{ref: typeRef{contributionsDir, "Effect"}, layer: 4, x: 890, y: 70, w: 410, nameWidth: 120, rows: []row{
		{name: "ID"}, {name: sourceRowName}, {name: "Description"}, {name: "State", tone: "t4"}, {name: reasonField},
		{name: "Participation"}, {name: "Benefit"},
	}}
	inform := box{ref: typeRef{dnd5ePath + "resolution", "InformAttackOutput"}, layer: 4, x: 890, y: 290, w: 410, nameWidth: 120, rows: []row{
		{name: effectsField, tone: "t4"}, {name: "ByTarget"}, {name: "HeldByTarget"},
	}}

	before := box{kind: noteBox, title: "Before the roll: told", layer: 2, x: 30, y: 565, w: 610, nameWidth: 150, rows: []row{
		{name: "what", value: "an attack, or a cast with an attack roll", flag: onlyAnAttack},
		{name: "who asks", value: "session attachEffects, in Afford only"},
		{name: "through", value: "resolution.InformAttack"},
		{name: "own effects", value: "conditions.AssessActionEffects"},
		{name: "target's seen", value: "conditions.AssessTargetHeldEffects"},
		{name: "authored held", value: "one depends row; its parts are not asked", flag: heldUnasked},
	}}
	atRoll := box{kind: noteBox, title: "At the roll: applied, on the chain", layer: 2, x: 680, y: 565, w: 610, nameWidth: 150, rows: []row{
		{name: "own rule", value: "executeRule, then the handler adds"},
		{name: "held rule", value: "applyHeldAttack, or ExecuteHeldEffect"},
		{name: "a part", value: "its kind's attach asks executeAssessment"},
		{name: "own code only", value: "Pack Tactics, Protection", flag: noRuleToAsk},
		{name: "nothing", value: "Sanctuary, told as unavailable", flag: noRuleToAsk},
		{name: "authored held", value: "its parts' kinds, from the holding's details", flag: heldUnasked},
	}}

	entry := box{ref: typeRef{conditionsPath, "descriptor"}, layer: 1, x: 30, y: 795, w: 460, nameWidth: 120, rows: []row{
		{name: "ownAction"}, {name: "againstHolder"}, {name: "heldRule"},
	}}
	bearing := box{kind: constantsBox, ref: typeRef{conditionsPath, "bearingKind"}, layer: 1, x: 540, y: 795, w: 330, nameWidth: 190, rows: []row{
		{name: "bearingNone"}, {name: "bearingAnswers"}, {name: "bearingNotYetAnswering"},
	}}
	shapes := box{kind: noteBox, title: "The rule an answer comes from", layer: 1, x: 920, y: 795, w: 370, nameWidth: 120, rows: []row{
		{name: "the type", value: "own action: AssessAction"},
		{name: "heldRule", value: "attacks against the holder"},
		{name: "a part", value: "its kind's assess"},
		{name: "bearingNone", value: "no row, but see the mark", flag: heldUnasked},
	}}
	f.boxes = []box{assessor, output, answer, decision, applicability, state, verdict, effect, inform, before, atRoll, entry, bearing, shapes}

	// Fields that hold a shape.
	p, q := assessor.left(0), output.titleLeft()
	f.path(fmt.Sprintf("M%d %d H18 V%d H%d", p.x, p.y, q.y, q.x-arrowSize), "4", p, q, right, "")
	p, q = output.left(0), answer.titleLeft()
	f.path(fmt.Sprintf("M%d %d H18 V%d H%d", p.x, p.y, q.y, q.x-arrowSize), "4", p, q, right, "")
	p, q = answer.left(0), decision.titleLeft()
	f.path(fmt.Sprintf("M%d %d H18 V%d H%d", p.x, p.y, q.y, q.x-arrowSize), "4", p, q, right, "")
	f.curve(decision.right(0), applicability.titleLeft(), "4")
	f.hook(inform.right(0), effect.titleRight(), "4", 8)
	p, q = effect.left(3), state.titleRight()
	f.path(fmt.Sprintf("M%d %d H875 V%d H%d", p.x, p.y, q.y, q.x+arrowSize), "4", p, q, left, "")

	// The bearing's kind, read by the entry's two bearings.
	p, q = entry.right(0), bearing.titleLeft()
	f.path(fmt.Sprintf("M%d %d H515 V%d H%d", p.x, p.y, q.y, q.x-arrowSize), "1", p, q, right, dashedLine)
	f.label(494, 790, "its kind", "1")
	p, q = entry.right(2), shapes.left(1)
	f.path(fmt.Sprintf("M%d %d H500 V970 H900 V%d H%d", p.x, p.y, q.y, q.x-arrowSize), "1", p, q, right, dashedLine)
	f.label(560, 960, "builds the held rule", "1")
	return f
}
