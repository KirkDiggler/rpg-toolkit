package main

import "fmt"

const hooksClaim = "The rulebook declares twelve chains a condition can add to and five stages to add at; " +
	"the part kinds reach five of the chains, and hand-written conditions subscribe to chains and topics themselves."

const concentrationKind = "concentration"

func whereAConditionHooksIn() figure {
	const byHandTwo, byHandThree = "by hand: 2", "by hand: 3"
	f := figure{
		name: "where-a-condition-hooks-in", file: "docs/architecture/draw/where_a_condition_hooks_in.go",
		claim: hooksClaim, width: 1260, height: 600,
	}
	f.band(2, 10, 20, 500, 560, "", "PART KINDS AND STAGES", "")
	f.band(4, 520, 20, 730, 560, "", "CHAINS AND TOPICS", "events, combat")

	kinds := box{kind: noteBox, title: "Part kinds that attach to a chain", layer: 2, x: 30, y: 70, w: 400, nameWidth: 180, rows: []row{
		{name: "advantage, disadvantage", value: "attachAdvantage"},
		{name: "damage_bonus", value: "attachDamage"},
		{name: "resistance", value: "attachResistance"},
		{name: "roll_modifier", value: "no chain: the roll asks"},
		{name: "end_on_save", value: "topics, not chains"},
		{name: concentrationKind, value: "topics, not chains"},
		{name: "the 12 others", value: "no chain"},
	}}
	stages := box{kind: noteBox, title: "combat stages, in order", layer: 2, x: 30, y: 330, w: 400, nameWidth: 180, rows: []row{
		{name: "combat.StageBase", value: `"base"`},
		{name: "combat.StageFeatures", value: `"features"`, flag: 2},
		{name: "combat.StageConditions", value: `"conditions"`, flag: 2},
		{name: "combat.StageEquipment", value: `"equipment"`},
		{name: "combat.StageFinal", value: `"final"`},
	}}
	const reachedByNoKind = 1
	chains := box{kind: noteBox, title: "The twelve chains", layer: 4, x: 560, y: 70, w: 670, nameWidth: 235, rows: []row{
		{name: "events.AttackChain", value: "parts at features; by hand: 13"},
		{name: "events.SavingThrowChain", value: "parts at conditions; by hand: 1"},
		{name: "events.AbilityCheckChain", value: "parts at conditions; by hand: 0"},
		{name: "events.DamageChain", value: "parts at features; by hand: 6"},
		{name: "events.IncomingDamageChain", value: "parts at final; by hand: 3"},
		{name: "combat.ACChain", value: byHandThree, flag: reachedByNoKind},
		{name: "events.MovementChain", value: byHandTwo, flag: reachedByNoKind},
		{name: "events.PostRollOfferChain", value: byHandTwo, flag: reachedByNoKind},
		{name: "events.PostCheckRollOfferChain", value: byHandTwo, flag: reachedByNoKind},
		{name: "events.PostSaveRollOfferChain", value: "by hand: 1", flag: reachedByNoKind},
		{name: "events.PostAttackRollChain", value: "by hand: 0; a beat reads it", flag: 3},
		{name: "events.PostHitChain", value: "no condition", flag: reachedByNoKind},
	}}
	topics := box{kind: noteBox, title: "Topics a hand-written condition waits for", layer: 4, x: 560, y: 380, w: 670, nameWidth: 235, rows: []row{
		{name: "events.TurnStartTopic", value: byHandThree},
		{name: "events.TurnEndTopic", value: "by hand: 8"},
		{name: "events.CombatEndTopic", value: "by hand: 8"},
		{name: "events.RestTopic", value: "by hand: 5 itself, 16 by subscribeRemoveOnRest"},
		{name: "events.OfferTakenTopic", value: byHandThree},
		{name: "events.DamageReceivedTopic", value: "by hand: 1"},
	}}
	f.boxes = []box{kinds, stages, chains, topics}

	attaches := func(from, to int) {
		p, q := kinds.right(from), chains.left(to)
		mid := (p.x + q.x) / 2
		f.path(fmt.Sprintf("M%d %d C%d %d,%d %d,%d %d", p.x, p.y, mid, p.y, mid, q.y, q.x-arrowSize, q.y), "2", p, q, right, dashedLine)
	}
	attaches(0, 0)
	attaches(0, 1)
	attaches(0, 2)
	attaches(1, 3)
	attaches(2, 4)
	f.label(442, 100, "attaches to", "2")
	return f
}
