---
name: rulebooks/dnd5e conditions
description: How a condition is written, where it hooks into the rulebook's rolls, what a roll carries that a condition can read, and every condition in the registry
updated: 2026-12-17
confidence: two drawings read their boxes from Go declarations, the third is notes; behavior is cited in the proof tables
---

# Conditions

**Paths:** `rulebooks/dnd5e/conditions/`, with the part kinds in `rulebooks/dnd5e/effects/`, the chains in `rulebooks/dnd5e/events/` and `rulebooks/dnd5e/combat/`, and the roll's facts in `rulebooks/dnd5e/contributions/`.

A **condition** is anything a creature's sheet holds that changes its rolls or its turn: Dodging, Blessed, a fighting style, a monster trait. The package keeps one **registry**, a list with one entry per condition type, and every read of a condition goes through it.

A few words recur. A **part** is one piece of behavior, such as disadvantage on attack rolls or an ending at a rest. A **site status** is a status an author writes in a site's content; it compiles to parts and lands on a sheet as an **authored record**. A **state machine** runs a **recipe**: its named states, and the moves between them when a **beat**, a named event such as a rest or a turn end, arrives. A **chain** is a topic the rulebook publishes with a staged list that each subscriber may add a step to, for a roll, a value such as Armor Class, or a step of movement. A part's **guard** is its `When`: a test on a roll's facts that decides whether the part applies.

## What this is for

KirkDiggler, 17 December 2026:

> We have been creating architecture docs for future us to benefit from. The rough edges you see could be better if we understood the architecture better.

- **Holds:** Two of the three drawings read their boxes from the code's own declarations, so the draw tool fails when a drawn field changes; the hooks drawing is notes only, and the tool checks only that its committed picture matches its Go source. The tool's check also fails when a cited test is gone.
- **Falls short:** The drawings show shapes; what each hand-written condition does is read from its own file, and the table at the end of this page is checked by hand, not by a test.

> our want is to be able to have most classes effects level 1-3 implemented. We made the conditions so we can learn the basics. What we have now is the first iteration ... I suspect we implemented some things that could use another revision to smooth them out. Through the examples I am hoping to flesh out a good, flexible, composable, extensible package.

- **Holds:** Four entries are built from parts rather than by hand: Blessed, Baned and Poisoned are lists of the same parts a site's status uses, and Raging is a recipe for the same state machine those parts run on.
- **Falls short:** Thirty-seven entries are written by hand as their own Go types, and thirty-five of them subscribe themselves to what they change. The part kinds attach to five of the rulebook's twelve chains, and a part's guard can read four of the fourteen facts a roll carries about its action.

<details><summary>Proof: 8 claims</summary>

| Claim | Proof |
|---|---|
| The three-ways and roll drawings draw type boxes, whose rows the tool reads from the declarations; the hooks drawing has only note boxes. | `docs/architecture/draw/three_ways_a_condition_is_written.go`, `what_a_roll_carries.go` (their `typeRef` boxes); `where_a_condition_hooks_in.go` (four `noteBox`es); `docs/architecture/draw/figure.go:box.resolve` |
| A drawn field that no longer exists, or a committed drawing that differs from its Go source, fails the module's test. | `docs/architecture/draw/source.go:typeRef.lookup`; `TestCommittedDrawings` |
| The draw tool's check fails when a test named in a proof row no longer exists. | `docs/architecture/draw/proof.go:checkProofs` |
| No test checks the conditions table on this page. | believed |
| Blessed, Baned and Poisoned are named lists of parts; Raging is a recipe for the machine. | `conditions/blessed.go:blessedDescriptor`; `baned.go:banedDescriptor`; `poisoned.go:poisonedDescriptor`; `raging_definition.go:ragingDescriptor`, `ragingRecipe` |
| Thirty-seven entries are written by hand; all but Martial Arts and Nimble Escape subscribe in their own `Apply`. | `conditions/registry.go:descriptors` (42 entries, less the four built from parts and the generic linked entry); each type's `Apply`; `martial_arts.go:MartialArtsCondition.Apply`; `trait_nimble_escape.go:nimbleEscapeCondition.Apply` |
| The part kinds attach to five of the twelve chains. | `effects/attach.go:attachDamage`, `attachResistance`, `attachSaveAdvantage`, `attachCheckAdvantage`; `effects/attack_advantage.go:attachAttackAdvantage` |
| A part's guard can read four of the fourteen action facts. | `effects/vocabulary.go:machineVocabulary`, `FactMelee`, `FactWeaponPool`, `FactAbility`, `FactOpportunity`; `contributions/frame.go:ActionFacts` |

</details>

## Three ways a condition is written

![The registry's entry decides how a condition is written: by hand as its own Go type, as a fixed list of parts, or as its own machine recipe; each way saves in a different shape.](../drawings/three-ways-a-condition-is-written.svg)

**Key.** Solid lines leave a field that holds or names the shape at the other end: gold for a list of parts, violet for a recipe. The teal dashed line leaves the entry's `load` row and names the type that row loads. Slate dashed lines are labeled relationships: what a type writes when it is saved, and what a saved list must equal. A dashed box is a note. The descriptor is the registry's **entry**; its `display` is the name and the sentence a player sees.

1. A hand-written type writes and reads its own saved shape, such as `DodgingConditionData`. The other two ways save in shapes the package shares.
2. Only a list of parts says its own sentence, built from its parts. A hand-written type and a recipe show the `Detail` written beside their entry.
3. Raging's recipe names its endings `combat_ended`, `rest`, `unconscious` and others. Hand-written types write `combat ended` with a space, and concentration writes `combat_end`.
4. A shared shape is checked when it loads: a saved list whose parts differ from the entry's fixed list is refused, and a recipe save with no runtime, or a runtime its states do not allow, is refused.

The way is chosen by the entry's fields. An entry with a `composition` is a recipe; one that is `linked` and carries `linkedParts` is a list of parts; the one `linked` entry with no parts is the generic carrier every site status lands as. Every other entry names a Go type through its `load`, and that type does all of its own work.

A saved condition is read back through its entry's `load`; a condition made from a ref goes through its entry's `create`, and an entry with no `create` cannot be made from a ref. A named list of parts is only ever a receiver's record: its parts change the receiver, and it links to a separate record, its keeper's, that carries the giving's endings.

<details><summary>Proof: 18 claims</summary>

| Claim | Proof |
|---|---|
| The registry is one list of descriptors keyed by ref; every read by ref goes through `lookup`, and the list readers range the keyed map. | `conditions/registry.go:descriptors`, `registry`, `lookup`, `RegisteredRefs`, `bearingRefs`, `StatusNames`; `TestNewRegistryRefusesAMalformedList` |
| An entry with a composition is a recipe; only Raging has one. | `conditions/composed_data.go:composedDescriptor`; `raging_definition.go:ragingDescriptor` |
| Blessed, Baned and Poisoned are linked entries with fixed parts. | `conditions/named_linked.go:namedLinkedDescriptor`; `blessed.go`, `baned.go`, `poisoned.go` |
| The linked entry with no parts is the generic carrier a site status lands as. | `conditions/linked_condition.go:linkedDescriptor`; `conditions/registry.go:StatusNames` |
| Every other entry names its type through `load`, built by `loaderOf`. | `conditions/descriptor.go:loaderOf`; `dodging.go:dodgingDescriptor` |
| DodgingCondition keeps its member, its bus and its subscription ids. | `conditions/dodging.go:DodgingCondition` |
| DodgingCondition subscribes to two chains and two topics, and unsubscribes its kept ids in `Remove`. | `conditions/dodging.go:DodgingCondition.Apply`, `Remove`; `(*DodgingConditionTestSuite).TestApply`; `(*DodgingConditionTestSuite).TestRemove` |
| Dodging ends at its holder's turn start and at a rest. | `conditions/dodging.go:onTurnStart`; `(*DodgingConditionTestSuite).TestTurnStartRemoval`; `TestLongRestRegistryBehavior` |
| Dodging answers for attacks against its holder through its entry's `heldRule`. | `conditions/dodging.go:dodgingDescriptor`, `onAttackChain`; `target_held.go:newDodgingHeldRule` |
| A hand-written type saves its own data shape through `ToJSON` and `loadJSON`. | `conditions/dodging.go:DodgingConditionData`, `ToJSON`, `loadJSON`; `(*DodgingConditionTestSuite).TestToJSON` |
| A list of parts saves as `LinkedConditionData`, whose bindings carry the parts. | `conditions/linked_data.go:LinkedConditionData`, `LinkedBindings` |
| A saved list whose parts differ from the entry's fixed list is refused on load. | `conditions/named_linked.go:namedLinkedDescriptor` (load), `sameLinkedParts`; `(*linkedDataSuite).TestNamedBlessAndBaneCreateOnlyCurrentLinkedData` |
| A condition made from a ref goes through its entry's `create`; a saved one through `load`; an entry with no `create` is refused. | `conditions/factory.go:CreateFromRef`; `conditions/loader.go:LoadJSON`; `conditions/descriptor.go:descriptor` (`create`, `load`); `TestATypeWithNoCreateIsNotCreatable` |
| A named list of parts is created and loaded only as a receiver's record, linked to a keeper's record that is not itself. | `conditions/named_linked.go:namedLinkedDescriptor` (create and load require `LinkedRecipient`); `conditions/linked_data.go:validateLinkedData`; `(*linkedDataSuite).TestNamedBlessAndBaneCreateOnlyCurrentLinkedData` |
| A recipe binds to a `boundComposition` that holds a machine `Recipe`, and saves as `ComposedData` with a runtime. | `conditions/composed_data.go:compositionDefinition`, `boundComposition`, `ComposedData`; `raging_definition.go:bindRaging` |
| A recipe save with no runtime, a changed bag or a state its recipe does not allow is refused. | `(*composedRagingSuite).TestStrictRestorePreservesProgressAndRefusesOldOrIncompleteState`; `conditions/composed_data.go:validateRestoredRuntime` |
| Only a linked record's description is built from its parts; other conditions return their entry's display. | `conditions/linked_info.go:DescribeCondition`, `LinkedCondition.sayParts` |
| Raging's endings are `unconscious`, `rest`, `combat_ended`, `no_combat_activity`, `duration_expired` and `clock_reset`; hand-written types write `combat ended`; concentration writes `combat_end`. | `conditions/raging_definition.go:ragingRecipe`; `shillelagh.go`, `inspired.go`, `true_strike.go` (their `end` calls); `conditions/end_reasons.go:ConcentrationEndedCombatEnd` |

</details>

## Where a condition hooks in

![The rulebook declares twelve chains a condition can add to and five stages to add at; the part kinds reach five of the chains, and hand-written conditions subscribe to chains and topics themselves.](../drawings/where-a-condition-hooks-in.svg)

**Key.** Gold dashed lines show which chain a part kind attaches to. A **stage** is the point in a chain's staged list where a step runs, from base to final; the subscribers to `PostAttackRollChain` add no step and only look. Each chain row says the stage the part kinds use and how many hand-written entries subscribe to it; the topic rows count the hand-written entries that wait for each topic. All four boxes are notes: the chains are variables, the stage constants are typed by `chain.Stage` from another package, and the part kinds are typed by a name declared in `mechanics/effects`, so the draw tool cannot read any of them as a constants box.

1. No part kind attaches to these six chains. No condition of any way subscribes to `PostHitChain`.
2. The same kind of change is added at two stages. A part adds attack advantage at features. Among hand-written conditions, Reckless Attack on its holder's own attack, Pack Tactics and Protection add attack advantage or disadvantage at features; the shared helper for held rules and own-attack modes, Helped, True Strike and Vicious Mockery add it at conditions. On damage, Brutal Critical, Dueling, Great Weapon Fighting, Two-Weapon Fighting and Sneak Attack add at features and Divine Favor at conditions; on Armor Class, Defense and Unarmored Defense add at features and Shield of Faith at conditions.
3. The comment on `PostAttackRollChain` says a Shield spell condition subscribes to it; no registered entry is one. No part kind attaches to it and no hand-written condition subscribes to it. The part machine's `attack_attempt` beat waits on it, and Raging's recipe and the `combat_activity` part kind use that beat.

A part is given what a hand-written condition does for itself. A part's kind subscribes it, checks that the event is about its holder, and hands back a detach to unsubscribe it; an ending is a part of its own. A hand-written condition subscribes in `Apply` and keeps each subscription id, unsubscribes them in `Remove`, checks the holder in each handler, chooses its own stage, and publishes its own removal with its own reason. Twenty of the thirty-seven end at a rest: sixteen through the shared helper `subscribeRemoveOnRest` and four by subscribing to `RestTopic` themselves. The helper has a switch, `LongRestOnly`, to end only on a long rest; no condition sets it.

`roll_modifier`, the kind Blessed and Baned use, attaches to no chain: the sheet's roll asks the held conditions for their dice. `end_on_save` and `concentration` wait for topics, not chains.

<details><summary>Proof: 24 claims</summary>

| Claim | Proof |
|---|---|
| The rulebook declares twelve chained topics. | `events/events.go:PostAttackRollChain`, `AttackChain`, `DamageChain`, `IncomingDamageChain`, `SavingThrowChain`, `MovementChain`, `AbilityCheckChain`; `events/offer.go:PostRollOfferChain`, `PostCheckRollOfferChain`, `PostSaveRollOfferChain`; `events/post_hit.go:PostHitChain`; `combat/ac.go:ACChain` |
| The five stages are base, features, conditions, equipment and final, in that order. | `combat/stages.go:StageBase`, `StageFeatures`, `StageConditions`, `StageEquipment`, `StageFinal`, `ModifierStages` |
| The stage constants are typed `chain.Stage`, declared in `core/chain`. | `core/chain/types.go:Stage`; `combat/stages.go` |
| The part kinds are registered once in `kindTable`, nineteen entries. | `effects/kinds.go:kindTable` |
| Advantage and disadvantage parts attach to the attack chain at features, and to the save and check chains at conditions. | `effects/attack_advantage.go:attachAttackAdvantage`; `effects/attach.go:attachSaveAdvantage`, `attachCheckAdvantage` |
| A damage bonus part attaches to the damage chain at features; a resistance part to the incoming damage chain at final. | `effects/attach.go:attachDamage`, `attachResistance` |
| `roll_modifier` attaches to no chain; the sheet asks held conditions for their dice. | `effects/roll_modifier.go:KindRollModifier`; `character/character.go:Character.DescribeRollContributions`; `conditions/roll_selection.go` |
| `end_on_save` and `concentration` subscribe to topics. | `effects/end_on_save_part.go:attachEndOnSave`; `effects/concentration_part.go:attachConcentration` |
| No part kind attaches to the AC, movement, three offer, post-attack-roll or post-hit chains. | `effects/kinds.go:kindTable`; the attach functions in `effects/attach.go`, `attack_advantage.go`, `end_on_save_part.go`, `concentration_part.go` |
| No hand-written condition subscribes to `PostHitChain` or `PostAttackRollChain`; no condition of any way subscribes to `PostHitChain`, whose only subscriber is Wrath of the Storm. | the `Apply` of each entry in `conditions/registry.go:descriptors`; `features/wrath_of_the_storm.go` (its `PostHitChain` subscription) |
| The `attack_attempt` beat subscribes to `PostAttackRollChain`; Raging's recipe and the `combat_activity` kind use it. | `effects/vocabulary.go:machineVocabulary` (`BeatAttackAttempt`); `conditions/raging_definition.go:ragingRecipe` (trackers); `effects/activity_part.go` (trackers) |
| The `PostAttackRollChain` comment names a Shield spell condition as its subscriber; its only subscriber besides resolution's publisher is the `attack_attempt` beat. | `events/events.go:PostAttackRollChain` (comment); `effects/vocabulary.go:machineVocabulary` (`BeatAttackAttempt`) |
| Reckless Attack (own attack), Pack Tactics and Protection add attack advantage or disadvantage at `StageFeatures`. | `conditions/reckless_attack.go:179`; `trait_pack_tactics.go:153`; `fighting_style_protection.go:239` |
| The held-rule and own-attack helper, Helped, True Strike and Vicious Mockery add attack advantage or disadvantage at `StageConditions`; Reckless Attack's against-holder branch goes through the helper. | `conditions/target_held.go:454` (`applyAttackMode`); `helped.go:197`; `true_strike.go:240`; `vicious_mockery.go:230`; `reckless_attack.go:188` |
| Brutal Critical, Dueling, Great Weapon Fighting, Two-Weapon Fighting and Sneak Attack add damage at `StageFeatures`; Divine Favor at `StageConditions`. | `conditions/brutal_critical.go:305`; `fighting_style_dueling.go:157`; `fighting_style_great_weapon_fighting.go:227`; `fighting_style_two_weapon_fighting.go:158`; `sneak_attack.go:277`; `divine_favor.go:282` |
| Defense and Unarmored Defense change Armor Class at `StageFeatures`; Shield of Faith at `StageConditions`. | `conditions/fighting_style_defense.go:142`; `unarmored_defense.go:224`; `shield_of_faith.go:194` |
| The hand-written subscriber counts per chain are 13, 1, 0, 6, 3, 3, 2, 2, 2, 1, 0 and 0, in the drawing's order. | the `Apply` of each entry in `conditions/registry.go:descriptors`; the conditions table below |
| The hand-written topic counts are 3, 8, 8, 5 plus 16, 3 and 1, in the drawing's order. | the `Apply` of each entry in `conditions/registry.go:descriptors`; `conditions/rest.go:subscribeRemoveOnRest` |
| A part's attach checks the holder and returns a detach that unsubscribes it. | `effects/attach.go:attachDamage`, `detachSubscription` |
| A hand-written condition subscribes in `Apply`, keeps its ids, and unsubscribes in `Remove`; Martial Arts and Nimble Escape subscribe to nothing. | `conditions/dodging.go:DodgingCondition.Apply`, `Remove`; `martial_arts.go:MartialArtsCondition.Apply`; `trait_nimble_escape.go:nimbleEscapeCondition.Apply` |
| A hand-written condition publishes its own removal with its own reason. | `conditions/dodging.go:onTurnStart`; `conditions/rest.go:subscribeRemoveOnRest` |
| Sixteen entries end at a rest through `subscribeRemoveOnRest`, four through their own `RestTopic` subscription; Sneak Attack's own rest subscription clears a spent use on a long rest only and does not end it. | `conditions/rest.go:subscribeRemoveOnRest`; `shillelagh.go`, `inspired.go`, `sanctuary_immune.go`, `guiding_bolt.go` (`Apply`); `sneak_attack.go:onRest`; `TestLongRestRegistryBehavior` |
| A short rest ends each entry whose long-rest removal gives the reason `rest`, and leaves every other entry held. | `TestShortRestRegistryBehavior` |
| The rest helper has a `LongRestOnly` switch and no condition sets it. | `conditions/rest.go:subscribeRemoveOnRestInput`, `subscribeRemoveOnRest`; every `subscribeRemoveOnRest` call in `conditions/` |

</details>

## What a roll carries, and what a part can read

![A roll carries one contributions.Frame; a part's When reads four of its action facts through the rulebook's vocabulary, and hand-written rules read most of the others directly.](../drawings/what-a-roll-carries.svg)

**Key.** Slate lines leave a field that holds the shape at the other end. Gold dashed lines show an action fact the rulebook's **vocabulary**, its list of named facts a part's guard can test, reads for a part. A `Fact` is a value that is either known or unknown.

1. These nine action facts are carried and not offered to a part's guard. The note on the right names the hand-written rules that read each.
2. The three facts between two members are not offered to a part's guard either.
3. No class-level fact is offered to a guard. A part's amount can read class levels (`ByClassLevel`, as Raging's does), and hand-written rules read them directly.

`Roll`, `Target` and `Held` are not offered to a guard, but a kind's own code reads them: a part names the roll it changes in its parameters, and a part on attacks against its holder checks the target and what the target holds.

<details><summary>Proof: 14 claims</summary>

| Claim | Proof |
|---|---|
| A frame carries the actor, its class levels, the target, the action's facts, the pairs' facts and what members hold. | `contributions/frame.go:Frame` |
| `ActionFacts` has fourteen facts. | `contributions/frame.go:ActionFacts` |
| `PairFacts` carries a distance, a stance and a sighting for one pair of members. | `contributions/frame.go:PairFacts` |
| The vocabulary offers four action facts: ability, melee, weapon pool and opportunity. | `effects/vocabulary.go:machineVocabulary`, `FactAbility`, `FactMelee`, `FactWeaponPool`, `FactOpportunity`; `TestRulebookEffectVocabulary` |
| The vocabulary's other facts are about givings, lapses and an application's members, not the roll. | `effects/vocabulary.go:machineVocabulary` |
| An attack advantage part's guard may name the four action facts; a save or check part's guard only the ability; a damage part's guard ability, melee and weapon pool. | `effects/attack_advantage.go:advantageFacts`; `effects/payload_parts.go:damagePartOutput`, `advantagePartOutput` |
| Hand-written attack rules read `Roll` through `attackRollRule` and `isAttackRoll`. | `conditions/attack_roll_rule.go:attackRollRule.AssessAction`; `conditions/weapon_effect_rules.go:isAttackRoll` and its callers; `target_held.go:heldRule.AssessAction` |
| Sneak Attack reads advantage, finesse, ranged weapon, distance, stance and class levels. | `conditions/sneak_attack.go` (its rule) |
| Two-Weapon Fighting reads the off-hand attack and the ability modifier. | `conditions/weapon_effect_rules.go:twoWeaponFightingRule.AssessAction` |
| Dueling and Great Weapon Fighting read the weapon, its grip and whether it is ranged; Dueling reads the other hand. | `conditions/weapon_effect_rules.go:duelingRule.AssessAction`, `greatWeaponFightingRule.AssessAction`, `frameMeleeWeapon`, `frameWeaponID` |
| Shillelagh reads the weapon and its slot; Martial Arts reads the weapon and class levels; Archery reads whether the weapon is ranged. | `conditions/weapon_effect_rules.go:ShillelaghCondition.AssessAction`, `MartialArtsCondition.AssessAction`; `fighting_style_archery.go` |
| Prone's held rule, Protection and Pack Tactics read distance; Pack Tactics reads stance; Faerie Fire's held rule reads sight; Brutal Critical reads class levels. | `conditions/target_held.go:newProneHeldRule`, `newFaerieFireHeldRule`; `fighting_style_protection.go`; `trait_pack_tactics.go`; `brutal_critical.go`; `action_effects.go:actorClassLevel` |
| A part's class-level amount reads the actor's class levels from the frame. | `effects/amounts.go:classAmount`; `conditions/raging_definition.go:bindRaging` |
| A part names its roll in its parameters, and an against-holder attack part checks the target and what it holds. | `effects/attack_advantage.go:attachAttackAdvantage`, `validateApplyingDetail`; `conditions/poisoned.go:poisonedParts` |

</details>

## Every condition, and how it is written

Each row is read from its file: the entry, the `Apply` that subscribes, and the handlers that end it. **Hooks** lists what the condition subscribes to, chains first; a list of parts and a recipe hook through their kinds and beats. **Ends by itself** lists the reasons it publishes when it removes itself; "none" means only whoever gave it removes it. Every entry's rest outcome is pinned by one test table, cited below.

<!-- check-proof -->
| Entry | File | Way | Hooks | Ends by itself |
|---|---|---|---|---|
| `shillelaghDescriptor` | `shillelagh.go` | by hand | `TurnEndTopic`, `CombatEndTopic`, `RestTopic`; an attack override | `expired`, `combat ended`, `rest` |
| `ragingDescriptor` | `raging_definition.go` | its own recipe | `DamageChain`, `IncomingDamageChain`, `SavingThrowChain`, `AbilityCheckChain`; beats on `TurnEndTopic`, `DamageTakenTopic`, `RestTopic`, `CombatEndTopic`, `PostAttackRollChain` | `unconscious`, `rest`, `combat_ended`, `no_combat_activity`, `duration_expired`, `clock_reset` |
| `brutalCriticalDescriptor` | `brutal_critical.go` | by hand | `DamageChain` | none |
| `unarmoredDefenseDescriptor` | `unarmored_defense.go` | by hand | `ACChain` | none |
| `fightingStyleArcheryDescriptor` | `fighting_style_archery.go` | by hand | `AttackChain` | none |
| `fightingStyleDefenseDescriptor` | `fighting_style_defense.go` | by hand | `ACChain` | none |
| `fightingStyleDuelingDescriptor` | `fighting_style_dueling.go` | by hand | `DamageChain` | none |
| `fightingStyleGreatWeaponFightingDescriptor` | `fighting_style_great_weapon_fighting.go` | by hand | `DamageChain` | none |
| `fightingStyleProtectionDescriptor` | `fighting_style_protection.go` | by hand | `AttackChain` | none |
| `fightingStyleTwoWeaponFightingDescriptor` | `fighting_style_two_weapon_fighting.go` | by hand | `DamageChain` | none |
| `improvedCriticalDescriptor` | `improved_critical.go` | by hand | `AttackChain` | none |
| `recklessAttackDescriptor` | `reckless_attack.go` | by hand | `AttackChain`, `TurnStartTopic`, rest helper | `turn_start`, `rest` |
| `martialArtsDescriptor` | `martial_arts.go` | by hand | nothing; an attack override | none |
| `sneakAttackDescriptor` | `sneak_attack.go` | by hand | `DamageChain`, `TurnEndTopic`, `RestTopic` | none; a turn end or a long rest clears a spent once-a-turn use |
| `disengagingDescriptor` | `disengaging.go` | by hand | `MovementChain`, `TurnEndTopic`, rest helper | `turn_end`, `rest` |
| `dodgingDescriptor` | `dodging.go` | by hand | `AttackChain`, `SavingThrowChain`, `TurnStartTopic`, rest helper | `turn_start`, `rest` |
| `proneDescriptor` | `prone.go` | by hand | `AttackChain`, rest helper | `rest` |
| `hiddenDescriptor` | `hidden.go` | by hand | `AttackChain`, rest helper | `attacked`, `rest` |
| `inspiredDescriptor` | `inspired.go` | by hand | `PostRollOfferChain`, `PostCheckRollOfferChain`, `OfferTakenTopic`, `CombatEndTopic`, `RestTopic` | `spent`, `combat ended`, `rest` |
| `helpedDescriptor` | `helped.go` | by hand | `AttackChain`, `TurnStartTopic`, rest helper | `consumed`, `turn_start`, `rest` |
| `opportunityAttackDescriptor` | `opportunity_attack.go` | by hand | `MovementChain` | none |
| `trueStrikeDescriptor` | `true_strike.go` | by hand | `AttackChain`, `CombatEndTopic`, rest helper | `consumed`, `combat ended`, `rest` |
| `bladeWardDescriptor` | `blade_ward.go` | by hand | `IncomingDamageChain`, `TurnEndTopic`, `CombatEndTopic`, rest helper | `expired`, `combat ended`, `rest` |
| `viciousMockeryDescriptor` | `vicious_mockery.go` | by hand | `AttackChain`, `TurnEndTopic`, `CombatEndTopic`, rest helper | `consumed`, `expired`, `combat ended`, `rest` |
| `commandedDescriptor` | `commanded.go` | by hand | `TurnEndTopic`, `CombatEndTopic`, rest helper | `expired`, `combat ended`, `rest` |
| `linkedDescriptor` | `linked_condition.go` | authored records | whatever its parts declare | whatever its parts declare |
| `blessedDescriptor` | `blessed.go` | a list of parts | `roll_modifier` (no chain); a rest beat on `RestTopic` | `rest` |
| `banedDescriptor` | `baned.go` | a list of parts | `roll_modifier` (no chain); a rest beat on `RestTopic` | `rest` |
| `poisonedDescriptor` | `poisoned.go` | a list of parts | `AttackChain`, `AbilityCheckChain`; giving beats on `ConditionAppliedTopic`, `ConditionGivenTopic` | `given_antidote` |
| `divineFavorDescriptor` | `divine_favor.go` | by hand | `DamageChain`, rest helper | `rest` |
| `faerieFireDescriptor` | `faerie_fire.go` | by hand | `AttackChain`, rest helper | `rest` |
| `shieldOfFaithDescriptor` | `shield_of_faith.go` | by hand | `ACChain`, rest helper | `rest` |
| `guidedDescriptor` | `guided.go` | by hand | `PostCheckRollOfferChain`, `OfferTakenTopic`, rest helper | `spent`, `rest` |
| `resistanceDescriptor` | `resistance.go` | by hand | `PostSaveRollOfferChain`, `OfferTakenTopic`, rest helper | `spent`, `rest` |
| `sanctuaryDescriptor` | `sanctuary.go` | by hand | rest helper only | `rest` |
| `sanctuaryImmuneDescriptor` | `sanctuary_immune.go` | by hand | `TurnEndTopic`, `CombatEndTopic`, `RestTopic` | `expired`, `combat ended`, `rest` |
| `guidingBoltDescriptor` | `guiding_bolt.go` | by hand | `AttackChain`, `PostRollOfferChain`, `TurnEndTopic`, `CombatEndTopic`, `RestTopic` | `consumed`, `expired`, `combat ended`, `rest` |
| `immunityDescriptor` | `trait_immunity.go` | by hand | `IncomingDamageChain` | none |
| `vulnerabilityDescriptor` | `trait_vulnerability.go` | by hand | `IncomingDamageChain` | none |
| `packTacticsDescriptor` | `trait_pack_tactics.go` | by hand | `AttackChain` | none |
| `undeadFortitudeDescriptor` | `trait_undead_fortitude.go` | by hand | `DamageReceivedTopic` | none |
| `nimbleEscapeDescriptor` | `trait_nimble_escape.go` | by hand | nothing | none |
| **42 rows** | `registry.go:descriptors` | 37 by hand, 3 lists of parts, 1 recipe, 1 authored records | | the case list in `TestLongRestRegistryIsExhaustive` equals `RegisteredRefs`, and `TestRegisteredRefsAreSortedAndEveryDescriptorIsListed` lists every entry once |

"Rest helper" is `subscribeRemoveOnRest`, which ends the condition on any rest of its holder. Divine Favor, Faerie Fire, Shield of Faith and Sanctuary say in their comments that their caster's concentration ends them from outside. Undead Fortitude rolls its saving throw when `DamageReceivedTopic` reports damage to its holder and discards the result; no code in `rulebooks/` outside tests publishes that topic.

<details><summary>Proof: 7 claims</summary>

| Claim | Proof |
|---|---|
| The registry has 42 entries, each with a distinct ref. | `conditions/registry.go:descriptors`; `TestRegisteredRefsAreSortedAndEveryDescriptorIsListed`; `TestNewRegistryRefusesAMalformedList` |
| The rest outcome of every registered entry is pinned in one test table. | `TestLongRestRegistryIsExhaustive`; `TestLongRestRegistryBehavior` |
| Shillelagh and Martial Arts make an offer at attack assembly through their entry's `attackOverride`. | `conditions/shillelagh.go:shillelaghDescriptor`; `martial_arts.go:martialArtsDescriptor`; `TestWeaponAttackOverrideAsksTheEntry` |
| Divine Favor, Faerie Fire, Shield of Faith and Sanctuary say concentration ends them from outside. | `conditions/divine_favor.go:DivineFavorCondition`, `faerie_fire.go:FaerieFireCondition`, `shield_of_faith.go:ShieldOfFaithCondition`, `sanctuary.go:SanctuaryCondition` (their comments) |
| Undead Fortitude rolls its save on `DamageReceivedTopic` and discards the result. | `conditions/trait_undead_fortitude.go:onDamageReceived` |
| No code in `rulebooks/` outside tests publishes `DamageReceivedTopic`; its only other subscriber is the monster sheet. | `events/events.go:DamageReceivedTopic`; `monster/load.go` (its subscription); a search of `rulebooks/` for the topic |
| Five hand-written conditions take a dice roller at attach: Brutal Critical, Divine Favor, Great Weapon Fighting, Sneak Attack and Undead Fortitude. | `conditions/roller_binding.go:RollerBinder`; the `BindRoller` methods in `brutal_critical.go`, `divine_favor.go`, `fighting_style_great_weapon_fighting.go`, `sneak_attack.go`, `trait_undead_fortitude.go` |

</details>

## Not yet on this page

- How a condition is told to the player before a roll and applied at it.
- How a spell names the condition it gives.
- A condition as data: the wished files.

## Further reading

- [Statuses and effects](rulebook-dnd5e-status-effects.md)
- [Rulebook effects and parts](../../../rulebooks/dnd5e/effects/README.md)
- [The D&D 5e rulebook module](rulebook-dnd5e.md)
- [The conditions-as-built story](https://github.com/KirkDiggler/rpg-project/issues/1859)
