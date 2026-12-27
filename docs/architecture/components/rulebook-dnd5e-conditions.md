---
name: rulebooks/dnd5e conditions
description: How a condition is written, where it hooks into the rulebook's rolls, what a roll carries, how it is told and applied, how a spell gives it, a condition as data, and every condition in the registry
updated: 2026-12-17
confidence: five drawings read their boxes from Go declarations and the hooks drawing is notes only; behavior is cited in the proof tables
---

# Conditions

**Paths:** `rulebooks/dnd5e/conditions/`, with the part kinds in `rulebooks/dnd5e/effects/`, the chains in `rulebooks/dnd5e/events/` and `rulebooks/dnd5e/combat/`, and the roll's facts in `rulebooks/dnd5e/contributions/`.

A **condition** is anything a creature's sheet holds that changes its rolls or its turn: Dodging, Blessed, a fighting style, a monster trait. The package keeps one **registry**, a list with one entry per condition type, and every read of a condition goes through it.

A few words recur. A **part** is one piece of behavior, such as disadvantage on attack rolls or an ending at a rest. A **site status** is a status an author writes in a site's content; it compiles to parts and lands on a sheet as an **authored record**. A **state machine** runs a **recipe**: its named states, and the moves between them when a **beat**, a named event such as a rest or a turn end, arrives. A **chain** is a topic the rulebook publishes with a staged list that each subscriber may add a step to, for a roll, a value such as Armor Class, or a step of movement. A part's **guard** is its `When`: a test on a roll's facts that decides whether the part applies. A **giving** is one condition given once: it leaves a **keeper's record**, which carries what ends the giving, on one member, and a **receiver's record**, which carries what it changes, on each member it is given to.

## What this is for

KirkDiggler, 17 December 2026:

> We have been creating architecture docs for future us to benefit from. The rough edges you see could be better if we understood the architecture better.

- **Holds:** Five of the six drawings read their boxes from the code's own declarations, so the draw tool fails when a drawn field changes; the hooks drawing is notes only, and the tool checks only that its committed picture matches its Go source. The tool's check also fails when a cited test is gone.
- **Falls short:** The drawings show shapes; what each hand-written condition does is read from its own file, and the conditions table and the spells table are checked by hand, not by a test.

> our want is to be able to have most classes effects level 1-3 implemented. We made the conditions so we can learn the basics. What we have now is the first iteration ... I suspect we implemented some things that could use another revision to smooth them out. Through the examples I am hoping to flesh out a good, flexible, composable, extensible package.

- **Holds:** Five entries are built from parts rather than by hand: Blessed, Baned, Poisoned and Dodging are lists of the same parts a site's status uses, and Raging is a recipe for the same state machine those parts run on. Dodging was hand-written; it was rebuilt from parts only after what the hand-written one did was printed as a judge, and it answers that judge word for word.
- **Falls short:** Thirty-six entries are written by hand as their own Go types, and thirty-four of them subscribe themselves to what they change. The part kinds attach to five of the rulebook's twelve chains, and a part's guard can read four of the fourteen facts a roll carries about its action.

<details><summary>Proof: 9 claims</summary>

| Claim | Proof |
|---|---|
| Five drawings draw type or constants boxes, whose rows the tool reads from the declarations; the hooks drawing has only note boxes. | `docs/architecture/draw/three_ways_a_condition_is_written.go`, `what_a_roll_carries.go`, `told_before_and_applied_at_the_roll.go`, `a_spell_names_what_it_gives.go`, `a_condition_as_data.go` (their `typeRef` boxes); `where_a_condition_hooks_in.go` (four `noteBox`es); `docs/architecture/draw/figure.go:box.resolve` |
| A drawn field that no longer exists, or a committed drawing that differs from its Go source, fails the module's test. | `docs/architecture/draw/source.go:typeRef.lookup`; `TestCommittedDrawings` |
| The draw tool's check fails when a test named in a proof row no longer exists. | `docs/architecture/draw/proof.go:checkProofs` |
| No test checks the conditions table or the spells table on this page. | believed |
| Blessed, Baned, Poisoned and Dodging are named lists of parts; Raging is a recipe for the machine. | `conditions/blessed.go:blessedDescriptor`; `baned.go:banedDescriptor`; `poisoned.go:poisonedDescriptor`; `dodging.go:dodgingDescriptor`; `raging_definition.go:ragingDescriptor`, `ragingRecipe` |
| The rebuilt Dodging answers every step of the judge, the hand-written Dodging's printed answers, word for word. | `conditions/testdata/wished/dodging_judge.txt`; `TestTheRebuiltDodgingAnswersAsTheJudge` |
| Thirty-six entries are written by hand; all but Martial Arts and Nimble Escape subscribe in their own `Apply`. | `conditions/registry.go:descriptors` (42 entries, less the five built from parts and the generic linked entry); each type's `Apply`; `martial_arts.go:MartialArtsCondition.Apply`; `trait_nimble_escape.go:nimbleEscapeCondition.Apply` |
| The part kinds attach to five of the twelve chains. | `effects/attach.go:attachDamage`, `attachResistance`, `attachSaveAdvantage`, `attachCheckAdvantage`; `effects/attack_advantage.go:attachAttackAdvantage` |
| A part's guard can read four of the fourteen action facts. | `effects/vocabulary.go:machineVocabulary`, `FactMelee`, `FactWeaponPool`, `FactAbility`, `FactOpportunity`; `contributions/frame.go:ActionFacts` |

</details>

## Three ways a condition is written

![The registry's entry decides how a condition is written: by hand as its own Go type, as a fixed list of parts, or as its own machine recipe; each way saves in a different shape.](../drawings/three-ways-a-condition-is-written.svg)

**Key.** Solid lines leave a field that holds or names the shape at the other end: gold for a list of parts, violet for a recipe. The teal dashed line leaves the entry's `load` row and names the type that row loads. Slate dashed lines are labeled relationships: what a type writes when it is saved, and what a saved list must equal. A dashed box is a note. The descriptor is the registry's **entry**; its `display` is the name and the sentence a player sees.

1. A hand-written type writes and reads its own saved shape, such as `RecklessAttackData`. The other two ways save in shapes the package shares.
2. Only a list of parts says its own sentence, built from its parts. A hand-written type and a recipe show the `Detail` written beside their entry.
3. Raging's recipe names its endings `combat_ended`, `rest`, `unconscious` and others. Hand-written types write `combat ended` with a space, and concentration writes `combat_end`.
4. A shared shape is checked when it loads: a saved list whose parts differ from the entry's fixed list is refused, and a recipe save with no runtime, or a runtime its states do not allow, is refused.

The way is chosen by the entry's fields. An entry with a `composition` is a recipe; one that is `linked` and carries `linkedParts` is a list of parts; the one `linked` entry with no parts is the generic carrier every site status lands as. Every other entry names a Go type through its `load`, and that type does all of its own work.

A saved condition is read back through its entry's `load`; a condition made from a ref goes through its entry's `create`, and an entry with no `create` cannot be made from a ref. A named list of parts is written one of two ways. By default it is a receiver's record: its parts change the receiver, and it links to a separate record, its keeper's, that carries the giving's endings. An entry may instead opt in to be kept by its own record: one record on its holder, with no owner, no members and no keeper's record beside it, whose parts end only themselves or that record. Dodging is the one registered entry that opts in.

<details><summary>Proof: 19 claims</summary>

| Claim | Proof |
|---|---|
| The registry is one list of descriptors keyed by ref; every read by ref goes through `lookup`, and the list readers range the keyed map. | `conditions/registry.go:descriptors`, `registry`, `lookup`, `RegisteredRefs`, `bearingRefs`, `StatusNames`; `TestNewRegistryRefusesAMalformedList` |
| An entry with a composition is a recipe; only Raging has one. | `conditions/composed_data.go:composedDescriptor`; `raging_definition.go:ragingDescriptor` |
| Blessed, Baned, Poisoned and Dodging are linked entries with fixed parts. | `conditions/named_linked.go:namedLinkedDescriptor`, `selfKeptNamedDescriptor`; `blessed.go`, `baned.go`, `poisoned.go`, `dodging.go` |
| The linked entry with no parts is the generic carrier a site status lands as. | `conditions/linked_condition.go:linkedDescriptor`; `conditions/registry.go:StatusNames` |
| Every other entry names its type through `load`, built by `loaderOf`. | `conditions/descriptor.go:loaderOf`; `reckless_attack.go:recklessAttackDescriptor` |
| RecklessAttackCondition keeps its member, its subscription ids and its bus. | `conditions/reckless_attack.go:RecklessAttackCondition` |
| RecklessAttackCondition subscribes to one chain and two topics, and unsubscribes its kept ids in `Remove`. | `conditions/reckless_attack.go:RecklessAttackCondition.Apply`, `Remove`; `(*RecklessAttackTestSuite).TestApply`; `(*RecklessAttackTestSuite).TestRemove` |
| Reckless Attack ends at its holder's turn start and at a rest. | `conditions/reckless_attack.go:onTurnStart`; `conditions/rest.go:subscribeRemoveOnRest`; `TestLongRestRegistryBehavior` |
| Reckless Attack answers for its holder's own attack and for attacks against its holder, the latter through its entry's `heldRule`. | `conditions/reckless_attack.go:recklessAttackDescriptor`, `onAttackChain`; `target_held.go:newRecklessHeldRule` |
| A hand-written type saves its own data shape through `ToJSON` and `loadJSON`. | `conditions/reckless_attack.go:RecklessAttackData`, `ToJSON`, `loadJSON`; `(*RecklessAttackTestSuite).TestToJSON` |
| A list of parts saves as `LinkedConditionData`, whose bindings carry the parts. | `conditions/linked_data.go:LinkedConditionData`, `LinkedBindings` |
| A saved list whose parts differ from the entry's fixed list is refused on load. | `conditions/named_linked.go:namedLinkedDescriptor` (load), `sameLinkedParts`; `(*linkedDataSuite).TestNamedBlessAndBaneCreateOnlyCurrentLinkedData` |
| A condition made from a ref goes through its entry's `create`; a saved one through `load`; an entry with no `create` is refused. | `conditions/factory.go:CreateFromRef`; `conditions/loader.go:LoadJSON`; `conditions/descriptor.go:descriptor` (`create`, `load`); `TestATypeWithNoCreateIsNotCreatable` |
| By default a named list of parts is created and loaded only as a receiver's record, linked to a keeper's record that is not itself. | `conditions/named_linked.go:namedLinkedDescriptor` (create and load require `LinkedRecipient`); `conditions/linked_data.go:validateLinkedData`; `(*linkedDataSuite).TestNamedBlessAndBaneCreateOnlyCurrentLinkedData` |
| An entry that opts in is created and loaded only as a record kept by itself, with no owner, no members and no part that ends an application, and lands as one record; Dodging is the one registered entry that opts in. | `conditions/named_linked.go:selfKeptNamedDescriptor`; `conditions/dodging.go:dodgingDescriptor`; `conditions/linked_data.go:validateLinkedData` (`LinkedSelfKept`); `conditions/registry.go:descriptors`; `(*selfKeptSuite).TestASelfKeptRecordIsMadeFromItsRefAndLandsAsOneRecord`; `(*selfKeptSuite).TestASelfKeptRecordWithAnOwnerIsRefused`; `(*selfKeptSuite).TestASelfKeptRecordWithMembersIsRefused`; `(*selfKeptSuite).TestASelfKeptRecordWithAPartThatEndsAnApplicationIsRefused`; `(*selfKeptSuite).TestAnOptedInEntryRefusesSavedReceiverAndKeeperData`; `(*selfKeptSuite).TestAnEntryThatDidNotOptInRefusesSavedSelfKeptData`; `(*selfKeptSuite).TestASavedGenericCarrierRecordKeptByItselfIsRefused` |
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

A part is given what a hand-written condition does for itself. A part's kind subscribes it, checks that the event is about its holder, and hands back a detach to unsubscribe it; an ending is a part of its own. A hand-written condition subscribes in `Apply` and keeps each subscription id, unsubscribes them in `Remove`, checks the holder in each handler, chooses its own stage, and publishes its own removal with its own reason. Nineteen of the thirty-six end at a rest: fifteen through the shared helper `subscribeRemoveOnRest` and four by subscribing to `RestTopic` themselves. The helper has a switch, `LongRestOnly`, to end only on a long rest; no condition sets it.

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
| The hand-written subscriber counts per chain are 12, 0, 0, 6, 3, 3, 2, 2, 2, 1, 0 and 0, in the drawing's order. | the `Apply` of each entry in `conditions/registry.go:descriptors`; the conditions table below |
| The hand-written topic counts are 2, 8, 8, 5 plus 15, 3 and 1, in the drawing's order. | the `Apply` of each entry in `conditions/registry.go:descriptors`; `conditions/rest.go:subscribeRemoveOnRest` |
| A part's attach checks the holder and returns a detach that unsubscribes it. | `effects/attach.go:attachDamage`, `detachSubscription` |
| A hand-written condition subscribes in `Apply`, keeps its ids, and unsubscribes in `Remove`; Martial Arts and Nimble Escape subscribe to nothing. | `conditions/reckless_attack.go:RecklessAttackCondition.Apply`, `Remove`; `martial_arts.go:MartialArtsCondition.Apply`; `trait_nimble_escape.go:nimbleEscapeCondition.Apply` |
| A hand-written condition publishes its own removal with its own reason. | `conditions/reckless_attack.go:onTurnStart`; `conditions/rest.go:subscribeRemoveOnRest` |
| Fifteen entries end at a rest through `subscribeRemoveOnRest`, four through their own `RestTopic` subscription; Sneak Attack's own rest subscription clears a spent use on a long rest only and does not end it. | `conditions/rest.go:subscribeRemoveOnRest`; `shillelagh.go`, `inspired.go`, `sanctuary_immune.go`, `guiding_bolt.go` (`Apply`); `sneak_attack.go:onRest`; `TestLongRestRegistryBehavior` |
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
| `dodgingDescriptor` | `dodging.go` | list of parts, kept by its own record | its parts: `AttackChain` (against its holder), `SavingThrowChain`; endings at `turn_start` and `rest` | `turn_start`, `rest` |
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
| **42 rows** | `registry.go:descriptors` | 36 by hand, 4 lists of parts, 1 recipe, 1 authored records | | the case list in `TestLongRestRegistryIsExhaustive` equals `RegisteredRefs`, and `TestRegisteredRefsAreSortedAndEveryDescriptorIsListed` lists every entry once |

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

## Told before a roll, applied at it

![One rule answers a frame twice: before an attack to tell the player, and at the roll to change it; the answer is spelled three ways, and the registry entry says how each condition answers.](../drawings/told-before-and-applied-at-the-roll.svg)

**Key.** Slate lines leave a field, or a method's row, that holds or returns the shape at the other end; teal dashed lines are labeled relationships from the registry's entry. A dashed box is a note. A **rule** is any type with `AssessAction`: given a frame, the facts one roll carries, it answers whether it applies, does not apply, or depends on a fact not yet known. A **row** is one `Effect` the player is shown.

1. Whether a thing applies is spelled three ways: a guard's `machine.Verdict` and a rule's `Applicability` with three values each, and a row's `EffectState` with four, adding `unavailable`. The rulebook maps a rule's answer to a row, a guard's verdict to a row, and a row back to a verdict.
2. Only an attack, or a cast that makes an attack roll, is told before its roll. A save, an ability check, a move, Armor Class and incoming damage are changed on their chains and never told.
3. Pack Tactics and Protection change an attack in their own handlers, with no rule the telling can ask: Pack Tactics' entry says it cannot yet answer for its holder's attack, and Protection's entry bears on no action. Sanctuary's entry says it cannot yet answer for its holder's own action, so every attack its holder makes is told an unavailable Sanctuary row, and no step runs for it on the chain.
4. An authored record a target is seen holding is told as one "depends" row, whatever its parts and whatever its entry's bearing, because the frame built for telling carries no details of the holding; at the roll its parts' kinds answer from the details the roll's frame carries.

Before an attack, the session asks `resolution.InformAttack` while it lists what the player can do, and only then. `InformAttack` builds a frame from what the acting character has observed, asks `conditions.AssessActionEffects` about the character's own conditions, and asks `conditions.AssessTargetHeldEffects` about what each candidate target was seen holding. At the roll, the chain's handler asks through `executeRule`, or `applyHeldAttack` for a rule about attacks against a holder; there a "depends" fails the action instead of switching the rule off. A part's kind asks its own assessment when its attachment runs.

Who answers each time:

| Asked about | Before the roll | At the roll |
|---|---|---|
| A hand-written condition, its holder's own action | the condition's `AssessAction` | the same rule, through `executeRule` |
| A hand-written condition, an attack against its holder | the rule the entry's `heldRule` builds | the same rule, through `applyHeldAttack` |
| Parts or a recipe, its holder's own action | each part's kind, from the frame | each part's kind, when its attachment runs |
| An authored record, an attack against its holder | one "depends" row; no part is asked | each part's kind, from the holding's details |
| A named entry of parts that declares it answers attacks against its holder | its one part against the holder, through `effects.AssessDeclaredPart` | the same part's kind, when its attachment runs |
| A named entry of parts that declares it bears on no action, or on no attack against its holder | nothing | its parts still apply |

The registry's entry says whether a condition is told, with one exception. Its `ownAction` and `againstHolder` each carry a bearing: none yields no row, not-yet-answering yields an unavailable row, and answering asks a rule. The exception is an authored record held by the target: it is asked before its bearing is read (mark 4). The rule for the holder's own action is the condition's own `AssessAction`; the rule for an attack against the holder is built by the entry's `heldRule`. Inspired answers later: it is offered after the roll rather than shown as applied.

A named entry of parts says for itself how it is told. By default it answers for its holder's own action and is silent for an attack against its holder, as Blessed, Baned and Poisoned are. An entry that declares it answers attacks against its holder is told from its own fixed parts, as Dodging is: `effects.AssessDeclaredPart` answers the one part against its holder for the frame, with no holder's runtime, through the same assessment the part's attachment asks at the roll. The registry refuses such an entry with no part against its holder, or with more than one. The told row carries the held record's identity, as a hand-written held row does (`target:` and the ref, with the source after `@`), and the entry's display name as its source. A part's advantage or disadvantage on an attack reads "Advantage on the attack roll" or "Disadvantage on the attack roll", the sentence the hand-written conditions use; on a saving throw or an ability check it reads "Advantage" or "Disadvantage". Dodging is the one registered entry that declares its bearings: it bears on no action of its holder's own, answers attacks against its holder, and carries the sentence a person wrote for why its row applies, "The target is dodging", which the row says in place of the part's own reason, `always`. The registry refuses such a sentence on an entry not told from its parts against its holder.

<details><summary>Proof: 32 claims</summary>

| Claim | Proof |
|---|---|
| A rule reads only its frame; information and execution call the same method. | `contributions/effect.go:ActionAssessor` |
| An answer carries a decision, a benefit, an attack mode, damage and dice; a decision carries an applicability and a reason. | `contributions/effect.go:Answer`; `contributions/decision.go:Decision` |
| Applicability has three values; a row's state has four, adding unavailable; a guard's verdict has three. | `contributions/decision.go:Applies`, `DoesNotApply`, `Depends`; `contributions/effect.go:StateApplies`, `StateDoesNotApply`, `StateDepends`, `StateUnavailable`; `mechanics/effects/machine/guard.go:Verdict` |
| The rulebook maps a guard's verdict to a row's state, a rule's applicability to a row's state, and a row's state back to a verdict. | `effects/attack_advantage.go` (its verdict switch); `conditions/action_effects.go:effectState`; `effects/vocabulary.go` (the `row.Verdict` switch) |
| Rows are told only for an attack or a cast that makes an attack roll; every other declaration carries none. Outside `conditions`, `AssessActionEffects` and `AssessTargetHeldEffects` are called only by `InformAttack`, and `InformAttack` only by `attachEffects`. | `session/effects.go:attachEffects`, `informedAttackOf`; `resolution/inform.go:InformAttack`; a search of `rulebooks/` for the three names; `(*EffectRowsSuite).TestNonAttackDeclarationsCarryNoRows`; `(*EffectRowsSuite).TestSpellAttackCastCarriesBlessRow` |
| Blade Ward, Damage Immunity and Damage Vulnerability bear on no action, so incoming damage is never told. | `conditions/blade_ward.go:bladeWardDescriptor`; `trait_immunity.go:immunityDescriptor`; `trait_vulnerability.go:vulnerabilityDescriptor` |
| Sanctuary's own-action bearing is not yet answering, so its holder's attacks carry an unavailable row; Sanctuary subscribes to no chain. | `conditions/sanctuary.go:sanctuaryDescriptor`, `SanctuaryCondition.Apply`; `(*EffectRowsSuite).TestUnansweringEffectShownUnavailable` |
| The session writes rows only while listing what the player can do, and reading them changes nothing. | `session/effects.go:attachEffects`; `(*EffectRowsSuite).TestReadingRowsChangesNothing` |
| `InformAttack` takes a character as the actor and builds the frame from its observed context, with no target sheet. | `resolution/inform.go:InformAttackInput`, `InformAttack`; `(*InformAttackTestSuite).TestInformAttackInputCarriesNoTargetSheets` |
| `InformAttack` asks about the actor's own conditions with no target and per candidate, and about what each candidate was seen holding. | `resolution/inform.go:InformAttack`, `InformAttackOutput`; `(*InformAttackTestSuite).TestInformAttackSneakAttackPerTarget` |
| At the roll, `executeRule` validates the frame and treats a "depends" as an error. | `conditions/action_effects.go:executeRule`; `(*ragingHandlerSuite).TestRagingHandlerFailsWhenRuleDepends` |
| A held rule is asked at the roll through `applyHeldAttack`, or `ExecuteHeldEffect` for Sanctuary. | `conditions/target_held.go:applyHeldAttack`, `ExecuteHeldEffect`; `resolution/sanctuary.go` |
| A part's attachment asks its kind's assessment before it adds to the chain. | `effects/attack_advantage.go:attachAttackAdvantage`; `effects/attach.go:attachDamage` |
| A bearing of none yields no row, except for an authored record held by the target; not yet answering yields an unavailable row; answering asks a rule. | `conditions/action_effects.go:AssessActionEffects`; `conditions/target_held.go:AssessTargetHeldEffects`; `(*actionBearingSuite).TestNotYetAnsweringYieldsUnavailableRow`; `(*targetHeldSuite).TestNotYetAnsweringHeldEffectIsUnavailable` |
| The own-action rule is the condition's `AssessAction`; the against-holder rule is built by the entry's `heldRule`. | `conditions/action_effects.go:answerEffect`; `conditions/target_held.go:assessHeld` |
| A linked record answers for its holder's own action through its parts' kinds, and skips its parts about attacks against its holder. | `conditions/linked_condition.go:LinkedCondition.AssessActionEffects`; `effects/kinds.go:kindTable` (`assess`, `meaning`) |
| An authored record held by the target is sent to `assessConfiguredHolding` before its bearing is read, and with no details in the frame it yields one "depends" row. | `conditions/target_held.go:AssessTargetHeldEffects`; `conditions/held_effect_details.go:assessConfiguredHolding`; `(*targetHeldSuite).TestAssessTargetHeldEffectsListsBearingHeldEffects` |
| The frame built for telling sets what members hold and no holding details; the roll's frame carries the target's holding details. | `resolution/frame.go:informationFrame`, `targetHeldEffects` |
| At the roll an against-holder part's kind answers from the holding's details. | `effects/attack_advantage.go:attachAttackAdvantage`, `validateApplyingDetail` |
| A named entry of parts declares its bearings; one that answers attacks against its holder is told from its one part against the holder, and what is told is what the roll applies. | `conditions/told_from_parts.go:toldAsDeclared`, `heldRuleFromParts`; `effects/declared_part.go:AssessDeclaredPart`; `(*toldFromPartsSuite).TestAnAttackerIsToldTheEntrysRowAgainstItsHolder`; `(*toldFromPartsSuite).TestWhatIsToldIsWhatTheRollApplies` |
| Dodging declares its bearings and its sentence for why its row applies; the registry refuses such a sentence on an entry not told from its parts against its holder. | `conditions/dodging.go:dodgingDescriptor`; `conditions/told_from_parts.go:partsHeldRule.AssessAction`; `conditions/registry.go:newRegistry`; `(*DodgingConditionTestSuite).TestAnAttackerIsToldWhyDodgingApplies`; `(*DodgingConditionTestSuite).TestAReasonOnAnEntryNotToldFromItsPartsIsRefused` |
| The registry refuses an entry that answers attacks against its holder with no part against its holder, or with more than one. | `conditions/registry.go:newRegistry`; `(*toldFromPartsSuite).TestAnEntryThatAnswersAgainstItsHolderWithNoSuchPartIsRefused`; `(*toldFromPartsSuite).TestAnEntryWithTwoPartsAgainstItsHolderIsRefused` |
| An entry that declares no bearing tells nothing, and its parts still apply. | `(*toldFromPartsSuite).TestAnEntryThatDeclaresNoBearingAgainstItsHolderTellsNothing`; `(*toldFromPartsSuite).TestAnEntryThatBearsOnNoOwnActionTellsItsHolderNothing` |
| A part's edge on an attack reads "… on the attack roll"; on a save or check the bare word. | `effects/kinds.go:attackEdgeWord`, `edgeWord`; `effects/attack_advantage.go:assessAttack`; `(*vocabularySuite).TestASaveOrCheckEdgeSaysTheBareWord` |
| A part against its holder with no `when` is told applies and applied on the one frame both are handed; with another member as the target nothing is told and nothing applied. | `(*toldFromPartsSuite).TestAnUnguardedPartIsToldAsItIsAppliedOnlyToItsHolder` |
| A self-attack on a named entry told from its parts gives one row per bearing, and the roll applies each part once. | `conditions/linked_condition.go:AssessActionEffects`; `(*toldFromPartsSuite).TestASelfAttackIsToldOneRowPerBearing` |
| The bearing kinds are none, answers and not yet answering. | `conditions/descriptor.go:bearingNone`, `bearingAnswers`, `bearingNotYetAnswering` |
| Inspired answers later. | `conditions/descriptor.go:answersLater`; `conditions/inspired.go:inspiredDescriptor` |
| Pack Tactics' entry says it cannot yet answer for its holder's own action, and its handler adds advantage. | `conditions/trait_pack_tactics.go:packTacticsDescriptor`, `onAttackChain`; `(*PackTacticsTestSuite).TestPackTacticsGrantsAdvantage` |
| Protection's entry bears on no action, and its handler adds disadvantage. | `conditions/fighting_style_protection.go:fightingStyleProtectionDescriptor`, `onAttackChain` |
| A target-held row comes only from what the actor saw the target holding. | `conditions/target_held.go:AssessTargetHeldEffects` (`HeldBy`); `(*InformAttackTestSuite).TestUnseenAllyLeavesRowsUnchanged` |
| The labels in the "before" and "at the roll" notes name these functions. | `session/effects.go:attachEffects`; `resolution/inform.go:InformAttack`; `conditions/action_effects.go:executeRule`; `conditions/target_held.go:applyHeldAttack` |

</details>

## A spell names the condition it gives

![A spell's cast profile names each condition it gives in Effects, or on a hit in its attack's OnHit, with who receives it and which parameter carries the other party; resolution carries the profile out.](../drawings/a-spell-names-what-it-gives.svg)

**Key.** Violet lines leave a field that holds the shape at the other end. A **cast profile** is a spell's declaration: what it targets, any save, any attack, and what it gives. The note at the bottom names the code that reads each field.

1. Shillelagh's table entry declares no effect; `CastDefinition` adds one by naming the spell, and only when the caster has a spellcasting ability and holds a club or a quarterstaff.
2. A cast with a save gives at most one condition, and only to the target; a cast with a save that gives two, or gives its caster one, is refused.
3. The parameter for the other party is named per condition: `source_id` for most, `target_id` for True Strike, `caster_id` for Command.
4. Fog Cloud's `in_fog` ref is not a condition anyone holds: the **encounter**, the package that keeps a site's members while it is played and the story they are told, tells a member it entered or left the area named "In Fog".

`Recipient` is the caster or the named target. `CounterpartKey` names the parameter that receives the other party. `IndependentDuration` keeps an effect outside the caster's concentration; Sanctuary's `sanctuary_immune` uses it. A profile with `Maintenance` is kept by its caster: resolution makes one giving whose own record carries the maintenance parts (concentration, a count of turn ends, an ending when no receiver is left, and endings at a rest and at combat end), and each effect becomes a receiver's record.

| Spell | Condition | Receiver | Given | Kept by concentration | Blocked by |
|---|---|---|---|---|---|
| Guiding Bolt | `Conditions.GuidingBolt` | the target | on a hit | no | |
| Bless | `Conditions.Blessed` | each target, one to three | always | yes | |
| Faerie Fire | `Conditions.FaerieFire` | each creature in the area | on a failed Dexterity save | yes | |
| Divine Favor | `Conditions.DivineFavor` | the caster | always | yes | |
| Shield of Faith | `Conditions.ShieldOfFaith` | the target | always | yes | |
| Sanctuary | `Conditions.Sanctuary`, `Conditions.SanctuaryImmune` | the target, by touch | always | `Sanctuary` yes; `SanctuaryImmune` keeps its own duration | `Conditions.SanctuaryImmune` |
| Bane | `Conditions.Baned` | each target, one to three | on a failed Charisma save | yes | |
| Command | `Conditions.Commanded` | the target | on a failed Wisdom save | no | |
| Guidance | `Conditions.Guided` | the target, by touch | always | yes | |
| Resistance | `Conditions.Resistance` | the target, by touch | always | yes | |
| Blade Ward | `Conditions.BladeWard` | the caster | always | no | |
| True Strike | `Conditions.TrueStrike` | the caster | always | yes | |
| Vicious Mockery | `Conditions.ViciousMockery` | the target | on a failed Wisdom save | no | |
| Shillelagh | `Conditions.Shillelagh` | the caster | when the caster has a spellcasting ability and holds a club or quarterstaff | no | |
| **14 spells** | 15 conditions | | | 9 kept by concentration | 1 |

Each row is read from its entry in `castContent` in `spells/cast.go`, except Shillelagh's, which is in `spells/shillelagh.go`. Fog Cloud is not a row: its area carries a membership label, not a condition given.

<details><summary>Proof: 16 claims</summary>

| Claim | Proof |
|---|---|
| A cast profile names its target rule, save, attack, effects, maintenance and blocked conditions. | `combat/actions/cast.go:CastProfile` |
| A cast effect names its receiver, ref, parameters, counterpart key, save-DC key, option key and whether it keeps its own duration. | `combat/actions/cast.go:CastEffect` |
| A receiver is the caster or the target. | `combat/actions/cast.go:CastRecipientCaster`, `CastRecipientTarget` |
| An attack's `OnHit` lists the conditions a hit gives; a miss gives none. | `combat/actions/attack.go:AttackProfile`, `ConditionApplication`; `combat/actions/cast.go:CastProfile` (`Attack` comment); `resolution/strike.go` (`OnHit`) |
| `castContent` has 28 spells; 13 name a condition in `Effects` or `OnHit`; with Shillelagh, 14 spells give a condition. | `spells/cast.go:castContent` (each entry read); `spells/shillelagh.go:bindShillelagh` |
| `castContent` names 16 condition refs: the 15 given, Sanctuary Immune again as a block, and Fog Cloud's label. | `spells/cast.go:castContent` |
| Shillelagh's effect is added by `CastDefinition` naming the spell, only with a spellcasting ability and an eligible weapon held. | `spells/cast.go:CastDefinition`; `spells/shillelagh.go:bindShillelagh`; `(*CastContentSuite).TestShillelaghRequiresHeldEligibleWeaponAndBindsOneOrOffersBoth` |
| Ten spells are kept by concentration, each through `spellMaintenance`. | `spells/maintenance.go:spellMaintenance`; `(*MaintenanceDeclarationsSuite).TestEveryCurrentConcentrationProfileUsesParts` |
| Fog Cloud is one of the ten and gives no condition; its area carries the `in_fog` ref and the name "In Fog", which the encounter tells a member entering or leaving. | `spells/cast.go:castContent` (`FogCloud`), `fogCloudMembershipName`; `refs/conditions.go:InFog`; `encounter/sightarea_transition.go:makeSightAreaTransition`; `encounter/doc.go`; `(*CastContentSuite).TestFogCloudDeclaresPersistentSightWithoutRecipientsOrDice` |
| The maintenance parts are concentration, a turn count, until empty, and endings at a rest and at combat end. | `spells/maintenance.go:spellMaintenance` |
| A maintained cast makes one giving: the caster keeps its record, each effect is a receiver's record, and `IndependentDuration` sets an independent lifetime. | `resolution/cast_application.go:castMachine.bindApplication` |
| A cast with a save gives at most one condition, to the target. | `resolution/action.go:newGatedCast` |
| `RecipientBlockedBy` is checked before payment; Sanctuary is refused to a holder of Sanctuary Immune. | `resolution/cast_recipient.go:validateRecipientCooldown`; `combat/actions/cast.go:CastProfile.AllowsRecipient`; `(*CastActionTestSuite).TestSanctuaryRecipientCooldownSurvivesWardAndExpiresAfterReload` |
| The other party's parameter is `source_id` for most, `target_id` for True Strike and `caster_id` for Command. | `spells/cast.go:castContent`, `TrueStrikeTargetParameter`, `CommandCasterParameter`, `ViciousMockeryCasterParameter` |
| Bless and Bane reach up to three targets; Guidance, Resistance and Sanctuary are touch. | `spells/cast.go:castContent`; `(*CastContentSuite).TestBlessDeclaresKnownTargetsAndOwnedConcentration`; `(*CastContentSuite).TestSanctuaryDeclaresTouchBonusActionAndOwnedConcentration` |
| The spells with a save gate deliver on a failed save: Faerie Fire (Dexterity), Bane (Charisma), Command and Vicious Mockery (Wisdom). | `spells/cast.go:castContent`; `(*CastContentSuite).TestBaneCompilesItsCompleteLevelOneProfile`; `(*CastContentSuite).TestViciousMockeryCarriesItsSaveGateAndDamage` |

</details>

## A condition as data

![A condition written as data is a definition library of parts, benefit sets and definitions; it is compiled, bound to a keeper and a receiver, checked against its holders, and lands as linked effects. Two of the six wished files load.](../drawings/a-condition-as-data.svg)

**Key.** Violet lines leave a field that holds the shape at the other end. A **definition library** is the one authored format: named part templates, benefit sets that group them, and definitions that select them. A **definition** names a condition and selects its keeper, its maintenance parts and its benefits. The **keeper** is the member whose record carries the endings. The two lower bands are notes, except `RecipientSpec`. The wished-files note is read from `report.txt`, which the test writes.

1. A definition has no ref of its own: every one lands under the generic linked-effects ref, and the registry has no entry that names one definition.
2. No part kind changes Armor Class.
3. The vocabulary offers a guard no fact about two members.
4. No part kind ends when another part's benefit is used, and the duration part has no word for whose turns it counts.
5. No amount gives dice that grow with class level.

The steps run in this order: `CompileDefinitions` checks the whole file and refuses it on the first fault; `BindDefinition` picks the keeper (the user or the receiver) and makes one receiver's record of the benefits, under the ref `linked_effects`; `PrepareApplication` checks every holder and attaches nothing; `CreateApplication` makes the keeper's record and `CreateRecipient` the receiver's. A site's status compiles to the same format and is given through the same steps. Maintenance parts end the whole giving; benefit parts end only themselves. `CompileDefinitions` asks for a maintenance part, not for an ending: `one_at_a_time` is a maintenance part with no ending of its own, so a library written by hand can hold a giving that nothing but a replacement ends. A site's status cannot: the status compiler refuses a status with no ending rule, `one_at_a_time` included, "or the status would never end".

Two wished files, Dodging and Reckless Attack, load. Reckless Attack's is played beside its hand-written condition. Dodging's is played beside the registry's Dodging, now built from the same parts in Go, on seventeen steps: the two roll and end the same, and are told differently, because the wished file lands as an author's status. A test holds the file's parts and the registry's equal. The other four are refused, each at the word the report names.

<details><summary>Proof: 22 claims</summary>

| Claim | Proof |
|---|---|
| A library holds parts, benefit sets and definitions; a definition holds a name, a coordinator, maintenance and benefits; a selection holds a key and a part or a set. | `conditions/definition.go:DefinitionLibrary`, `EffectDefinition`, `PartSelection` |
| A part template holds a kind, parameters, a guard and an amount. | `effects/part_templates.go:PartTemplate` |
| The coordinator is the user or the receiver. | `conditions/definition.go:DefinitionUser`, `DefinitionRecipient`; `conditions/definition_bind.go:BindDefinition` |
| The file is read strictly and needs parts and definitions. | `conditions/definition_compile.go:CompileDefinitions`; `(*definitionCompilerSuite).TestStrictWholeLibraryValidation` |
| A definition needs a valid id, a name and a known coordinator. | `conditions/definition_compile.go:CompileDefinitions` |
| Maintenance needs at least one part; benefits may be empty. | `conditions/definition_compile.go:expandDefinitionParts`; `(*definitionCompilerSuite).TestADefinitionWithNoBenefitsIsAHeldMark` |
| A selection needs a key and exactly one part or set; keys and leaves may not repeat. | `conditions/definition_compile.go:expandDefinitionParts` |
| At most one part claims concentration, and a giving claims at most one group. | `conditions/definition_compile.go:expandDefinitionParts`; `(*linkedDataSuite).TestConcentrationQueryUsesMaintenanceAndRefusesTwoClaims`; `(*groupsSuite).TestADefinitionClaimsAtMostOneGroup` |
| An `end_on` part needs a supported beat and an explicit reason. | `effects/end_parts.go:parseEndOn`; `(*partsSuite).TestEndOnPolicyIsExplicitAndHolderScoped` |
| No part kind is armor class, ends on another part's use, or takes dice by class level; the duration part has no `of` word. | `effects/kinds.go:kindTable` (19 kinds read); `effects/amounts.go` (the amount shapes); `conditions/testdata/wished/report.txt` |
| Maintenance parts end the giving; benefit parts end themselves. | `conditions/definition_compile.go:expandDefinitionParts` (`EndApplication`, `EndPart`) |
| `one_at_a_time` binds a recipe with one state and no move out of it. | `effects/one_at_a_time_part.go:bindOneAtATimePart` |
| A library whose only maintenance part is `one_at_a_time` passes `CompileDefinitions`: the kind is maintenance class, its template takes the maintenance scope, and the compiler asks only for a non-empty maintenance list. | `effects/kinds.go:kindTable` (`KindOneAtATime`); `effects/part_templates.go:ValidatePartTemplate`; `effects/one_at_a_time_part.go:parseOneAtATime`; `conditions/definition_compile.go:expandDefinitionParts` |
| The status compiler puts `one_at_a_time` in a group, not in maintenance, and refuses a status with no maintenance rule. | `status/compile.go:compiler.library`; `TestABrokenWorldStatusIsRefusedAtALinesGiving` (its "only one at a time" row: "needs at least one rule") |
| `BindDefinition` makes one receiver's record under the linked-effects ref; no registry entry names a definition. | `conditions/definition_bind.go:BindDefinition`; `conditions/application.go:RecipientSpec`; `conditions/registry.go:descriptors` |
| `PrepareApplication` checks every holder and attaches nothing; `CreateApplication` and `CreateRecipient` make the two records. | `conditions/application.go:PrepareApplication`, `CreateApplication`, `CreateRecipient` |
| A site's status compiles to the same format and is given through the same steps. | `status/compile.go` (its `CompileDefinitions` check); `resolution/give_status.go` (`CompileDefinitions`, `BindDefinition`, `PrepareApplication`, `CreateApplication`, `CreateRecipient`) |
| Dodging and Reckless Attack load; Guiding Bolt, Prone, Shield of Faith and Sneak Attack are refused at the words in the note. | `conditions/testdata/wished/report.txt`; `TestWishedConditionsReport` |
| Guiding Bolt's `used-up` part is refused at `end_when_used` as well. | `conditions/testdata/wished/report.txt`; `TestWishedConditionsReport` |
| The wished Dodging rolls and ends as the registry's Dodging on seventeen steps and is told as an authored record; the file's parts and the registry's are equal. | `conditions/wished_example_test.go:Example_wishedDodging` (its pinned output); `(*DodgingConditionTestSuite).TestTheWishedFileSaysTheRegistrysParts` |
| The wished Reckless Attack answers as the hand-written one on five steps. | `conditions/wished_example_test.go:Example_wishedRecklessAttack` (its pinned output) |
| The report is written by the test's `-update`, never by hand, and a made-up kind is refused by the same path. | `conditions/wished_test.go:TestWishedConditionsReport`; `TestWishedReportRefusesAnUnknownKind` |

</details>

## Further reading

- [Statuses and effects](rulebook-dnd5e-status-effects.md)
- [Rulebook effects and parts](../../../rulebooks/dnd5e/effects/README.md)
- [The D&D 5e rulebook module](rulebook-dnd5e.md)
- [Status words, compiled to the authored format](../../../rulebooks/dnd5e/status/README.md)
- [Resolving interactions, where casts and givings are carried out](../../../rulebooks/dnd5e/resolution/README.md)
- [The wished files and their report](../../../rulebooks/dnd5e/conditions/testdata/wished/report.txt)
- [The conditions-as-built story](https://github.com/KirkDiggler/rpg-project/issues/1859)
