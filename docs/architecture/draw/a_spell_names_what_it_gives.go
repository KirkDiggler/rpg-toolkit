package main

const spellGivesClaim = "A spell's cast profile names each condition it gives in Effects, or on a hit in its attack's OnHit, " +
	"with who receives it and which parameter carries the other party; resolution's cast door carries the profile out."

const counterpartField = "CounterpartKey"

func aSpellNamesWhatItGives() figure {
	const (
		actionsDir      = dnd5ePath + "combat/actions"
		namedBySpell    = 1
		oneOnASave      = 2
		perConditionKey = 3
		notHeld         = 4
	)
	f := figure{
		name: "a-spell-names-what-it-gives", file: "docs/architecture/draw/a_spell_names_what_it_gives.go",
		claim: spellGivesClaim, width: 1320, height: 690,
	}
	f.band(3, 10, 20, 1300, 410, "", "WHAT A SPELL DECLARES", actionsDir)
	f.band(5, 10, 445, 1300, 225, "", "WHO CARRIES IT OUT", "resolution, encounter")

	profile := box{ref: typeRef{actionsDir, "CastProfile"}, layer: 3, x: 30, y: 70, w: 440, nameWidth: 150, rows: []row{
		{name: targetField}, {name: saveField}, {name: "Attack", tone: "t3"}, {name: effectsField, tone: "t3", flag: namedBySpell},
		{name: maintenanceField}, {name: "RecipientBlockedBy"},
	}}
	effect := box{ref: typeRef{actionsDir, "CastEffect"}, layer: 3, x: 540, y: 70, w: 370, nameWidth: 160, rows: []row{
		{name: recipientField, tone: "t3"}, {name: refField}, {name: "Parameters"}, {name: counterpartField, flag: perConditionKey},
		{name: "SaveDCKey"}, {name: "OptionKey"}, {name: "IndependentDuration"},
	}}
	recipient := box{kind: constantsBox, ref: typeRef{actionsDir, "CastRecipient"}, layer: 3, x: 970, y: 70, w: 320, nameWidth: 170, rows: []row{
		{name: "CastRecipientCaster"}, {name: "CastRecipientTarget"},
	}}
	attack := box{ref: typeRef{actionsDir, "AttackProfile"}, layer: 3, x: 540, y: 290, w: 370, nameWidth: 160, rows: []row{
		{name: "Damage"}, {name: "OnHit", tone: "t3"},
	}}
	onHit := box{ref: typeRef{actionsDir, "ConditionApplication"}, layer: 3, x: 970, y: 250, w: 320, nameWidth: 130, rows: []row{
		{name: refField}, {name: counterpartField}, {name: "Parameters"}, {name: saveField},
	}}
	carried := box{kind: noteBox, title: "Who reads each field", layer: 5, x: 30, y: 495, w: 1260, nameWidth: 230, rows: []row{
		{name: "RecipientBlockedBy", value: "resolution: not read; a status the target holds refuses a second giving before payment"},
		{name: saveField, value: "resolution: statusCarried allows one effect on a save, to the target; a failed save gives it", flag: oneOnASave},
		{name: maintenanceField, value: "resolution: the caster is given spell_lasting and concentrating under the cast's link"},
		{name: "Attack.OnHit", value: "resolution: the strike gives the attack's on-hit statuses after a hit"},
		{name: "Area.MembershipRef", value: "the encounter tells a member it entered the \"In Fog\" area; no condition is held", flag: notHeld},
	}}
	f.boxes = []box{profile, effect, recipient, attack, onHit, carried}

	f.curve(profile.right(3), effect.titleLeft(), "3")
	f.curve(profile.right(2), attack.titleLeft(), "3")
	f.curve(effect.right(0), recipient.titleLeft(), "3")
	f.curve(attack.right(1), onHit.titleLeft(), "3")
	return f
}
