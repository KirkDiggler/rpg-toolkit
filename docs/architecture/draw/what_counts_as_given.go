package main

const countsAsGivenClaim = "A giving counts for its receiver whether it attaches a record or not, but ignoring or refusing a giving sends no event for it."

func whatCountsAsGiven() figure {
	const ev = dnd5ePath + "events"
	f := figure{name: "what-counts-as-given", file: "docs/architecture/draw/what_counts_as_given.go", claim: countsAsGivenClaim, width: 1260, height: 615}
	f.band(1, 10, 20, 1240, 335, "", "TWO EVENTS, ONE MATCH ON THE RECEIVER", "")
	f.band(4, 14, 370, 1232, 224, "", "WHICH GIVINGS COUNT", "")
	applied := box{ref: typeRef{ev, "ConditionAppliedEvent"}, layer: 1, x: 30, y: 70, w: 350, nameWidth: 116, rows: []row{
		{name: "Target"}, {name: "Condition"},
	}}
	given := box{ref: typeRef{ev, "ConditionGivenEvent"}, layer: 1, x: 30, y: 215, w: 350, nameWidth: 116, rows: []row{
		{name: memberIDField}, {name: "ConditionID"},
	}}
	withRecord := box{kind: noteBox, title: "ConditionAppliedTopic", layer: 1, x: 425, y: 70, w: 395, nameWidth: 82, rows: []row{
		{name: "Beat", value: "condition_given"}, {name: aboutField, value: "the attached record's target"},
		{name: "ID", value: "authored site ID, else rulebook ref ID"},
	}}
	withoutRecord := box{kind: noteBox, title: "ConditionGivenTopic", layer: 1, x: 425, y: 215, w: 395, nameWidth: 82, rows: []row{
		{name: "Beat", value: "condition_given_without_attachment"}, {name: aboutField, value: "the receiver"}, {name: "ID", value: "ConditionID, already a bare ID"},
	}}
	match := box{kind: noteBox, title: "Given to this holder?", layer: 1, x: 860, y: 70, w: 370, nameWidth: 80, rows: []row{
		{name: "Match", value: "same holder and named ID"}, {name: "Reject", value: "the giving's own record"},
		{name: "Pair", value: "both beats use the same guard"},
	}}
	yes := box{kind: noteBox, title: "Counts as given", layer: 4, x: 30, y: 420, w: 647, nameWidth: 140, rows: []row{
		{name: "First attachment", value: "applied to the receiver"},
		{name: "Restart, same set", value: "given without another attachment"},
		{name: "Restart, changed", value: "applied to retained and added receivers"},
		{name: "Nothing to hold", value: "given after its acts, without attachment"},
	}}
	no := box{kind: noteBox, title: "Does not count", layer: 4, x: 728, y: 420, w: 502, nameWidth: 115, rows: []row{
		{name: "Ignored repeat", value: "no giving event"}, {name: "Refusal", value: "no giving event"},
	}}
	f.boxes = []box{applied, given, withRecord, withoutRecord, match, yes, no}
	f.curve(applied.titleRight(), withRecord.titleLeft(), "4")
	f.curve(given.titleRight(), withoutRecord.titleLeft(), "4")
	f.curve(withRecord.titleRight(), match.titleLeft(), "4")
	f.curve(withoutRecord.titleRight(), match.titleLeft(), "4")
	return f
}
