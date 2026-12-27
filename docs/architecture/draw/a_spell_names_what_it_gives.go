package main

const spellGivesClaim = "A spell's cast profile names each status it gives in Effects, or on a hit in its attack's OnHitStatuses, " +
	"with who receives it and which hole the other party fills; the courier gives each through the game."

func aSpellNamesWhatItGives() figure {
	const (
		actionsDir   = dnd5ePath + "combat/actions"
		namedBySpell = 1
		oneOnASave   = 2
		otherParty   = 3
		keptUp       = 4
	)
	f := figure{
		name: "a-spell-names-what-it-gives", file: "docs/architecture/draw/a_spell_names_what_it_gives.go",
		claim: spellGivesClaim, width: 1320, height: 690,
	}
	f.band(3, 10, 20, 1300, 410, "", "WHAT A SPELL DECLARES", actionsDir)
	f.band(5, 10, 445, 1300, 225, "", "WHO CARRIES IT OUT", "the courier, through status.Game")

	profile := box{ref: typeRef{actionsDir, "CastProfile"}, layer: 3, x: 30, y: 70, w: 440, nameWidth: 150, rows: []row{
		{name: targetField}, {name: saveField}, {name: "Attack", tone: "t3"}, {name: effectsField, tone: "t3", flag: namedBySpell},
		{name: "Concentrating", flag: keptUp}, {name: "Lasting"},
	}}
	effect := box{ref: typeRef{actionsDir, "CastEffect"}, layer: 3, x: 540, y: 70, w: 370, nameWidth: 160, rows: []row{
		{name: recipientField, tone: "t3"}, {name: statusField, tone: "t3"}, {name: "CounterpartHole", flag: otherParty},
		{name: "WithByOption"}, {name: "IndependentDuration"},
	}}
	recipient := box{kind: constantsBox, ref: typeRef{actionsDir, "CastRecipient"}, layer: 3, x: 970, y: 70, w: 320, nameWidth: 170, rows: []row{
		{name: "CastRecipientCaster"}, {name: "CastRecipientTarget"},
	}}
	attack := box{ref: typeRef{actionsDir, "AttackProfile"}, layer: 3, x: 540, y: 290, w: 370, nameWidth: 160, rows: []row{
		{name: "Damage"}, {name: "OnHitStatuses", tone: "t3"}, {name: "OnHitSave"},
	}}
	giving := box{ref: typeRef{actionsDir, "StatusGiving"}, layer: 3, x: 970, y: 250, w: 320, nameWidth: 100, rows: []row{
		{name: "ID"}, {name: withField}, {name: "Rounds"},
	}}
	carried := box{kind: noteBox, title: "What the courier does with each", layer: 5, x: 30, y: 495, w: 1260, nameWidth: 230, rows: []row{
		{name: effectsField, value: "each Status is given through status.Game.Give; one RefusesGiving answer per target refuses the cast before payment"},
		{name: saveField, value: "a contested cast gives each Status to the saver on a failed save", flag: oneOnASave},
		{name: "CounterpartHole", value: "filled with the cast's other party; WithByOption adds the chosen option's With"},
		{name: "OnHitStatuses", value: "given after a hit, all of them behind one OnHitSave when there is one"},
		{name: "Concentrating", value: "given to the caster under the casting's link; Lasting is spell_lasting, a count of rounds"},
	}}
	f.boxes = []box{profile, effect, recipient, attack, giving, carried}

	f.curve(profile.right(3), effect.titleLeft(), "3")
	f.curve(profile.right(2), attack.titleLeft(), "3")
	f.curve(effect.right(0), recipient.titleLeft(), "3")
	f.curve(attack.right(1), giving.titleLeft(), "3")
	return f
}
