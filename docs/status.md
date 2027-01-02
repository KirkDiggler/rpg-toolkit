---
name: rpg-toolkit status
description: Where we are with rpg-toolkit — active work, paused, known rough edges, per-subsystem confidence
updated: 2026-09-16
confidence: high — active #1366/#1246 boundaries and gates are verified in their owning modules; older delivery entries are retained as dated history and are not current-state claims
---

# rpg-toolkit: Where We Are

This is a living doc. Edit it in the same PR that invalidates a line. Don't let it rot.

## Current direction

**Nature utility catalog, Poison Spray and Shillelagh root (2026-09-28).**
Druidcraft, Mending, Animal Friendship and Speak with Animals are shared,
selectable/grantable NYI entries. Poison Spray uses the existing CON-save
profile (10 feet, 1d12 poison on failure, none on success). Shillelagh is a
bonus-action cantrip for an equipped club or quarterstaff. Generic cast options
choose the hand when both qualify; one eligible hand is automatic. Its persisted
condition replaces the primary weapon pool with 1d8 before rolling, permits the
better of ordinary/spellcasting ability, and marks that pool magical without
changing bludgeoning to a different type. Riders remain separate. Recast,
release/replacement of the bound hand, duration, combat end and rest remove it.
Inventory stacks are not unique physical instances: the binding uses slot plus
equipment ID, and a direct transfer of a single owned copy preserves the binding; explicit
unequip removes it immediately and re-equipping cannot restore it.
Nature's dedicated druid-cantrip choice and skill choice remain separate work.
Root packages and focused test binaries compile; test execution and API/browser
acceptance remain pending in this wave.

**Character advancement rung 1 (rpg-project#452, rpg-toolkit#1764, 2026-09-16).**
A character now keeps `Data.Levels`, the append-only record of the levels it has
taken, and `Character.Advance` applies a class grant to a character that already
exists — the primitive a subclass at 3, an ability score improvement at 4, a
feat or a boon will each reuse. `Data.Level` and `Data.ProficiencyBonus` became
projections of that record (`Load` refuses a sheet where they disagree), the
proficiency bonus is derived rather than the literal `2` written at creation,
and `classes.GetGrantsGainedAtLevel` answers "what does level N add?" beside
`GetGrantsForLevel`'s "what does a level-N character have?". Content at level
2: the fighter's row gives Action Surge; the monk's gives Flurry of Blows,
Patient Defense and Step of the Wind with the ki pool they spend; the
barbarian's gives Reckless Attack and Danger Sense (see below); the
rogue's gives Cunning Action (Dash, Disengage or Hide as a bonus action, no
pool, rpg-project#1987, #2027). A feature may describe options
(`features.DescribesOptions`), a row per option under the one feature ref:
Step of the Wind is used from its two options, Dash (a price that banks
her speed in movement, rpg-project#1985) and Disengage. Two parts of the
2014 rule are left out: the doubled jump distance (there is no jump), and
Dash banks her base speed, not her speed after modifiers. Unarmored
Movement is a status whose speed `SheetRead.Speed` reads as 40 at monk 2,
but Dash and the turn bank `GetSpeed`, the race's 30 (rpg-project#2072).
Handoff to rpg-project#1986: resolution checks only the turn slots a
payment gives, not the movement it banks, so a payment with the movement
removed would spend ki, bank nothing, and still report "30 feet of
movement". No current caller sends such a payment, but resolution must
not re-pin to this rulebook without rpg-project#1986 in the same PR.
Cunning Action's Dash shares the same base-speed gap: a rogue banks her
base speed, not her speed after modifiers. Hide, the rule's third
Cunning Action option, is "Cunning Action: Hide" (rpg-project#2027): a bonus
action whose body is the Hide action's own giving,
`combatabilities.HideGiving()`, hidden on the rogue only through
`combatabilities.HideCheck()` (Stealth against the passive Perception of
everyone not on her side who can see her). That check is defined once, and the
Hide action's `StatusGiven` is the same giving. A player reads the check from
the description's facts (`Describe` → `Facts.Test`, `EffectTest.Words`), never
from words a feature writes. A rogue with no speed loses Hide with the Dash and
Disengage pair, which refuses the whole feature. Session takes this rulebook
only together with resolution v0.117.11 or later: an older resolution's effect
machine reads no test and would give `hidden` unchecked, and its activation
path would still give the base Hide at DC 0. Encounter can already record
one: `RecordActivationInput.Check` tells a `checked` beat to the audience
the caller states (the checker alone, or the table), telling a watcher's
verdict only to a checker who holds it live (rpg-project#2028). A place the host says it has no say about (`encounter.PlaceVeil.Unsaid`, or a
Sight with no `Veils`) still hides most from what an observer is shown, but
`Encounter.SeesWithin` answers unknown where that place decides a rule
(rpg-project#2050, encounter half). Session's half: `Veils` answers unsaid
only for a place it cannot read (a legacy-opened area, or any place while
statuses are not live), and Launch gives its places their statuses before the
board is placed, so the one look, the formation pass and a launch fight's
first turn start read them. The session folds a `checked` beat into the
checker's activation (`ActivateAct.Check`), as told. Any character's Hide row
goes down the described path: it spends the action, resolution makes the
gated Stealth check against the watchers, and the session records the
activation's check (`ActivationOutcome.Check`) as its `checked` beat, told to
the checker alone, and returns it on `ActivateOutput.Check` (rpg-project#2029,
#2030). A status a held status's step gives on a check's roll
(`CheckOutput.Given`) is held on the verb's scope and told at its commit,
after the check's takes.
A status-given result on the record can name what gave it
(`encounter.ActivationResult.Origin`: the rules' origin kind and id, and the
link of the ending that gave it) and how deep the held copy now runs
(`Deepened`: resource, before, after); a status-ended result can carry words
for why it ended (`Description`, allowed, not yet required). All are opaque
to encounter and ride only their own beat (rpg-project#2057 and #2059,
encounter half). Resolution words every ending (rpg-project#2059, resolution
half); nothing sends `Origin` or `Deepened` yet, and session copies the
fields, each its own PR.
A fight's start says who it surprised (`encounter.Boundary.Surprised`, on a
`combat_started` at formation; a joiner never is; kept through a boundary
pause), for the surprised / yet-to-act statuses (rpg-project#2066, encounter
half). A blow at a creature in no fight starts one (rpg-project#2066, Kirk:
"we have to ensure we can do things"): a recorded swing, hit or miss, near or
ranged, from hiding or in plain sight, engages its target in the one formation,
and the start says a struck target that saw nobody was caught; a blow at a
member of a running fight brings the attacker into it; a blow that kills
outright starts nothing; a cast does not yet.
The rulebook has `surprised` (cannot move or act until its holder's first
turn ends; ends at that turn end and when its holder is out of the fight) and
`yet_to_act` (ends at its holder's first turn start and when its holder is out
of the fight), and the attack facets `target_surprised` and
`target_yet_to_act` (rpg-project#2066, #2069, rulebook half). The ending
subject `left_fight` is the holder out of the fight however it came about
(left a fight that goes on, or the fight ended); only these two end on it,
and whether leaving ends Rage is rpg-project#2078's. Nothing gives them,
raises `left_fight` or sets the facets yet; resolution does all three.
A fight ends with the cause `unseen` (`encounter.DissolveByUnseen`) when its
hunt is given up (rpg-project#2066, Kirk: "combat is over when they go back to
their patrol"): every member has ended a turn since anyone in it last saw an
opponent, or a driven member last held a place for one (Known or Lost), and no
blow landed. A player's memory is read only in a fight with no driven member;
the ending is checked at a turn's end, after one last look, and tells no next
turn: no turn start announced, no `next` on its turn-ended beat (session
renders the beat as `TurnPassed` with an empty `Next`), no wrap reported. A ghost seen again (`Reacquired`) forms
a fight as first contact does ("seeing an enemy can start a fight"). A table
that chases with no `search` row never gives up, and nothing warns its author
yet: dungeonspec has no warning channel. Session's `DissolveCause` gains the case
at its integration.
An area membership that ends is told with words (rpg-project#2071, encounter
half). Walking out of an area ("its holder walked out of it") and an area
removed for no stated reason ("its area went away") are encounter's own
facts, worded by it. An area removed for a reason carries the remover's
words (`RemoveSightAreaInput.Description`), and words with no reason are
refused. A concentration break may carry words too
(`ConcentrationBreak.Description`). All are allowed, not yet required: the
resolution and session halves send them next.
The session (rpg-toolkit#3211) copies resolution's `From`/`FromLink` and
`Deepened` onto every status-given result it records, and its reader hands
`Origin`, `Deepened` and an ending's `Description` to a host. A place's
ending carries its words into `RemoveSightAreaInput.Description` (an
authored place's does not: `ClosePlaceInput` takes no words), and the
concentration-ended act carries a break's words once resolution sends
them: the break speaks for the hold, each status it took off for itself.
The session offers and runs a row per option (rpg-project#1984): one Activate
row per option, the option's key part of the row's id, compiled from the
option and paid at the door. The integration branch (rpg-toolkit#3211) pins
rulebooks/dnd5e v0.349.6, resolution v0.118.10 and encounter v0.350.5. A short
rest rests the sheets that give at it first (`resolution.GivesAtShortRest`)
and hands the run's encounter in to tell who hears a singer, so a fighter
resting beside a level-2 bard is paid Song of Rest's die. The same encounter
is lent as `ShortRestInput.Live`, so the song reaches only the singer's
allies (call 27a x1): a neutral or hostile creature in earshot is given
nothing, counts nothing and is told of to nobody; a friendly NPC holds it.
Who was left out (`Unaffected`) is left unread: it names everyone in
earshot and reaches no player and no log. The party's round
counts are landed once, joined in rest order and netted
(`resolution.NetRoundCounts`), after the sheets are saved and before the
rest is recorded (call 23a: each holder counts its own): a hearer who did not
rest has her song lapse on its own count inside the rest's hour, on the one
clock, with nothing added. A song whose hearers the encounter cannot tell
refuses the rest in words (`RestUnheardError`, still `ErrInvalidSession`).
The rest's givings are told before its record, so a song is told given
before it is told ended. Every roll session stages outside resolution's
Resolve (a staged check, its resume, a death save, a table's skill and save
rolls) is lent the verb's encounter but no room (rpg-toolkit#3329), so an
ally's roll is no Cutting Words offer and the bard is told nothing; a
status that reads the distance is still refused and told. Cutting Words' face-only window is hers, with no total; a
bystander's step a death save or a staged check could not hear is told to
its holder; a reaction a held status takes (turned) is greyed with its
name; a compelled walk names the status that compels it. A compelled walk
runs when its compulsion's pace is dash and, cornered, answers as its
compulsion says: a turned undead with nowhere farther to go Dodges (its
action spent, `dodging` held, the stayed act says `Dodged`); Command's
cornered answer is stand. A compulsion the rules cannot carry out stands
the creature, told why in the world's words (ruling 26a): the rules'
sentence rides the stand as its Diagnostic, the encounter records it told
to nobody (`stand_diagnostic`, record-only), and the session logs each one
to the host once, read from the commit's own record batch after the save
(`logStands`, "creature stands"). Session's drivers stand a creature for an
output that fails by its content (a compelled turn's unknown effect, second
move or unwalked policy; a host brain's action or cause that will not
parse, `session:turn:unworkable`) and still fail on a fault. A stored
canonical table that cannot translate is refused when the world loads, so
the encounter's own stand for it is not reachable through session. Any compulsion a player's sheet holds takes her
turn (read as the driver reads it, not by Command's id), and her own screen
is told why by the held status's title ("You are Turned; your turn is taken
for you."); her run pays her action through the player arm of Dash. A cast recipient its caster does not
perceive is untold (`CastTargetResult.Untold`); `CastOutput.Saved` still
carries a lone untold target's save to the caster (a found leak, not
fixed). Every
door the session reads a held status through for someone other than the
rules (a sheet's rows, the held facts the encounter is told, a watcher's
sighting, a creature's own status-change moments, a refused step's line)
asks the verb's world game whether a player is told of the copy
(`Game.QuietHeld`, `Game.Quiet`, `Game.View`): a keeper's or a group's
record, yet_to_act and a world status declared `told: never` are named at
none of them. Resolution leaves a quiet giving, ending and break removal out
of its lists; its refused steps still name a quiet status, and the session
drops those. A walk that joins a running fight inside a step (the walker
back in an opponent's view, rpg-project#2066) reports `JoinedCombat`, read
from the walker's clock, since the step names no join. Known gap: Bardic
Inspiration's candidates are still range only; gating them on the
encounter's `HearsVoiceOf` is the follow-up. A
party launched in sight of a hostile is in a fight at launch, and a launch
place acts on that fight's first turn start. A status a held status's step
gives that no door's outcome tells (`Output.Given`, `BoundaryOutcome.Given`,
the rests' and a departure's `Given`) is told as any giving is, through
`TellGiven`, with its cause and its deepening; a departure's
just before the leave, while the leaver is still a member. A refused step is
shown by the held copy's name (`RefusedStep.Name`). A monk's strike rolls
the Martial Arts die where it is higher than the weapon's own. Every Attack
row is described from the attack as the statuses wield it (resolution's
`WieldAttacks`, rpg-project#2061): its information and its effect rows name
the die and the ability the strike rolls, and a swing the statuses refuse says
why in the rulebook's words (`RefusalWords`), with its kind on the seam
(`SwingRefusedError.Kind`). Such a row is unavailable, and pressing it, or
the Attack verb a refused main hand blocks, answers with that refusal of
whatever kind, never "declaration is stale"; a row short of its price is
still stale. The row's information states its "Attack bonus" and, when a held
status adds to the blow, its "Damage bonus", as resolution totals them
(`WieldedAttack.AttackBonus`, `DamageBonus`); a status's dice are listed
beside the total by its title, never counted. The sheet's
weapon line does not cross the session seam. A level 3 Berserker (taken through
the LevelUp door's subclass choice) has a Frenzy row beside Rage (bonus
action, on herself, priced in rage charges); the press tells Frenzied and
Raging; the bonus melee attack frenzied banks is an Attack row of its own on
her later turns, beside an off-hand or Martial Arts row; and the exhaustion
given as the rage ends is told (rpg-project#2017), naming frenzied as its
cause. A long rest ends what it ends, then recovers (rpg-project#2048): a
plain rest drains one exhaustion level, and a frenzied one leaves the level
where it was.
An ending reaches the table as its reason id beside resolution's words
(rpg-project#2059). Every granted attack row is one loop over
the rulebook's table of attack capacities (`Character.AttackCapacityRows`,
rpg-project#2058). A member who leaves a fight that goes on (dead out of
the order, or opposed to nobody after a stance turns) keeps no action economy
on the stored sheet, as a member of a fight that ended keeps none
(rpg-project#2064); who left is read off the commit's settlement
(`LeftFights`, `JoinedFights`), each member by its last move
(rpg-project#2074). A player who leaves the run mid-fight (Exit, End, or an ending
closing the run) keeps none either: those doors clear her through the same
`exitCombatIfPlayer`. A turn banks the speed its statuses give (a monk 40 unarmored), whether
resolution's crossing seeds it or a session door does (the offers, a checked line, an
equip: one read, resolution's projection of the sheet). Known lie: a sheet whose
weapon will not compile has no projection, and a turn its offers seed banks the
race's speed alone. A Dash banks its payer's speed (a monk's 40, rpg-toolkit#3275). A step is told only to its witnesses, and
a walk a witness lost and found again is two pieces, never a line through
cells she did not see. A giving the rules refuse (a receiver that cannot
hold the status) answers `ErrGivingRefused` at every door, with nothing written
except at Launch, which has saved the rested sheets and seats before its fight
begins and reports them with `ErrSaveFailed`. A strike's, a hit's or a failed
save's rider its receiver cannot hold is not given: the blow lands and the
receiver is shown the refusal once, so a driven monster's turn passes. Known
stall: any other giving refused inside a driven monster turn, or by a holder's
own `turn_end`, refuses `EndTurn` every time, so that turn cannot pass
(rpg-project#2072, a design question). A level whose subclass is not available yet (a wizard's
Arcane Tradition) is taken without it, and NextLevel says so
(`NextLevelOutput.NotAvailable`). The flurry strike is a row of the
capacity table, offered by the same loop when strikes are banked; Flurry of
Blows is not in play, so nothing banks them, and its press is refused in the
rulebook's words with nothing spent (a feature not in play refuses, it is
never stale). A concentration break is told with its words. A level 2 monk's bonus slot shows
"Step of the Wind: Dash" (1 ki, banks her speed: 40 feet unarmored) and "Step of the
Wind: Disengage" (1 ki, disengaging); a level 2 rogue's shows "Cunning Action:
Dash" and "Cunning Action: Disengage", with no pool spent (the session's
"Cunning Action: Hide" row is rpg-project#2029). A player does not
have them yet: rpg-api and the web still pin an older session, and take this
one in the integration sprint.
Rung 1 cannot be walked — there is no level field on the wire and no level-up
RPC — so its evidence is the toolkit suite.

**The level-up system, rung 2 (rpg-project#452, 2026-09-16).**
The per-level facts rung 1 had nowhere to put are now data. A class's
requirements are level-tagged rows read by
`choices.GetClassRequirementsGainedAtLevel`, so a class can ask for something at
a level above 1 for the first time — before this the only thing any class gained
above level 1 was its subclass. `classes.Data`'s three level-1 spellcasting
scalars became a `classes.SpellProgression`, one column per fact and one entry
per class level from the 2014 tables; the spell and cantrip questions are
DERIVED from it (bard: four known at 1, five at 2, therefore choose one) rather
than authored beside it, and slot pools are sized from it for every class, so
wizard, druid, sorcerer and paladin have the pools they never had.
`Character.Advance` now validates a level's choices through the validator
creation uses and applies them through the compiler creation uses, so a spell
chosen at a level-up reaches the known list instead of only the record. A
character holds `Data.Experience` and takes only the level the 2014 threshold
table entitles it to; nothing awards experience yet, so there is deliberately no
mutator. Not built: multiclassing, ability score improvements, warlock Pact
Magic, and prepared casting.

**A subclass taken at a level (rpg-project#1952).** A level that asks for a
subclass is answered with a `ChoiceSubclass` choice, and `Character.Advance`
gives what the chosen subclass's rows (`classes.GetSubclassGrants`) give at
that class level, records the subclass as each status's origin, and saves it as
`Data.SubclassID` (`Character.Subclass`). Only subclasses with rows are offered.
The Champion has rows: a fighter takes level 3 as a Champion and
holds `improved_critical` with `crit_from` 19
(`TestAFighterTakesChampionAtLevelThree`). So does the Berserker
(rpg-project#2014): a barbarian takes level 3 as a Berserker and holds Frenzy
(`TestABarbarianTakesLevelThreeAsABerserker`). So does the Way of the Open
Hand (rpg-project#2056): a monk is asked for a Monastic Tradition at 3 and holds
`open_hand_technique` (`TestAMonkTakesLevelThreeAsOpenHand`). That status is a
mark, words with no effect, because what it does rides the hits of Flurry of
Blows, whose strikes cannot be made yet (rpg-project#2060). A ki save DC
number and a "cannot take reactions" answer are missing too. Monk 3 also gives
Deflect Missiles from the class row, words only until toolkit#1992. The
Assassin has rows too (rpg-project#2065): a rogue is asked for a Roguish
Archetype at 3, the Thief and the Arcane Trickster held back. The Assassin's
row grants the disguise kit and the poisoner's kit, which Advance applies
like any row's proficiencies (rpg-project#2068), and gives `assassinate`, a
mark (`TestARogueTakesLevelThreeAsAnAssassin`). A kit already held is held
once and the level is not refused: a Charlatan Assassin, whose background
gave the disguise kit, gains only the poisoner's kit, and 2014's "choose
another tool" is not offered (rpg-project#2077,
`TestACharlatanAssassinHoldsTheDisguiseKitOnce`). A skill, tool or language
CHOSEN when a grant gives it, or chosen in two places, is refused at every
creation door by one judge in the same words ("Stealth is already yours from
Criminal; choose another"), and each creation offer leaves out what the draft
already has (`TestEveryCreationDoorAgreesOnADuplicateInEveryOrder`). That
offer is what every door judges by, so a draft answered from its offers
is accepted. `TestEveryOfferAnsweredFromItselfIsAccepted` sweeps that:
a sample by default, and every draft with `-sweep.full`, each draft
answered with its first options, its last, and what it already holds first,
and beside the sample the drafts each bug it found stranded (`sweepPinned`),
every way, every run.
The background's artisan's tools and instrument are items as well as
proficiencies, so a tool already held stays offered: she keeps the item,
the proficiency is held once, and the question says so ("Choose your
artisan's tools (you already have the Smith's Tools proficiency)"); a
replacement proficiency pick is not built (rpg-project#2077). An equipment
option that needs a proficiency (`if_proficient`: the cleric's warhammer
and chain mail) is offered unavailable, with why ("needs Martial Weapons
proficiency"), asked of what the draft holds whatever gave it (a Dwarf
Trickery cleric's warhammer is hers by Dwarven Combat Training), and a pick
of it is refused in the same words. Two questions of one kind at one step
each say the other's recorded pick ("Choose 3 cantrips (Guidance is your
Nature Domain cantrip pick)"); a pick in both is still refused. The sweep
has no known gaps. An option a
later step already picked stays offered and is named ("Choose a musical
instrument proficiency (Bagpipes is your Bard pick)"). This
departs from 2014 on purpose: 2014 keeps a chosen duplicate and lets ANY skill
replace it; this build asks for another from the same question's options, so
the reach beyond a class's list is what a player loses. Which way a world
rules is an edition or world-owner pick, not yet a setting. Assassinate waits on a
"has not taken a turn in this fight" fact (rpg-project#2069) and surprise
kept through a creature's first turn (rpg-project#2066), with the critical
itself a crit range from 2 under that condition (`crit_range` crits a hit
whose face reaches it; only a natural 20 always hits). A status
or feature that plays nothing says so in its words: "Not yet implemented." and
then what it will do (Open Hand Technique, Flurry of Blows, Deflect Missiles,
Blessing of the Trickster). `TestEveryMarkSaysWhetherItPlays` holds every
effect-less status to that, unless a named reader plays it (`nimble_escape`,
read by the monster's price and session's offer). A feature not in play is on
one list (`features.NotInPlay`) and REFUSES ITS PRESS in player words ("Flurry
of Blows is not yet implemented, so using it spends nothing"), spending no ki,
slot or reaction; its menu row says it cannot be used. The commit that makes a
feature work takes it off the list, and its words, press and row flip
together. Subclasses with no rows are not offered; a level whose
subclasses all lack them (druid 2, wizard 2) is taken without one and the
sheet says the choice is not available yet. Bard 3 asks Expertise (applied
by the rule creation uses, and judged with the level's other answers, so it
may name one of Lore's new skills) and offers the College of Lore, which asks its
Bonus Proficiencies (any three skills, held ones left out) with the pick,
from the college's own requirement row, and gives Cutting Words, which
plays in the rulebook: an offer on an enemy's attack roll or ability
check, seen and pending (`status.OtherRolled`, the bystander's
after-the-roll moment, which shows her the d20's face and never the
total), whose yes subtracts her Bardic Inspiration die from the roller's
roll for her reaction and an inspiration use. Resolution does not raise
that moment yet (its own PR next), so no one is offered it in a fight;
damage rolls are not yet, and its words say so. Bard 2's Song of Rest
plays in the rulebook too (below). A subclass's questions live on its
requirement rows, level-tagged, read at creation and at a level-up alike
(`choices.GetSubclassRequirementsGainedAtLevel`; an offered subclass's
questions are `SubclassRequirement.Asks`), and its granted spells on its
grant rows; a row writing a field its readers do not apply is refused in
words before any row is read. Bard 2's Jack of All Trades plays: half the proficiency bonus (the
`half_proficiency` number) on every ability check without proficiency and
on initiative, one effect on the check question (facts `ability` and
`proficient`, `status.CheckFacts`) that the sheet's skills and passive
Perception show by name and the roll adds (resolution's check door fills
`proficient`, rpg-toolkit#3307). What of a status only the roll can say (an
effect waiting on a fact the sheet is not asked, a die) is named on the
skill row (`SkillCheck.Left`) and not counted; a read that cannot be made
is an error, passive Perception's too (`Character.ReadPassivePerception`;
the int `PassivePerception` still says 0 for the combatant interface until
resolution's watcher and session's listening read the error); the level is still refused for its 2nd-level spell
(this build has none, rpg-project#1951). An offered subclass
says what it gives and which parts do not play, before the pick
(`SubclassRequirement.Gives`, derived from the same rows the level gives;
`Character.SubclassGives` reads it for the held subclass, rpg-project#2081).
A cleric domain's reaction, Blessing of the Trickster, heavy armour and
martial weapons are its level-1 row's, the one source the offer, the sheet
and the judge read (rpg-project#2083); 2014 features with no row are not in
it yet (rpg-project#2084).

**The gate says why a price cannot be paid, without paying (rpg-project#2082).**
`combat.Shortfall` is the gate's one check: the first entry a price cannot pay,
typed (`ShortTurn`, `ShortSlot`, `ShortCapacity`, `ShortPool`,
`ShortRequirement`), counted and in words, in a fixed order. `Pay` refuses with
the same words under a code by kind; `CanPay` is false exactly when there is
one. Pools are said by their key (`SaidAsKey`) until the pool lane gives them a
title (rpg-project#2079). Session still writes its own offer text
(`session/afford.go` `shortfallForPay`) until it reads this answer.

**Flurry of Blows (rpg-project#2060), the rulebook half.** Behind the list, the
press is 1 ki and the bonus action and banks two flurry strikes for the turn
(the turn's end empties the bank). It is refused before the Attack action this
turn ("Flurry of Blows comes right after you take the Attack action this
turn"), read from the Attack action's own record: `CostOfAttack` banks one
`capacity.AttackActionTaken` with every Attack action (so does the Attack
ability, and the character's bridge carries it both ways), a spend profile
that costs it does not validate, a status that grants it does not decode
("is a record, never a grant"), the turn's end empties it, and a price's
words do not say it (`capacity.IsRecord`). It is a record of this turn only:
Sneak Attack's once per turn and "has not taken a turn in this fight"
(rpg-project#2069) outlive the holder's turn and need another home.
A monk with darts, in armour or with a shield, who banks no Martial Arts bonus
attack, may flurry. A third strike is refused "no flurry strike left": every
capacity and slot shortfall at the gate is said from its own nouns ("no bonus
action left", "2 actions needed, 1 left"); a pool's is still said by its key
until a pool carries a title (rpg-project#2079). With
Flurry taken off the list for the test only (`internal/notinplay`, whose
`Unlist` panics outside a test binary, and which no non-test file but the
not-in-play list imports, `TestOnlyTheListImportsThisPackageOutsideTests`:
being internal does not keep the rulebook's other packages out), a monk's
whole turn plays at levels 2 and 3 (`TestAMonksWholeFlurryTurn`), so the flip
is proven before it is made. The strikes are the
capacity table's flurry strike entry: one flurry strike and no slot
(`CostOfFlurryStrike`), the unarmed strike (`AssembleFlurryStrike`), so the
Martial Arts die applies as to any unarmed strike. Resolution's half: a
strike says what it spends (`spends`), read from its definition's price
(`SpentCapacity`), at every event of the strike, attacker's and target's,
the blow's included; the monk's flurry-strike row is made and paid through
the strike door. An opportunity attack spends none; a price of two banked
capacities says nothing, and a status that asks is refused; the attack
preview carries no definition, so `spends` depends there. Flurry stays on the
list until a small rulebook PR takes it off.

**Frenzy and `frenzied` (rpg-project#2014).** Frenzy is its own button beside
Rage (`features/frenzy.go`), priced as Rage is, and its press is the rage and
the frenzy together: its description gives `frenzied`, which is all data
(`status/rulebook_martial.go`). As it is taken it applies `raging` with the
rage bonus under its own link; at each of its holder's turn starts it grants
one bonus melee attack; it ends when its link empties (the raging ended, for
any of raging's reasons); and however it ends it gives one level of
exhaustion, unlinked, so a second deepens. Proven here at the rulebook's own
doors; the chain through resolution's doors (the link fill, the grant carried,
the exhaustion told, rage damage and Reckless on the bonus attack) is
rpg-project#2016's.

**A long rest has two moments (rpg-project#2048).** `long_rest` is the rest
passing ("during a long rest"): every rest ending is on it, and so is every
count a rest clears (Sneak Attack's once-per).
`long_rest_finished` is finishing it: exhaustion's drain and its `rested`
ending are on it. So a level that a rest ending causes (frenzied's, when its
rage ends) arrives before the finish takes one, and a long rest taken frenzied
with no exhaustion ends at 0
(`TestTheRestPassingEndsTheRageAndOnlyItsFinishTakesExhaustion`). Hearing the
two in that order, with what the first caused carried between them, is
resolution's `LongRest`: it hears the passing, then the finish, each with
its consequences carried, and only then recovers the sheet, so hit points
fill to the maximum the statuses left (`LongRestOrderTestSuite`). It
leaves the fight before it hears anything, so a grant heard at the rest is
refused and told rather than banked into an economy the rest clears. A
resolution older than that pins a rulebook that drains no exhaustion on a
long rest. A short rest is one moment, unchanged.

**A fighting style chosen at a level (rpg-project#1966).** A level whose
requirement row asks for a fighting style is answered with a
`ChoiceFightingStyle` choice, and `Character.Advance` gives that style's status
with the class as its origin, the way creation gives a fighter's. The paladin
asks for its style at 2 (Defense, Dueling, Great Weapon Fighting, Protection)
(`TestAPaladinTakesAFightingStyleAtLevelTwo`). `StatusesAtLevel` gives a style
at the level the class's rows ask for it. Level-up still refuses a level whose
row asks for skills, expertise, equipment, languages or tool proficiencies, and
a subclass level none of whose options has rows.

**Every class created with its level 1 proficiencies and fixed kit (rpg-project#1990).**
All twelve classes now have a level 1 row, so all twelve are created holding the
armour, weapon and tool proficiencies `classes.Data` states and their fixed
starting kit. Druid, paladin, ranger, sorcerer, warlock and wizard had no row, and
creation reads only rows, so they were created with neither. A paladin now adds
its proficiency bonus to a greatsword (`TestAPaladinIsCreatedProficientWithItsGreatsword`).
`classes.Data` and the rows both still hold proficiencies;
`TestEveryClassLevelOneRowGivesItsClassDataProficiencies` holds them equal until
one is retired. The six rows have no features, statuses or pools. Not given: the
ranger's quiver, which is not in the catalog. Level-up at 2 and 3 for these six
refuses and accepts exactly what it did before.

**A refused choice names the option in player words (rpg-project#2019).**
Every answer a choice did not offer is refused by one function
(`choices.notOffered`), for subclasses, cantrips, spells, fighting styles,
skills, tools, languages and equipment from a category. A known thing is
named and said to be not offered ("Wild Magic is not offered"); an answer
that is no such thing at all is quoted as sent (`There is no subclass
called "not-a-thing"`). A fighting style's name is its rulebook status's
title, the word the sheet shows. An equipment bundle exists only inside the
choice that offers it, so one the choice does not hold is quoted (`There is
no option "x" in this choice`). `session` pins two of the old sentences
(`session/level_up_test.go:303` and `:404`); they change when session
re-pins this version.

**Class rows' languages reach a created character (rpg-project#2003).**
Creation reads the languages of the class's level 1 rows, through the same
`classes.GetGrantsForLevel` read as their proficiencies and kit, after the
race's and the picked languages. A rogue is created speaking Thieves' Cant and
a druid speaking Druidic (`languages.Druidic`, a secret language like Thieves'
Cant: in `languages.All`, in neither the standard nor the exotic list). A class
row's language the character already holds is listed once. Both are kept across
a save and a load. A secret language is one only a grant gives: no language
pick may choose it. `languages.Pickable` is the standard and exotic
languages; an open pick (`Options` nil, the Half-Elf's and the High Elf's)
accepts those, and a pick naming a secret language is refused, open or
listed ("A secret language is given, never picked: Thieves' Cant"). A pick
of a language the race already speaks is refused ("You already speak Elvish:
choose a language you do not know"), as a Knowledge Domain pick of a known
language is. That check knows the race's languages only: no background asks
for or gives a language yet, so a background's would not be counted. `choices.RaceRequirementsFor(race, subrace)` is the one answer
to which race requirements apply, the race's then the subrace's; creation's
validation and `Draft.IsRaceComplete` both read it, so the High Elf's
language pick, never checked before (it accepted any string), is asked and
checked in both. One 2014 level 1 class language is not given: the ranger's
Favored Enemy language, because Favored Enemy is not built. Creation still
accepts answers to choices nobody asked (a Wood Elf keeps a picked language,
rpg-project#2008). The wire has no value for either secret language, so
rpg-api sends `LANGUAGE_UNSPECIFIED` for them, and it neither sends a High
Elf nor offers its pick, until the integration follow-on (rpg-project#2006).

**The sorcerer chooses its origin at creation; Draconic Resilience (rpg-project#2004).**
A sorcerer's Sorcerous Origin is a level 1 choice (`sorcerer-origin`), and
the one origin offered is Draconic Bloodline: Wild Magic and Divine Soul are
not built. A sorcerer with no origin is refused at creation. The origin's
level 1 row gives `draconic_resilience`: unarmored, armor class 13 +
Dexterity, a shield still adding (a `Bonus` of 3 on the unarmored sheet, as
Unarmored Defense is, not a `Base` that would drop the shield); in armor
nothing; and the hit point maximum rises by the sorcerer level. Creation now
gives a subclass's level 1 row statuses (`bornHolding`), recorded from the
subclass. Current hit points follow the maximum's growth, in one place
(`Character.hitPointsFollowTheMaximum`): at creation, so a Draconic sorcerer
starts at 9 of 9, and at each level, by the level's gain plus any raise that
grew with it; a level still never lifts a character off zero. No other
class's hit points change at creation or on a level. Not built: Dragon
Ancestor, the origin's other level 1 feature (it asks for a dragon type, and
its Draconic language and its Charisma bonus with dragons have nothing to
read yet). Departure: Draconic Resilience would stack with another unarmored
formula (Unarmored Defense) where 5e uses one; no character can hold both
today, since multiclassing cannot be built. rpg-api maps no Draconic
Bloodline subclass either way: the server's pin of this rulebook version and
both Draconic converter cases must land in the same change, or every sorcerer
creation fails, from the web and from the sandbox seed (rpg-project#2009). A
sorcerer made before this version has no origin and is never asked for one:
it loads and levels without Draconic Resilience. Re-create it; nothing
migrates it. A level, and creation, refuse when the hit point maximum cannot
be read before or after (a world's status held and the character not given
its game) rather than grow current hit points from a guess. Session's
`LevelUp` loads and advances without giving the character its game: once
session re-pins this version, a level-up is refused loudly for anyone
holding a world status, until `LevelUp` gives it its game first
(rpg-project#2020).

**Creation refuses an answer nothing asked for (rpg-project#2008).**
An answer whose choice id is not among the requirements that apply, the
empty id included, is refused by one check (`choices.Unasked`), which
creation reads across the class, the race and subrace, and the background,
and which `Draft.IsRaceComplete` reads for the race. It refuses in a
player's words, naming the answer ("Your race does not ask you to choose
a language: Draconic").
`SetRace` and `SetBackground` record each answer under the id of the
requirement that asks for it and invent none. So a Wood Elf is no longer
created with a picked language or skill, a Dragonborn speaking Draconic
twice, or any character with a background language pick: no background asks
for one yet. A level's own check of unasked choices stays in `Advance`
(`checkNothingUnasked`), because it reads the raw choices that go into the
append-only record. Not built, each refused if sent: the High Elf's cantrip
(rpg-project#2021); a background's languages (an Acolyte's two). Not
recordable at all, so nothing to refuse: the Half-Elf's two +1 abilities and
the Dragonborn's ancestry.

**Cleric creation (rpg-project#406, merged #1585, D&D v0.150.0, 2026-09-08).**
Cleric base proficiencies and fixed shield compile; Life's heavy-armor grant
and selected domain reach the finalized sheet. Draft validation uses subclass
requirements and rejects duplicate skill/cantrip choices. Focused creation and
JSON persistence regressions pass. This is creation data only: domain spells,
spellcasting, preparation, and Life healing remain outside this contribution. See the
[creation results](ideas/cleric/implementation.md) for evidence and the portable
appearance timestamp regression fix.

Shared casting and concentration merged in #1573–#1576 and #1583/#1584/#1586/#1587.
The [refreshed Cleric plan](ideas/cleric/plan.md) reuses those paths for Sacred
Flame next; preparation/slots, healing and Bless-specific extensions remain.
Consumer pin updates are deferred to a later integration pass and do not block
the next toolkit contribution.

Sacred Flame content merged in #1592 (D&D v0.151.0). Session now adopts that
release, with passing Cleric offer/save/damage, action/slot, range/refusal and
JSON reload acceptance tests. Cover semantics, higher-level scaling and shared
damage correctness (#1582) remain open; API/web adoption is still deferred.

**Cure Wounds session handoff (2026-09-12).** The combat Cure Wounds + Life healing
providers are released through #1693, #1694, and #1695. Session #1696 consumes
rulebook v0.159.0, encounter v0.76.0, and resolution v0.44.0. The
[current implementation plan](ideas/cleric/plan.md) reuses Bane's slot payment
and leveled-spell offers, adds immediate healing delivery and selectable-self
touch targeting, and keeps preparation, world-clock casting and other-repository
pins deferred. The full session suite passes, including untyped-monster target
selection, healing, payment and JSON/story reload. Session PR merge/release and
eventual API/web adoption remain outstanding.

**rpg-toolkit#1544 (rpg-project#376) — `session.Unpack` (complete,
2026-09-06).** New verb: removes `Quantity` units of a pack the actor
already owns and adds each of its `Contents` lines in their place (scaled
by `Quantity`), sharing `equipment.ResolvePackContents` and
`character.{Add,Remove}InventoryItem` with the rest of the currency/Sell
work rather than a second implementation. The first session verb with no
`scope.enc` call at all — verified rather than assumed: its target is
something the actor already owns, no reach/visibility check, no story
beat, and no existing verb was purely self-targeted before this one.
`openForWrite`/`commit` still load and resave the encounter aggregate
(every write verb does), this file just never reads or writes it. Covers
both a pack a character started with (now decomposed at creation,
`#1545`) and one bought later via `Trade` (which does NOT auto-decompose a
bought pack — `Unpack` is the one generic mechanism for both, per
design.md). Round-trip tested end to end: unpack a pack, sell one of its
contents to a vendor, no special-casing needed.

**rpg-toolkit#1544 (rpg-project#376) — pack catalog completeness + real
decomposition (complete, PR 1 of 2, 2026-09-06).** Every one of the 7
starting packs' `Contents` now resolves against the catalog — verified
directly rather than assumed: only `explorer-pack`/`dungeoneer-pack`
resolved before this, the other 5 referenced ~23 items (candles, ink, a
chest, vestments, a disguise costume, etc.) that existed nowhere. ~16 have
real PHB/SRD prices (two-source-verified, same discipline as #1523's 14);
~7 have no official individual price at all — only pack flavor text — and
are clearly-labeled estimates (`items.go`'s own doc marks the split).
Cross-checking every pack's `Contents` against its official published
description also caught a live bug, the same class as Arrows50's compound
cost (#1522): `hempen-rope`/`ball-bearings` `PackItem.Quantity` encoded
physical units ("50 feet," "1,000 bearings") instead of catalog-SKU counts
— fixed in `packs.go` for all 3 affected packs, including the two
previously "working" ones. New `equipment.ResolvePackContents` (mirrors
`npcs.VendorInventoryFromNPCData`'s `(value, bool, error)` shape) is the one
place a pack's `Contents` resolves into typed inventory lines; `character/draft.go`'s
`materializeItem` now decomposes a pack into those lines instead of
granting the pack itself — a real behavior change for new character
creation (existing persisted characters unaffected). `session.Unpack`
(applying the same primitive to an already-owned pack) is PR 2, not yet
started.

**rpg-toolkit#1537 (rpg-project#384) — Sell, the mirror of Buy (complete,
2026-09-05).** `session.Trade` now reads direction from the input's own
shape: `Receive.Items` populated is a buy (unchanged), `Give.Items`
populated is a sell — never both (barter, not this wave) or neither
(nothing to trade), both refused as `ErrInvalidTradeOffer`. Selling removes
the item from the actor's inventory (`character.RemoveInventoryItem`,
mirror of `AddInventoryItem`, applying #1508's exact-then-remove fix
proactively), credits the actor's `Wallet`, debits the vendor's own
optional `Wallet` first if one is set (`npcs.DebitVendorWallet`; nil is
unlimited and never checked — every vendor authored so far), and adds the
item to the vendor's stock (`npcs.AddToVendorStock`, mirror of
`DecrementVendorStock` — increments an existing row untagged, or appends a
new one tagged `PlayerSold: true`, immediately buyable back through the
ordinary buy path with no special-casing). New sentinel
`ErrNotInInventory` (selling more than owned); `ErrGiveNotSupported`
retired — no code path can return it once giving items has a legal
meaning. Records a distinct `sold` beat (`encounter.OutcomeSold`) rather
than reusing the buy beat, which was itself renamed `OutcomeTraded` →
`OutcomeBought` in the same wave (`OutcomeBartered` reserved for whenever
item-for-item barter lands). Vendor `Wallet` lives on
`npcs.VendorInventoryData`, not `npc.Data`: `npc` is a separate,
dependency-free module, and this is D&D-specific content `npcs` already
owns and structures inside `npc.Data`'s opaque `Inventory` bytes, the same
way `Entries` itself does. Three PRs, same module-isolation pattern as the
original `Trade` build (#1538 `rulebooks/dnd5e`, #1539
`rulebooks/dnd5e/encounter`, then `session`).

**rpg-toolkit#1534 (rpg-project#376) — `session.Trade` learns to charge
(complete, 2026-09-05).** `TradeOffer` gains `Currency currency.Money`.
`Give.Items` still refused; a nonzero `Give.Currency` is now the payment for
`Receive`. **Server-side price validation, no exceptions**: `Trade` computes
the required price itself via `equipment.PriceOf(item.ID) * item.Quantity`
and refuses (`ErrWrongPrice`) unless the offered `Give.Currency` matches
EXACTLY — a client-supplied amount is read for display/pre-population only,
never trusted as correct (Kirk, 2026-09-05: "we need price validation on
both sides, absolutely... none of this shit where the client hacks in their
prices" — flagged before writing the charge logic rather than guessing,
since the design doc's literal wording ("check `Wallet.CanAfford`,
`Wallet.Sub`") didn't itself specify validating the offered amount against
anything). Insufficient funds is a separate refusal (`ErrInsufficientFunds`,
wraps `currency.ErrInsufficientFunds`) from a wrong price, so a host can
tell a player "that's not the price" from "you can't afford that." Wallet
visibility to the client is tracked separately, rpg-api-protos#294 — zero
overlap, different proto file/service (`v1alpha1/session` vs
`v1alpha2/encounter`).

**rpg-toolkit#1532 (rpg-project#376) — `character.Data.Wallet` (complete,
2026-09-05).** `Wallet currency.Money`, beside `Inventory` on `Data`/`Character`,
not embedded in it. Round-trips exactly through `Load`/`ToData`; zero value
(`Money{}`) is legal and means broke, no separate presence flag. No
consumers yet (no verb reads or writes it) — persistence only, per the
design doc's own deliberately-open question on player visibility. Frank's
read on that question, for whoever picks up visibility next: yes eventually,
but likely UI-grouped under the inventory display on the client side while
staying its own field server-side — same split this wave already built.
Concretely, nothing currently projects it to a client: `session.PublicMember`
(the only existing client-facing character projection) explicitly documents
excluding inventory/private-sheet facts, and there is no self-only
"read my own sheet" verb of any kind yet (not for Wallet, not for HP, not for
Inventory) — so visibility is new surface to design, not a field to add to
an existing one.

**rpg-toolkit#1523 (rpg-project#376) — `equipment.PriceOf` + adventuring-gear
catalog completeness (complete, 2026-09-05).** `equipment.PriceOf(id) (currency.Money,
error)` wraps `ResolveEquipmentDetail` + `currency.ParseCost`. `items.All` now
has all 14 of its declared adventuring-gear constants (Backpack through
Waterskin) populated with real PHB/SRD cost and weight, cross-checked against
two independent SRD sources — previously only the 5 spellcasting-focus items
were populated, so `ResolveEquipmentDetail`/`PriceOf` returned nothing for
any pack-granted gear. Found and fixed a real bug while verifying: `BurglarPack`'s
`Contents` referenced `"hooded-lantern"`, which named no catalog entry
anywhere — `items.Lantern`'s actual ID is `"lantern"` — so that pack's
lantern could never have resolved a price (or an `equipment.GetByID` lookup
at all) even after this wave's other fixes. Corrected in `packs.go`.

**rpg-project#376 — `currency.Money`, D&D coinage arithmetic (complete,
2026-09-05).** New `rulebooks/dnd5e/currency` package: `Money{Copper int}`,
`From{Copper,Silver,Electrum,Gold,Platinum}` constructors, `ParseCost` for the
equipment catalog's `"<int> <denomination>"` cost strings, `Add`/`Sub`
(`ErrInsufficientFunds` rather than a negative result)/`CanAfford`, and a
`Breakdown` (largest denomination first, remainder carried down) for display.
Zero consumers yet — standalone, same shape as `character.AddInventoryItem`
before `Trade` existed to call it. While verifying `ParseCost` against every
real Cost string, found the design doc's own "no compounds anywhere" claim
was wrong (`ammunition.Arrows50`/`Bolts50` were `"2 gp 5 sp"`) and normalized
those two entries to `"25 sp"` (an exact, lossless single-denomination
equivalent) rather than teaching `ParseCost` a compound grammar for two data
points. Also found `weapons.UnarmedStrike` carries an empty `Cost` (correctly
excluded by name, not by a blanket rule, from the "every cost parses" test).
Next: `equipment.PriceOf`, the ~14 missing adventuring-gear catalog entries,
then `character.Data.Wallet` (rpg-project#377 design.md §5).

**rpg-project#369 — `session.Trade`, the first real vendor purchase (complete,
2026-09-04).** A player who has already reached a placed `KindWorld` vendor
through `Interact` can now `session.Trade` for one listed item: `character.AddInventoryItem`
lands it in the buyer's stored inventory (merging into an existing stack by
type/id), `npcs.DecrementVendorStock` spends the vendor's stock (a
`StockModeLimited` row is removed once exhausted rather than left at an
invalid zero — rpg-toolkit#1508), and `encounter.OutcomeTraded` records the
beat. Reuses `encounter.Interact` as-is for the reach/visibility check, so a
purchase carries two beats (`interacted` then `traded`). This wave is
one-directional only — `Give` must be empty, `Receive` exactly one item at
any quantity in stock — and vendor-only: no currency, no selling, no barter,
no player-to-player trade (design.md at rpg-project#370 §6).

**#1450 — toolkit-owned provider-neutral appearance semantics and character
persistence (complete, 2026-09-03).** `rulebooks/dnd5e/customization` owns the
neutral `Appearance`, hair, outfit, and style-selection shapes, including exact
shape/range validation and deep cloning. `character.Draft.SetAppearance` now
requires a nonnil Appearance, validates before atomic deep-copying, updates the
draft timestamp without changing progress, and carries the value through class
changes, DraftData, finalization, Character, Data, and both load paths. Draft
and Character getters return deep copies; malformed persisted Appearance is
rejected through toolkit validation in strict and legacy loads, while nil
nested fields and present-zero colors remain distinct. Style refs remain
opaque and unknown well-shaped refs are accepted; provider membership, defaults,
and rendering resolution remain outside the toolkit.

**#1451 — public session roster identity and customization projection (complete,
2026-09-03).** `rulebooks/dnd5e/session` pins D&D 5e `v0.136.0` and exposes a
read-only `Roster` seam with Session-owned flat public identity and appearance
projection types. Player rows are loaded fresh and strictly through
`character.Load`, authenticated principals must own a current seat, monster
identity comes from session-owned NPC data, and world NPCs remain excluded.
The projection carries exact optional hair/outfit presence and values without
provider validation or defaults, and returns detached output.

The top-level `github.com/KirkDiggler/rpg-toolkit/encounter` module was retired
by rpg-toolkit#1215 after rpg-api moved to `rulebooks/dnd5e/session`. Current
game execution lives in the independently versioned D&D 5e encounter
composition, resolution, and session modules. Actions are now inert shared
`combat/actions.Definition` data: monster factories author definitions,
characters assemble them, and resolution dispatches by typed profile arm.
Executable character/monster action packages and producer-specific resolution
compilers are retired. Older sections below retain the legacy module's delivery
history and must not be read as current support.

**#1458 — a wall is a line, and the pair form is deleted (`rulebooks/dnd5e/encounter`).**
A `dungeonspec` wall is now two picked positions — one of seven per hex, the
six side midpoints and the centre — running in one of twelve directions 30°
apart. Everything else about it is derived: the crossings it blocks, the floor
cells it passes through, and which of those it leaves too little of to stand
in. `walls[].edges` and `doors[].edges` are REFUSED BY NAME, not migrated:
legacy content is re-authored, and the two reference tombs in `testdata` are
re-authored here. `FieldInput` gains `Segments` (the lines, for a client to
draw) and `Sealed` (owned cells nobody stands on); `Atlas` gains both, and
`Atlas.Sealed` is every floor cell nobody can stand on, scenery included,
because region membership stopped implying standable. The geometry that derives
all of this lives in `dungeonspec/geometry.go` and nowhere else — the runtime
is handed the answers and never embeds a hex. `tools/spatial/room.go`'s
corner-rule sight test is the named second customer; that file moves to
`tools/spatial` when it arrives, and not before. Design and plan:
rpg-project#360.

**#1437/#1440 — D&D life-state participation and explicit session Death Saves
(active).** `combat.IsDown` remains the canonical standing answer, not
a complete participation policy. `combat.ClassifyLifeState` combines that answer
with combatant kind plus stabilization and death facts to distinguish conscious,
dying, stabilized, dead, and defeated states. `combat.ParticipationFor` is the
single policy for normal action, death saves, retained initiative, automatic
turn passing, attack targetability, and consciousness: dying and stabilized
characters retain their player turn and remain targets, stabilized characters
auto-pass it, and dead characters and defeated monsters no longer participate.
`combat.PartyDefeated` requires a non-empty player-character party with no
conscious member, so an empty dungeon is not a defeat. The existing
`combat.CanBeAttackTarget(kind, down)` surface delegates through the derived
policy for compatibility with #1418. `Character.ParticipationView` now exposes
only the provider-derived life state and optional detached Death Save progress;
it is independent of feature, condition, equipment, spell, resource, display,
and event-publication surfaces. Full `Character.StatusView` reuses that narrow
projection but remains intentionally strict about its no-magic display catalog,
including rejecting the otherwise loadable Shield spell condition. Encounter
now consumes the richer scheduling/contact assessment, and session maps the
same resolution answer into both legacy Standing and explicit participant
LifeState/DeathSaveProgress. A non-empty player party with no Conscious member
is defeated; while a Dying player still needs saves and a Conscious ally remains,
KeepTurnOrder retains the one-sided bubble. Attack candidates preserve Dying and
Stabilized targets while omitting Dead characters and Defeated monsters through
the provider's AttackTarget fact.

An active eligible Dying character receives a selector-version-v2
`death_save` declaration alongside the independently available End Turn and
blocked normal actions. Execution regenerates/selects before generating a
required host-supplied bounded opaque PresentationID or rolling exactly once.
It saves the returned character before recording the typed Death Save Story,
checks that Record used the pending global sequence internally, and returns the
actor's recipient-local Seq separately. The opaque token and authoritative roll
are shared unchanged by response and every witness. Stabilized/ordinary results
report EndTurn, natural-20 recovery reports KeepTurn, and death reports
AlreadyAdvanced after encounter participation settlement.

**#1366/#1367 — restore the Martial Arts bonus Attack declaration (provider
shipped; session active).** Root D&D `v0.125.1` compiles the previously verified
rule into ADR-0045's inert action model: an eligible unarmored Martial Arts
Attack with an unarmed strike or Monk weapon (Quarterstaff included) banks a
distinct capacity, with Martial Arts taking priority over two-weapon fighting.
Its bonus definition is always the catalog Unarmed Strike, costs one bonus
action plus the grant, and is independent of occupied hands. The session module
now pins that provider and projects the grant through the existing Attack
selector path; API acceptance remains separately tracked by rpg-api#870.

**#1246 — production session combat offers and owner-private status (active).**
The D&D 5e module now gives every live condition a canonical `Ref`, projects
immutable feature/condition/non-magical-resource `character.StatusView` data,
and fails on unknown or conflicting display facts rather than inspecting or
dropping persistence JSON. Its four-build resource catalog is closed by class,
feature key, and canonical name; strict loads reject malformed owner/private
bounds while the legacy lenient loader drops them without normalization. Spell
slots and legacy class resources are excluded; this wave adds no magic system.

The independently versioned session module projects compiled Attack variants
plus Move and EndTurn offers per current turn. Attack selectors hash the complete validated
definition **with its actual cloned SpendProfile**; collision equality uses
RFC 8785-canonical variant bytes. Compilation gathers and strictly preflights one
raw resolution cast, projecting unreadable candidates/dependencies before a
client can select the offer; execution reuses that exact cast without refetching
participants. It also reuses the selected definition, matching cost/readied
sheet, and shared target preflight. Attack/EndTurn require echoed IDs, turn Move requires one, and world
Move requires empty. Unknown, mismatched, unavailable, or target-invalid
selection is `ErrStaleDeclaration` before dice/movement/write/story; omission is
`ErrNoDeclarationID`. EndTurn remains clock-only under the per-verb blocker
matrix, and AttackRef is full `core.Ref.String()` through declaration, response,
and typed beat. No release version is predicted here; merge/tag publication
remains the repository release process.

## Historical top-level encounter delivery record

**#897 — Dungeon YAML v0.4 Wave A canonical region floor (2026-08-09).**
`dungeonspec.CompileDungeon` now compiles complete standalone Draft/Strict
candidates and returns exact field records separately from Go infrastructure
errors. Canvas omission/`bounds` preserves the rectangle; `regions` compiles one
canonical union mask, complete floor/void envelope, optional derived entrance,
and semantic-region containment projection. The exact mask/envelope persist in
`SpaceData` and rebuild a masked room used by placement, pathing/movement, LoS
and fog. Running encounter reload validates its started snapshot and never
consults later authored source. See ADR-0035 and the encounter component doc.

**#880 / draft PR #881 — Dungeon Builder authored-edge Phase 2B (2026-08-04).**
`dungeonspec` compiles strict dungeon-scoped `walls: [{from, to, kind}]` into
normalized absolute pointy-top odd-q offset `[column,row]` `AuthoredEdge`
records (never even-q or axial); the [rpg-project specimen authority](https://github.com/KirkDiggler/rpg-project/issues/175#issuecomment-5162198168)
and its [coordinate erratum](https://github.com/KirkDiggler/rpg-project/issues/175#issuecomment-5175642013)
remain the source for examples. `InitDungeon` persists stable closed/unlocked
authored `DoorData`; every rebuild registers authored solids and closed doors as
undirected `tools/spatial` boundaries that block movement+LoS without occupying
either endpoint, while an open authored door registers no blocker. The edge
invariant rejects legacy wall-cell geometry and non-authored closed DoorData at
an endpoint (including AddDoor / persisted snapshots), but leaves ordinary
props, monsters, starts, and spawns legal to share and independently block an
endpoint. `OpenDoor` uses the existing event/reveal/memory path from either endpoint; reload
preserves its open state, and `AttemptUnlock` remains `ErrDoorNotLocked` because
#179 authored doors are never locked. `DescribeEdges` and viewer knowledge now
share one sorted effective source with live door state: generated records retain
their source endpoint orientation, while authored records keep one normalized
identity indexed at both endpoints; `DescribeGeneratedEdges` remains a strict,
generated-only diagnostic. Sparse player/NPC requests inspect every
requested-direction in-grid ray cell and a canonical unordered-pair ray for
boundary crossings; malformed/out-of-grid rays fail closed. The runtime-only
D&D 5e monster perception seam carries an optional traversal predicate plus a
finite search limit, allowing encounter to bound A* to its room and reject both
cell blockers and authored boundaries while nil preserves old rulebook behavior.

Nested requirements use branch pseudo-versions only — no `replace` or
`go.work`. Eventual release order is `tools/spatial` tag → `rulebooks/dnd5e`
tag pinned to that spatial tag → `encounter` tag pinned to both published tags
→ API consumer pin. Draft stays open: no merge or tag until the provider loop
is complete.

**#757 — the walled room: SpaceData, wall-aware LoS, wall-blocked movement,
inline combat entry, spawn engine unblocked (2026-07-13).** Toolkit half of
"The Dungeon" wave 1 (design: `rpg-project/ideas/the-dungeon/design.md`).
Encounters gain a real room: `Data.Space *SpaceData` snapshots wall geometry
(built at `Encounter.InitRoom`, reconstructed on
every `LoadFromData` — a replay, not a re-roll). `perception.VisibleHexesAt`/
`CanSeeAt` take a `room spatial.Room` and exclude wall-blocked hexes via
`room.IsLineOfSightBlocked` (nil room = unchanged pure-radius behavior).
`Move`/`applyNPCMovementSteps` truncate a requested path at the first
`room.CanPlaceEntity`-rejected hex. `checkCombatEntry` (combat.go) mirrors
`checkEncounterEnd`'s self-transition at combat's other edge: a
player-monster visibility pair forming while `ModeFreeRoam` flips the
encounter to `ModeTurnBased` inline at the `Move`/`AddMonster` mutation
sites, reusing `SetMode` rather than duplicating its initiative-roll +
event-publish logic. The room generator and spawn engine this entry wired
were later deleted as unused (rpg-toolkit#3121). See
[encounter.md](architecture/components/encounter.md#walled-rooms-wall-aware-los-and-inline-combat-entry-rpg-toolkit757).
Zero proto/contract changes — rpg-api (Space.Walls projection, spawn-engine
wiring at StartEncounter) and web (wall rendering) wave-1 steps follow in
separate PRs/repos.

**#750 — isPlayerCombatant honors hydration, not just the flat AC/DamageDice
snapshot (2026-07-11, branch fix/combat-gate-hydration).** `isPlayerCombatant`
(`encounter/combat.go`) gated TakeAction on `MaxHP > 0 && AC > 0 && DamageDice
!= ""` regardless of whether the seat was hydrated — but the real
`Dnd5eCombatResolver` (rpg-api) ignores that flat snapshot entirely once a seat
carries `DataJSON`, driving damage off the held `*character.Character`'s real
equipped weapon instead (`Character.WeaponForActionRef`). The flat snapshot
only feeds the stand-in fallback for an un-hydrated seat. This stranded any
host that hydrates real characters but has no honest value to offer for a
precomputed attack-bonus/damage-dice field — rpg-api's lobby `StartEncounter`
seeds real HP/AC from the stored character but has no rules-legitimate way to
also invent AttackBonus/DamageDice/DamageType (not stored fields; derived at
attack time). `isPlayerCombatant` (now an `*Encounter` method) treats an
ACTUALLY HELD seat (`e.heldCharacter(...) != nil`) as sufficient on its own —
deliberately NOT `len(DataJSON) > 0`, since DataJSON being set on a
`PlayerInput` means a seat carries rehydratable data, not that it has been
hydrated: `New()`+`AddPlayer` never hydrate, only a `LoadFromData` round-trip
does (Copilot review catch on #751). The flat-snapshot check remains the gate
for un-hydrated seats (devseed-style fixtures, tests without a character
store). Consumer-side proof: rpg-api#635.

**#714 — encounter Move verb enforces + spends the movement budget
(2026-07-02, PR #720).** `Encounter.Move` had no economy accounting at all (its
own doc said "Slice scope: no action economy") — `movement_remaining` never
decremented and a second move landed in full after the first was already spent
(live playtest: 40ft on a 30ft speed). Move now, for an in-combat hydrated
mover, pre-checks the requested path's cost (hex-distance × 5ft) against
`MovementRemaining` before any per-step chain runs (over budget →
`ErrInsufficientMovement`, no mutation), spends the *actual* traveled distance
via `character.ExecuteAction(Move, Distance)`, and pushes a `TurnStateChanged`
with the new budget (Inv 12). `character.executeMove` gained a `Distance` arg
and rejects non-positive distances. Also added `MoveEvent.From` (true origin —
`Path` is destinations-only). Spans two modules (`rulebooks/dnd5e` char-pkg +
`encounter`). Deferred: player wire moves carry `actualPath:[from,to]` only vs
NPC hex-by-hex — budget math is granularity-independent, so this is an rpg-api
follow-up, not a toolkit gap.

**#704 (TakeAction wave) — encounter pushes TurnStateChangedEvent on
turn-state/economy mutation (2026-06-01, ADR-0033).** Closes the push-refresh
gap (North-Star Invariant 12): the encounter now emits a `TurnStateChangedEvent`
through the broker on turn start and every action taken, carrying a
rulebook-agnostic snapshot (economy + flattened menu) built from
`ActorTurnState`. Audience is the actor's controlling player; the post-action
push shares the causing action's correlation id (Inv 8), turn-start carries
none. rpg-api projects it onto the proto `TurnStateChanged` (envelope field 45).
Registered in the broker codec; real-path tests prove the push fires on
non-attack, attack, and turn-start.

**#697 (TakeAction wave, event-faithfulness PR) — encounter event spine:
causation + game-event time + resolved-action event (2026-06-01).**
Added `OccurredAt()` / `CorrelationID()` / `Stamp()` to the `EncounterEvent`
interface (single-sourced on an embedded `eventMeta`), made `Broker.Publish` the
single game-event-time stamp authority via an injected `core.Clock`
(`NewBrokerWithClock`; default `SystemClock`, tests use `FixedClock`), and added
the first-class `ActionResolvedEvent` (`action_ref` + `economy_consumed`).
Attack resolution now publishes a correlated `ActionResolved → AttackResolved →
DamageDealt` group sharing one correlation id. See ADR-0031. This is the FIRST
of two separable #697 PRs. Proto mirror (new `ActionResolved` oneof variant +
`occurred_at`/`correlation_id` on the envelope) is the dependency-ordered
follow-on before rpg-api un-suppresses.

**#697 (TakeAction wave, menu/economy unification PR) — in flight on
`feat/697-takeaction-menu-economy` (2026-06-01, ADR-0032).** The SECOND #697
chunk: deleted the `ref.ID == "attack"` hard gate in `combat_phased.go` — every
non-attack ref now delegates to the held character's own engine
(`character.ActivateAbility` / `ExecuteAction`), no ref special-cased. Turn-start
economy seeding moved into the engine (`character.StartTurn` on the held
character at each turn boundary), removing the rpg-api `ActionEconomyData{1,1,1}`
injection (Invariant 2). `Encounter.ActorTurnState` exposes the two-level menu +
economy as toolkit domain types, each entry carrying an `EconomySlot` +
`TargetKind`. Attack is now a citizen of the two-level economy (drives
`ActivateAbility(attack)` + `ExecuteAction(strike)` on the held character) and
the resolved-action event carries the actor's real submitted ref. Found + fixed a
rules gap: `executeUnarmedStrike` now spends the bonus-action slot (the Monk
Martial Arts bonus strike costs a bonus action). Goal behavior proven on the real
broker path: a Monk takes an action (Attack) and a bonus action (Martial Arts
unarmed strike), both economy slots decrement. Spans two modules
(`rulebooks/dnd5e` char-pkg + `encounter`) — char-pkg tags before the encounter
module requires it.

**#689 — encounter owns combatant hydration via the LoadFromData cascade
(2026-05-30, cross-repo unit with rpg-api#582; NOT yet merged).**
`Encounter.LoadFromData(ctx, ...)` now cascades into each combatant's own
`LoadFromData` (players from new `PlayerData.DataJSON`, monsters from
`MonsterData.DataJSON`), holds the runtime entities as `combat.Combatant`, and
applies their conditions to the bus exactly once — the source-level cure for the
#684 "modifier ID already exists" double-subscribe class. Resolvers receive the
held entity (`AttackInput.Attacker/Defender`, `MovementStepInput.Mover`) and
never re-load; `EndTurn(ctx, ...)` emits the dnd5e turn-boundary on the bus so
held conditions reset with no re-load; `ToData()` cascades held state back.
Breaking: `ctx` on `LoadFromData`/`EndTurn`/`New`. Bumped `rulebooks/dnd5e` to
v0.59.0. See ADR-0030 + journey 050. The host (rpg-api#582) wires against a local
replace; toolkit PR ships a real tag at the end of the unit.

**Wave 2.11d toolkit half landed (PR #656, 2026-05-14)** — opt-in player
reactions through the v2 stack. Toolkit ships the SDK surface; rpg-api
integration and web halves are next.

What landed on the toolkit side:

- `combat.AttackContext` is now pure data (eventBus/roller removed;
  `AbilityMod`/`AbilityUsed`/`IsOffHandAttack` exported). JSON
  round-trippable so the host can persist it across the player-reaction
  RPC gap.
- `combat.ApplyAttackOutcomeInput` carries `EventBus` + `Roller`
  directly (symmetric with `ResolveAttackHitInput`). `EventBus` required;
  `Roller` defaults.
- `combat.PostAttackRollChain` typed chained-topic published in
  `ResolveAttackHit` after `wouldHit` computation — Shield's predicate
  subscribes here.
- `encounter.PhasedCombatResolver` interface (optional extension to
  `CombatResolver`); `Encounter.TakeActionPhased` + `CompleteTakeAction`
  are the canonical orchestration entry points.
- `Encounter.Data.PendingReactionPrompts` is the persistence shape between
  phase 1 and phase 2; `encounter/events.InputRequiredDeliveredEvent` is
  the single-viewer audience SDK event the translator reads to build the
  proto payload.
- NPC pause-on-reaction via `errNPCPausedForReaction` sentinel +
  `IsNPCPausedForReaction(err)` helper for orchestrators.
- Two new conditions in `rulebooks/dnd5e/conditions/`: `OpportunityAttack`
  (MovementChain subscriber) and `Shield` (PostAttackRollChain
  subscriber). JSON round-trip pattern is now exercised by 4 conditions.
- Known follow-up: issue
  [#657](https://github.com/KirkDiggler/rpg-toolkit/issues/657) tracks the
  HOST CONTRACT smell on `PendingReactionPrompt.AttackContextJSON` (SDK
  trusts host to populate; resolver-supplied serializer is the proper fix).

**Encounter SDK walking skeleton (#622)** — Phase 2 Slice 1 of v1alpha2,
landed earlier. New top-level `encounter/` module with subpackages `core`
(IDs + spatial primitives), `events` (sealed taxonomy + AudienceSet),
`perception` (projection functions). Sealed `EncounterEvent` interface
(AWS v2 SDK marker pattern). Process-scoped `Broker` over a pluggable
`Transport` (InMemoryTransport; Redis/Kafka are future). Transient
`Encounter` aggregate with `Move` and `OpenDoor` verbs,
`ToData`/`LoadFromData` persistence, `SnapshotFor` for stream snapshots.
Stub Manhattan-radius LoS in `encounter/perception/`; real LoS is a
future slice. **Superseded 2026-07-13 by #757** — see the Active work entry
below: `VisibleHexesAt`/`CanSeeAt` now take a `room spatial.Room` and are
wall-aware when one is supplied; the pure-radius behavior remains the
fallback for a nil room (every encounter with no `Data.Space`).

Earlier active state: no open PRs as of 2026-05-02; last merge was PR #609.
A large number of stale remote branches remain (40+) from earlier
exploratory work. They are not merged and likely not resumable as-is.
See "Paused / on hold" below.

## Recently landed (last 30 days, highlights)

- **A condition on who receives a giving (rpg-project#1949, call 27a).** `status.Apply` gains `Only`, an `effects.When` over the closed set of recipient facts `status.OnlyFacts()`. Today that set holds one fact, `recipient_ally`: the giver's stance toward the recipient, asked only `yes`. A recipient with no answer is left out (`Covers`), and the giver always receives. A fact or value outside the set, an empty Only, or a condition on a giving to `holder` is refused in words. Song of Rest gives `rest_song` only to hearers on the singer's side, and its row says so. The rulebook declares; resolution answers per recipient (unknown and neutral are not allies) in its next bump. Only `song_of_rest` of the 69 statuses moves. Run record: `rulebooks/dnd5e/knowledge/runs/2027-01-02-a-condition-on-who-receives-a-giving.md`.
- **Targeted is a spell naming its holder; refusals speak the form they were written in (rpg-project#1949, call 25a; rpg-toolkit#3324 review).** Words and docs only. "When a spell names it as a target (not when it is only caught in a spell's area)". The `status.Targeted` godoc says what a caught creature's statuses do hear (its save, with no spell fact; damage; given), and that no "caught in an area" moment exists yet. A left-out `whom` is told `"$leader"` in a shape and `"given leader"` in an author's words. `"Giver"` is told "write it giver". The whom label names the ids it cannot reach. All 69 rulebook statuses are byte-identical. Run record: `rulebooks/dnd5e/knowledge/runs/2027-01-01-targeted-is-named-and-refusals-speak-their-form.md`.
- **A compulsion's act set is a read, and its refusals say what the author wrote (rpg-project#1949; rpg-toolkit#3323 review).** `status.CompelActs()` hands out the closed act set as a copy, so resolution can guard that every act has an arm. `Compelled.Check` is pinned at the giving and at the load. A word hole answering nobody is refused as "compelled to $word by nobody"; a `given leader` left out at the giving as `is compelled by "given leader", and this giving gives no leader`; a `whom` of `Giver` is refused as not lower-case, never read as a creature. Run record: `rulebooks/dnd5e/knowledge/runs/2027-01-01-a-compulsions-words-and-its-act-set.md`.
- **One rule for a compulsion's shape (rpg-project#1949, call 21b; rpg-toolkit#3321 review S1).** `status.Compelled.Check` is exported and is the one reading of a compulsion, used by `Game.Check`, at the giving and on the author's path, and for a driver to call on what it is handed. The act set is closed and named (`status.CompelGrovel`, today the only one); an act needs its `by`; a walk word (approach, flee, turned) needs its direction. So the three shapes that loaded and were refused only at the turn are now refused where they are written: `{word: dance}` ("not an act this rulebook carries out"), `{word: grovel}` with no `by`, and `{word: approach}` with no data. A saved compulsion naming an unknown act no longer loads. An author's `compelled` change takes an optional `whom` (giver, a creature's id, or `given <name>`) and says it; the word stays held back. Resolution's next bump calls `Compelled.Check` and deletes its copy, `checkCompulsion`. Run record: `rulebooks/dnd5e/knowledge/runs/2027-01-01-one-rule-for-a-compulsion.md`.
- **A level's answers are judged together (rpg-project#1949, call 20a).** Expertise is judged over the sheet the rest of the level leaves: the class's and the chosen subclass's rows, and the level's other answers. So at bard 3 Expertise may name a skill the College of Lore gives in the same answers, in any order. What no answer gives is still refused in words ("Expertise needs a skill you are proficient in: Nature is not one"), and an expertise never rests on itself. Creation already judged expertise over the whole draft; it now goes through the same judge (`expertiseRefusal`), so a rogue naming one skill twice for Expertise at 1, which creation took before, is refused as a level refuses it. This is special to expertise, the one answer that reads another answer's proficiency; it is not a general solver. The Expertise question offers no options (a count and a label), so a client cannot yet show which skills are proficient or grey the rest with a reason. Run record: `rulebooks/dnd5e/knowledge/runs/2027-01-01-a-levels-answers-are-judged-together.md`.
- **Overlap ranked by potency, `PotentBy` (rpg-project#1949, `mechanics/effects`).** An Overlap status may name a given value its copies are ranked by. Every copy is held and the most potent answers: whole numbers by value, dice by average, and on a tie the later copy (the PHB errata, remembered, one line to flip). When the answering copy ends, the next most potent takes over, firing nothing. A number against dice, a missing value, a non-finite or oversized value are refused in words, and Take refuses such a giving. `Held.Outranks` says whether a giving would answer. Overlap without `PotentBy` is unchanged. The rulebook needs `potent_by` in its decode before `rest_song` uses it; no Again switch changes, and its compiler should hold a `potent_by` hole to one kind so Take's new refusal (a number against dice) cannot come after a door has paid. Run record: `mechanics/effects/knowledge/runs/2026-12-31-overlap-potent-by.md`.
- **Song of Rest plays, rulebook half (rpg-project#1949).** The character's short rest asks its held statuses `status.HitDice` when at least one hit die is spent; each answer is a line of the healing's calculation named by its status and sourced to its giver (a bonus's dice and amount, then a scale over the whole). `short_rest_finished` is declared. `rest_song` carries the bard's die, answers `hit_dice`, ends when the rest is finished or on a long rest, and lasts 600 rounds as data; a second song keeps the first (a "keep the greater" `Again` mode is a `mechanics/effects` PR). `song_of_rest` gives it on the bard's `short_rest` to the event's `hearers` part, the die by bard level through the new `Apply.WithBy`. At resolution's next dnd5e bump every bard at level 2+ is refused a short rest (`ErrBadStep`, "names \"hearers\", who is not here") until that bump fills `hearers` and hears `short_rest_finished`. Durable's per-die floor has no answer yet. Run record: `rulebooks/dnd5e/knowledge/runs/2026-12-31-song-of-rest-plays.md`.
- **A monk weapon takes the Martial Arts die when it is higher (rpg-project#2036, dnd5e half).** `status.Use` gains an at-least die (`DiceAtLeast`, stepped by `DiceAtLeastBy`), and `Use.DamageDice(own)` decides in one place the dice a weapon rolls under a Use, in two stages: a replacement `Dice` is the weapon's normal damage, then the at-least die is rolled instead when higher (by average; a tie keeps the normal damage), so a monk's Shillelagh club is held to the Martial Arts die. `UseOf` keeps the two side by side, folds two at-least dice to the higher, and keeps two different replacements a conflict. A missing number is `status.ErrNoNumber`. Martial Arts says it in one effect for the unarmed strike and every monk weapon. The higher die is the default; the rule's choice is the player's (rpg-project#2041). Nothing changes at levels 1–3. Resolution's `wieldedAttack` honours it at its next dnd5e bump; until then it ignores the new field, so nothing is replaced that should stay. At that bump, resolution's `wieldAll` refuses one attack (not the sheet) on `status.ErrNoNumber`.
- **One judge of a category pick, and the creation review's smaller findings (rpg-project#2046).** The top-level category requirement (`choices.EquipmentCategoryRequirement`, `Requirements.EquipmentCategories`) is deleted: no content produced one, and a bundle option's `CategoryChoices` says the same thing. `choices.BundlePicksRefusal` judges a bundle's picks (the count, then each category choice through `CategoryPickRefusal`) for an answer as set and a bundle as saved, so a saved bundle reads "Club is not offered" instead of its ids. Expertise in a skill the character lacks reads "Expertise needs a skill you are proficient in: Intimidation is not one", still at finalize. A half-elf's open skill pick is held to the skill catalogue (`There is no skill called ""`). An empty answer nothing asks reads as unasked. Session's next dnd5e bump drops its loop over `EquipmentCategories` (`session/next_level.go`).
- **A saved equipment record is judged whole (rpg-project#2052).** `choices.BundleRecordRefusal` is the one judge of a bundle's record, answered or saved: the option's items exactly, in order, then its picks (through `BundlePicksRefusal`). A record short of its kit, with an item swapped, or with ids after a kit that takes no picks is refused as "Chain mail is Chain Mail, and this choice holds Chain Mail, Plate Armor, Plate Armor"; picks sent with such a kit as it is answered are refused the same way, not dropped. `compileInventory` judges each record itself and returns the refusal, so no saved record panics `ToCharacter` (the unknown option, the short record and the unknown id panics are gone; the panics left are on rules data). A tool refusal names the first pick given, as a skill refusal does. A recorded answer must be asked by its OWN source (`choices.NotAskedBySource`, replacing the cross-source `Unasked` at creation). The class asks its level-1 ids, the subclass the ids it adds, the race and subrace their ids together, and the background its own. So a class record saved under the background, or a background's under the class, is refused as "Your background does not ask you to choose equipment: Chain Mail" at both doors. `compileInventory` returns that refusal rather than dropping the record. Before this, the items vanished and a Knowledge cleric's domain skills lost their expertise. Not walked: a record whose category contradicts its requirement in other ways, and the level record (`Data.Levels`), which is not re-judged on load. `refs.Rules.Untrained` is deleted. Four loops pick a refusal's words in map order outside creation: `feature_options.go`, `status_view.go`, `load.go` and `equip_price.go`. None needs an issue, because none can be reached with two bad things in one request.
- **The sheet says what its own worn gear imposes on a check (rpg-project#2043).** `Character.CheckImposed(checks.Check)` names the worn armour as a disadvantage source when its own `StealthDisadvantage` is set and the check is Stealth; `Monster.CheckImposed` answers nothing (a stat block's gear is inside its numbers). `Character.SkillChecks()` gives each skill its modifier, training and imposed sources, the provider answer for a skill row. Resolution joins it on the check door and the gate (`checkSheet` gains the method). Named, not built: armour worn without proficiency (it will answer on the same `checks.Check`); `skill` as a status when-word.
- **A race's and subrace's weapon and armour training reaches the sheet (rpg-project#2088).** The Dwarf has Dwarven Combat Training: battleaxe, handaxe, light hammer and warhammer, each a grant of one weapon (`weapons.Weapon.CoveredBy`). `races.Training` reads the race's `Weapons` and `Tools` and the subrace's `Weapons`, `Armor` and `Tools`; creation's `compileProficiencies` and the judge of a proficiency from two sources both read it. The Rock Gnome holds tinker's tools this way: a Rock Gnome artisan may still pick them, for the item, and holds the proficiency once; a tool question that offers them leaves them out (rpg-project#2089). Before this, no race's training was read: the High and Wood Elf's swords and bows and the Mountain Dwarf's armour were data no sheet held. A proficiency two sources give is held once. `TestRaceTraitsSuite` surveys every offered race and subrace against its 2014 level-1 traits: each is played, a row not in play (with why), or not built (with why), and a not-built trait that becomes built fails until the survey says so. Each subrace's ability increases are applied with its race's (`races.AbilityIncreases`, the one reader: a Hill Dwarf's Wis +1, a High Elf's Int +1), and the Wood Elf walks 35 (`races.Speed`, the subrace row's `Speed`; a Wood Elf monk's Unarmored Movement adds to 35) (rpg-project#2089). The Dark Elf has no row, so it is not offered (`races.Offered`; "Dark Elf (Drow) is not available yet"); the survey lists it as not built. Not built, filed from the survey, each waiting on a question that does not exist: the Half-Elf's two +1s, the High Elf's cantrip, the Forest Gnome's and Tiefling's cantrips, and a Dragonborn's ancestry choice. A Hill Dwarf is born holding `dwarven_toughness`, named by its trait row (`races.Trait.Status`): a status that raises the hit point maximum by her character level, read the way Draconic Resilience raises it by sorcerer levels, so a level taken raises it again and the stored base never holds it.
- **Creation refuses a subrace of another race and an answer with nothing chosen (rpg-project#2038).** `SetRace` and creation refuse a subrace whose `ParentRace` is not the race ("Wood Elf is not a subrace of Dragonborn"). `choices.NothingChosen` refuses an answer that selects nothing, at creation and at a level ("Your race's choice of a language has nothing chosen"), so none is written into the level record. `races.Race.Name` names the nine subraces. The class-answer refusals through `SetClass` (an unknown equipment choice or option, the wrong number of bundle picks, a subclass choice not declared or answered twice) speak player words, and a category pick is judged in one place, `choices.CategoryPickRefusal`. Known: the race data has no Dark Elf entry under the Elf.
- **A versatile weapon with the other hand empty rolls its versatile die by default (rpg-project#2023).** The attack assembly decides the grip from the character package's one reading of the other hand (`character.otherHand`): a versatile weapon beside an empty hand (no weapon, no shield, nothing held) is wielded in two hands, so a longsword rolls 1d10; anything there keeps it in one hand at 1d8. This is the default, not the rule: the rules give the grip to the wielder, and the default costs a Dueling fighter with a versatile weapon and no shield their +2 (1d8 + 2 became 1d10). The wielder's choice is rpg-project#2041, not built. `AssembleAttackInput.TwoHanded`, a flag no caller set, is gone. The sheet's main-hand damage reads the pools the attack rolls, so the two cannot disagree. Great Weapon Fighting (hands: two) applies to a versatile weapon in two hands. Resolution's `statusOtherHand` still reads the other slot itself (on rpg-project#2041). Integration sprint, at the re-pin of this module: resolution fails 3 tests (the Shillelagh precondition; `other_hand: empty` left out under a two-handed grip; a longsword's d8 now 10) and session 20 (seven healing scenes whose setup blow is a longsword; the attack story; the conceal fight; the warhammer facts; nine react-window tests; one offer-window test). Gap: rpg-project#2036 (a monk weapon never takes the higher Martial Arts die).
- **The last refusals that showed an id speak player words (rpg-project#2022).** An item picked inside an equipment bundle that the bundle does not offer now reads "Club is not offered" (or `There is no equipment called "x"`) through `choices.EquipmentNotOffered`, the same sentence as every other refused answer. An answer given more than once reads "Fire Bolt is chosen more than once" (`choices.chosenTwice`), for a cantrip or a spell repeated in one choice and for a bonus cantrip that repeats another choice's.
- **A death save says it rolls no ability (rpg-project#1994).** The death save's `save` event states `ability: none` (`status.NoAbility`) beside `seen: no`. A held status whose When reads `ability` is refused by it rather than left depending on a missing fact. Fixed here: a dying creature holding dodging could not make a death save (`resolution: death save for "death-save-hero": resolution: a held status cannot answer: death-save-hero's dodging cannot answer "save": ability is missing`), and the same was true of raging (`{ability: str}`; `…raging cannot answer "save": ability is missing`). Both now resolve (`TestADyingCreatureHoldingDodgingMakesADeathSave`, `TestADyingCreatureHoldingRagingMakesADeathSave`). In play, dodging ends at its holder's turn start and raging at 0 HP, so the change a player sees is for an authored status that reads a save's ability and outlasts a turn. A When may name `none` (an author writes `no ability`); only an event built outside the save door states it, since the door states one of the six. Every other save or check event states its ability: the door's saves and checks, and a contest's carrier.
- **Barbarian 2 gives Danger Sense (rpg-project#1989).** The barbarian's level 2 row gives the Reckless Attack feature and the `danger_sense` status: advantage on a Dexterity saving throw when she sees the creature the save came from (the save's `seen` fact, rpg-project#1988). Three departures from 5e: a trap or an authored place is no creature, so its save says `seen: no` and Danger Sense does not apply; deafened is not checked (no deafened status exists); incapacitated is not checked (no such subject or facet, rpg-toolkit#1963). Blinded needs no check: a blinded barbarian's saves say `seen: no`. The refusal when the sight cannot say is under Known rough edges.
- **A saving throw says whether the saver sees its source (rpg-project#1988).** The `save` event a held status hears carries `seen`, defined as whether the saver sees the creature the save came from: the caster of a spell, the attacker of an on-hit save, whoever gave the status that asks the save (a turn-end save on a status another creature gave her), the holder of an ungiven status that asks someone else (Wrath of the Storm's cleric, asking her attacker), or the maker of a place a spell opened. It is yes when the saver can see that creature and no when she cannot (a blinded saver, a wall between them). It is also no when no creature but the saver is behind the save (a host-raised `NewSave`, a bare `RollSave`, her own ungiven status asking her, a death save) and when a place is (a trap or a place an author put in the room; a place is no creature). The answer comes from the call's sight (`gamectx.Visibility`), the same answer an attack frame reads. See the rough edges below.

- **Two-chamber generator: region tags, entrance cell, connectivity by construction (rpg-toolkit#804, 2026-07-19).** Wave 2 slice 2's toolkit leg (single-module, `encounter` only). `Encounter.InitTwoChamberRoom` builds two chambers in ONE continuous `Space` (design doc Fork 1 — chambers are a cheap region tag, not separate `spatial.Room`s), joined by a single plain door via the existing Slice-1 door machinery (rpg-toolkit#790, unchanged). Connectivity from the entrance through the door into chamber 2 is guaranteed BY CONSTRUCTION, not validated after the fact — the hard guarantee comes from `RandomPattern`'s own margin confinement (no wall ever touches the outer 1-2 cells of a chamber, for any seed), which the entrance and door-adjacent cells sit on; `PatternParams.Safety.RequiredPaths` is an additional interior reservation, not itself airtight against discretization edge cases. New `SpaceData.Regions`/`SpaceData.Entrance` fields carry the per-chamber tags and spawn-anchor cell downstream. Also closes both owed sweeps from PR #791's gate note: a permanent `InitRoom→AddDoor→ToData→LoadFromData→still-blocks` regression test, and a co-located door+wall dedup test. See [encounter.md](architecture/components/encounter.md#two-chamber-generator-region-tags-entrance-cell-connectivity-by-construction-rpg-toolkit804).
- **Arcade recovery retired; first-admission normal LongRest implemented (rpg-toolkit#1365, #1396).** The published root D&D rules provide `Character.LongRest` as the single recovery meaning, the published resolution provider exposes the strict record-in/record-out operation, and Session now persists that rest on a character's first-ever admission before placement. The parallel persisted-data launch reset is gone. The thin rpg-api consumer that removes its old launch reset and adopts the new Session release is still pending; no Session tag is named here because CI mints it only after this change merges. Existing consumers remain on their pinned providers until they deliberately advance. See [encounter.md](architecture/components/encounter.md#cross-encounter-recovery-arcade-recovery-retired).
- **TPK ends the encounter; mid-turn unconscious economy hole closed
  (rpg-toolkit#772, #781, #782, 2026-07-18).** `checkEncounterEnd`
  (death.go) had exactly one predicate — `len(data.Monsters)==0` — so
  player death never fed into it: a solo PC's confirmed death (3 failed
  death saves, or the non-hydrated instant-death fallback) left the
  encounter running forever, looping the corpse's turns (#772, confirmed
  live 2026-07-18). `publishPlayerDied` is now the single chokepoint for
  every player-death path (the `CharacterDied` bridge and the non-hydrated
  fallback both funnel through it); it marks the new `PlayerData.Dead`
  field and re-evaluates a second `checkEncounterEnd` predicate
  (`allPlayersDead`), publishing `EncounterEndedEvent{Reason:"tpk"}` — no
  wire/proto change, `Reason` was already a bare string and `"tpk"` was
  already pre-declared as a future value in the event's own doc comment.
  Keyed on CONFIRMED death, not mere unconsciousness, so the death-save
  mechanic still gets to matter for the last conscious player (a nat-20
  revival isn't preempted). Wiring TPK detection into the turn-start
  death-save-roll chain surfaced a reentrancy hazard: `checkEncounterEnd`
  can now fire *synchronously inside* `seedActorTurn`'s own
  `TurnStartTopic` publish — all three `seedActorTurn` call sites
  (`EndTurn`, `SetMode`'s first-actor seed, `seedActiveActorIfUnseeded`'s
  LoadFromData catch-up) now bail out once `Mode == ModeEnded`, closing a
  latent panic in `SetMode` (`e.data.Initiative[0]` indexed after the seed
  call, on a slice `checkEncounterEnd` can null out) and a bug where the
  code would otherwise re-seed a full economy that immediately undid
  `checkEncounterEnd`'s own `ExitCombat` cleanup.
  **#781 has two independent windows, both closed here.** First pass only
  fixed the CURRENT-turn window: `applyUnconsciousOnZeroHP` now zeroes the
  rest of a just-downed *active* actor's turn economy (reusing
  `char.EndTurn`) when the HP-zero transition happens mid-turn (e.g. an
  opportunity attack triggered by the player's own `Move`) — without it, a
  mid-turn drop left an already-seeded economy spendable, letting an
  unconscious player still land an attack. A gate review caught that the
  premise behind that fix — "turn-start seeding already zeroes a downed
  player's economy correctly" — was FALSE for any player downed by real
  combat damage (as opposed to a fixture that synthesizes `HitPoints:0`
  directly into `DataJSON`, which is all the pre-existing
  `turn_economy_downed_test.go` coverage ever did): `seedActorTurn`'s
  downed-actor gate reads `char.GetHitPoints()`, and neither
  `applyAndPublishNPCOutcome` (combat_phased.go) nor `applyCapturedDamage`
  (npc.go) — the two sites that mutate a player's HP on NPC-inflicted or
  Move-OA damage — ever called `char.ApplyDamage` on the hydrated
  defender; only `PlayerData.HP` got updated. So a combat-downed player's
  held character kept reporting its stale pre-damage HP, and
  `seedActorTurn` re-seeded a FULL 1/1/1/30 economy on every turn AFTER
  the knockdown, not just the one this paragraph's first fix covers — the
  actual shape of "landed a killing blow while unconscious" and "full
  economy one round, zero another." Second pass (rpg-toolkit#784, same
  PR): `applyUnconsciousOnZeroHP` now also does a one-time HP correction —
  applies `char.GetHitPoints()`'s own (stale) value back to itself via
  `char.ApplyDamage`, landing exactly at 0 — right before the Unconscious
  condition is applied, the single existing chokepoint every player's
  `>0`→`0` transition already funnels through. Verified this doesn't
  regress the nat-20 revival window (`onHealingReceived`'s `+1` now lands
  on a truly-zero base instead of a stale nonzero one — a strict
  correctness improvement) and doesn't double-count against any other
  sync path: `Combatant.ApplyDamage` has exactly one caller anywhere in
  the rulebook today (`combat.DealDamage`, damage.go), which itself has
  zero callers anywhere — dead code. Neither the legacy `ResolveAttack`
  nor the phased `ResolveAttackHit`/`ApplyAttackOutcome` (what
  `combat_phased.go` and the Move-OA capture path actually dispatch
  through) ever touch a hydrated defender's HP. **#784 is only partially
  closed by this**: the fix is knockdown-transition-only — damage that
  does NOT down a player (20 HP → 5 HP) still leaves `char.hitPoints`
  stale until a knockdown or a reload; general per-hit sync, and the
  monster-side equivalent, remain open on #784. New regression coverage:
  `TestDownedPlayerViaRealCombat_StaysZeroedAcrossMultipleTurns`
  (turn_economy_downed_test.go) knocks a player down via a REAL `NPCAct`
  hit (no synthesized HP) and checks zero economy + rejected `TakeAction`
  across two subsequent turn-starts, the shape none of the file's other
  tests could exercise. **A third, opposite-direction gap found
  live-testing this wave against a locally-built rpg-api (devseed +
  grpcurl, no browser):** a live playtest reported TPK blocked with no
  death-save progress observed; three independent live reproductions plus
  a new per-RPC-reload toolkit regression
  (`TestDeathSaveRoll_SurvivesPerRPCReload_ViaRealEndTurn`,
  unconscious_zero_hp_test.go) showed the auto-roll itself firing
  correctly and repeatedly — but building that regression test surfaced
  that `PlayerData.HP` never synced back up after a nat-20 death-save
  revival (`character.onHealingReceived` only ever touched `c.hitPoints`),
  so a revived player's snapshot stayed stuck at 0 HP / "still
  unconscious" forever even though the character had genuinely revived
  server-side. Fixed by a new permanent bridge,
  `subscribeHealingReceivedBridge` (death.go, same lifetime shape as
  `subscribeCharacterDiedBridge` et al.), applying `HealingReceivedEvent`'s
  own `Amount` directly to `PlayerData.HP`. Deliberately NOT "trust
  `char.GetHitPoints()` wholesale at sync time" — tried first, reverted
  after it regressed `TestAliveActivePlayer_UnaffectedByFix` by
  overwriting a correct, freshly-damaged `PlayerData.HP` with #784's
  still-stale `char.GetHitPoints()`. See
  [encounter.md](architecture/components/encounter.md#encounter-end-predicate-tpk-rpg-toolkit772-782).
- **ActiveConditions excludes build-time-granted conditions
  (rpg-toolkit#778, 2026-07-17).** #754's `ActiveConditions` was the full
  `GetConditions()` set, unfiltered — mixing genuinely live-activated
  conditions (`Raging`, announced on the broker `ConditionApplied` stream
  via `Encounter.ActivateFeature`) with conditions attached once,
  permanently, at construction (`MartialArts`/`UnarmoredDefense` — Monk/
  Barbarian `Grant.Conditions` — and monster traits like `PackTactics`),
  which are structurally never live-announced. Unfiltered, every Monk's
  snapshot would carry a permanent "MartialArts" badge forever (found by
  the #776 review gate). Verified by call graph — not just current data —
  that `conditions.CreateFromRef` (the factory `Grant.Conditions` entries
  go through) has exactly one caller in the rulebook, so attachment
  mechanism correlates 1:1 with ref identity today; a static, ref-keyed
  exclusion set is therefore sufficient — no per-instance runtime
  provenance marker needed, simpler than either shape the issue proposed.
  `character.StructurallyPermanentConditionRefs()` derives the
  character-side set from `classes.ClassData`/`GetGrants`/
  `fightingstyles.All()` (rulebook-authored data, not a hand-maintained
  literal); `monstertraits.AllTraitRefs()` mirrors `LoadJSON`'s dispatch
  switch for the monster side. A golden-list regression test pins the
  exact derived set so a future class/style/trait addition forces a human
  to confirm the new ref really is build-time-only. See
  [encounter.md](architecture/components/encounter.md#excluding-build-time-granted-conditions-rpg-toolkit778).
- **Snapshot-visible active conditions — toolkit half only (rpg-toolkit#754,
  2026-07-17).** Encounter snapshots carried no projection of a held
  entity's active conditions — a client that (re)connected mid-encounter
  only learned about a condition from the live `StatusApplied`/
  `StatusRemoved` broker stream, never from state; a condition hydrated in
  via `LoadFromData` was mechanically active but invisible (confirmed
  during #752: the leaked raging condition added a damage component with
  no 🔥 badge anywhere). `PlayerData.ActiveConditions` /
  `MonsterData.ActiveConditions` (`[]string` ref lists) now carry this,
  populated by `syncCombatantsToData` from the already-serialized
  `Data.Conditions` blobs `ToData()` produces (not a second
  `GetConditions()`+`ToJSON()` pass — an earlier draft did that and paid
  the per-condition serialization cost twice per RPC, per Copilot + gate
  review) — generic ref extraction via each blob's shared `Ref *core.Ref`
  field, no rulebook type-switch. Monsters included: `monstertraits`
  (Immunity/PackTactics/etc.) become genuine `ConditionBehavior` instances
  once loaded, same as any battlefield condition. **The wire proto already
  has a home for this**
  (`Entity.status_effects`, unpopulated until now) — no proto change
  needed — but rpg-api's snapshot-building code has never read
  `ActiveConditions` or populated `status_effects` from anything (verified:
  `StatusEffect{}` is built in exactly one place, the live
  `translateConditionAppliedEvent` path). This PR proves the fix at the
  `ToData()` level only; the rpg-api-side projection is a separate,
  explicitly-flagged follow-up. See
  [encounter.md](architecture/components/encounter.md#snapshot-visible-active-conditions-rpg-toolkit754).
- **ExitCombat wired at encounter-end — no more stale combat economy
  leaking across encounters (rpg-toolkit#767, 2026-07-16).**
  `character.Character.ExitCombat` — the toolkit's own API for clearing
  `ActionEconomy` back to nil, whose own doc says "call this when the
  encounter ends" — had zero call sites anywhere in rpg-toolkit.
  `ActionEconomy` is a flat, encounter-unscoped field on the persisted
  character that `ToData()`/`LoadFromData` round-trip verbatim, so a
  character who ever finished a fight carried their depleted economy (e.g.
  `movement_remaining: 0`) into every SUBSEQUENT encounter forever — found
  live via Redis inspection in The Dungeon wave 1's closing playtest
  (rpg-api PR #645, commit 759eca9, which added a `StartEncounter`-side
  defensive clear as an explicit backstop, not the fix). `endCombatForPlayers`
  (death.go, `checkEncounterEnd`'s sweep) now calls `ExitCombat` alongside
  the `EndCombat` call #752 already wired there — `checkEncounterEnd` is the
  toolkit's SOLE transition point to `ModeEnded` (`SetMode` explicitly
  rejects it), so this closes 100% of the toolkit's current encounter-end
  surface. At the time this landed, rpg-api's `StartEncounter` backstop
  still mattered for the TPK case (`len(data.Monsters)==0` was the only
  predicate, so a TPK never reached this sweep) — closed by rpg-toolkit#772
  /#782 (2026-07-18), which added the second `allPlayersDead` predicate;
  see the entry above. The backstop itself stays in place regardless — it
  also covers abandoned/disconnected encounters that never reach ANY
  toolkit-side end predicate.
  Scoping `ActionEconomy` to an encounter ID (defense-in-depth against a
  *future* path forgetting to call `ExitCombat`) is deferred to
  rpg-toolkit#773, not part of this fix. See
  [encounter.md](architecture/components/encounter.md#encounter-end-condition-sweep-rpg-toolkit752--action-economy-clear-rpg-toolkit767).
- **InitiativeRolledEvent — the roster on the wire (rpg-toolkit#765,
  2026-07-16).** `SetMode` always rolled `data.Initiative` on the
  FreeRoam→TurnBased flip but published no event carrying it, forcing
  rpg-api to read it back from persisted state on a bounded 15×10ms retry
  (racing the orchestrator's Save, which runs synchronously after the
  toolkit's in-call publish — rpg-api#647) plus a synthesized wire envelope
  that reused `ModeChangedEvent`'s sequence number. `SetMode` now publishes
  `InitiativeRolledEvent{Order []EntityID}`, sequenced between
  `ModeChangedEvent` and `TurnStartedEvent`, published once per transition
  (not re-sent on later per-turn `TurnStartedEvent`s from `EndTurn`). Chose
  a dedicated event over fields on `ModeChangedEvent`: the wire proto
  already models `InitiativeRolled` as its own message, so a dedicated
  toolkit event lets rpg-api delete its special-cased translator branch
  entirely rather than just dropping the repo read from it; `ModeChanged` is
  also generic across every mode pair, and a roster field would be
  meaningless on the TurnBased→FreeRoam direction. See
  [encounter.md](architecture/components/encounter.md#initiative-roster-event-rpg-toolkit765).
- **AddMonster-side EntityAppeared (rpg-toolkit#764, 2026-07-15).** Found by
  the review gate on #762: a monster spawned via `AddMonster` directly into
  an already-visible position started combat (`checkCombatEntry` fired) but
  emitted no `EntityAppearedEvent` — #761/#762 only wired detection into the
  player-Move path. `AddMonster` now publishes `EntityAppearedEvent` for
  every player who can already see the new monster
  (`Encounter.playersWhoCanSee`, combat.go), sequenced before the
  `ModeChangedEvent` it may trigger — same ordering contract as #762. No
  `ProjectVisibilityTransition` machinery needed here (a brand-new monster
  has no "before" state to diff against); not gated on encounter mode, so a
  mid-combat reinforcement/door-spawn still appears even when
  `checkCombatEntry`'s entry-only gate no-ops. Considered folding in
  `npc.go`'s NPC-move-side gap (#637, "same family" per the issue) —
  decided against it: that's a genuine moving-entity problem needing the
  player-sees-player shape of the transition machinery, different mechanics,
  already tracked separately. See
  [encounter.md](architecture/components/encounter.md#monster-visibility-events-rpg-toolkit761-764).
- **Monster EntityAppeared/EntityDisappeared on player moves (rpg-toolkit#761,
  2026-07-15).** Found in The Dungeon wave 1's closing playtest (rpg-api
  #645): `checkCombatEntry` correctly detected a player-monster sightline and
  flipped the encounter to `ModeTurnBased`, but nothing published
  `EntityAppearedEvent` for the sighted monster, so no goblin sprite ever
  appeared client-side even though combat started. `applyAndPublishMove`
  already computed player-sees-player appear/disappear transitions via
  `perception.ProjectMove` + `perception.ProjectVisibilityTransition`; a new
  `Encounter.monsterVisibilityTransitions` (combat.go) reuses the identical
  machinery for the player-sees-monster direction by modeling each stationary
  monster as a synthetic, non-moving `perception.View` at the monster's own
  position carrying the mover's sight range — valid because
  `CanSeeAt`/`VisibleHexesAt`'s wall check treats the two compared positions
  symmetrically for distances below 22 hexes on the current grid (bounded,
  not unconditional: `HexGrid.lerpCube`'s `int()` truncation, tools/spatial
  `hex_grid.go:528`, makes `GetLineOfSight`'s interior-cell set diverge by
  direction starting at 22 hexes — a pre-existing gap, filed as a follow-up,
  not fixed here). Wave 1 sight ranges max out at 10, well under that
  boundary, but a future 120ft darkvision (24 hexes) would cross it. Wired
  into `applyAndPublishMove`, not
  `checkCombatEntry`: the latter's `ModeFreeRoam` gate exists to make
  repeated `Move`/`AddMonster` calls idempotent for the *entry* transition
  only, and would have silently stopped firing appear/disappear events for
  the rest of the encounter the instant combat started — missing the
  ongoing-combat case (a player losing sight of a monster mid-fight by
  moving around a corner) this issue also covers. A monster's published
  `Position`/last-known-hex is always its own fixed hex, never the transition
  hex `ProjectVisibilityTransition` computes (that hex lives on the *player's*
  path and is meaningless for where to draw a stationary entity). Scope: the
  player-move side only — NPC-move-side transitions (`npc.go`'s simpler
  visibility model) and populated `View.KnownEntities` remain future work,
  same as before. See
  [encounter.md](architecture/components/encounter.md#monster-visibility-events-rpg-toolkit761).
- **Rage sustains on a missed attack** — PR for issue #755 (2026-07-12), found
  in the rage-sweep verification playtest. `RagingCondition.DidAttackThisTurn`
  was only set inside `onDamageChain`, which fires only on a hit — a raging
  character who attacked and missed lost rage at turn end
  (`no_combat_activity`), even though RAW (PHB rage) sustains rage on any
  attack attempt against a hostile creature, hit or miss. Fix: the sustain
  flag now comes from a new `onPostAttackRoll` handler subscribed to
  `PostAttackRollChain` — which fires once per attack roll regardless of
  outcome (the same signal `ShieldSpellCondition` already reads for its
  predicate) — instead of the hit-only damage chain. The damage chain
  subscription is unchanged and still owns the rage damage bonus and B/P/S
  resistance.
- **Encounter-end condition sweep (rage no longer leaks across encounters)**
  — PR for issue #752 (2026-07-12). Rage (and any future combat-scoped
  condition) previously had no way to hear "the encounter is over" — it only
  self-removed on no-combat-activity-this-turn, duration expiry,
  unconsciousness, or rest. A raging character whose own killing blow ended
  the fight skipped all of those, so the condition survived into
  `ToData()`'s persisted `character.Data.Conditions` and silently
  re-`Apply`'d in the character's next encounter via `LoadFromData`,
  granting the rage damage bonus with zero rage charges spent. Fix: a new
  `dnd5eEvents.CombatEndEvent`/`CombatEndTopic`, published per held player
  by `checkEncounterEnd` (death.go) before the terminal
  `EncounterEndedEvent`; `RagingCondition` subscribes to it in `Apply` and
  self-removes the same way it already does for `RestEvent` — opt-in per
  condition, not a lifetime taxonomy on `Encounter`. See
  [encounter.md](architecture/components/encounter.md#encounter-end-condition-sweep-rpg-toolkit752--action-economy-clear-rpg-toolkit767)
  (section since extended by #767's `ExitCombat` wiring, above).
  Known follow-up gap (not fixed here): encounter snapshots don't carry
  active statuses, so a condition that rode in via `LoadFromData` is
  invisible to a client that (re)connects mid-encounter — see Known rough
  edges below.
- **Rage RAW fixes: STR-melee damage gate + STR check/save advantage** — PR
  #747 (2026-07-05), tagged `rulebooks/dnd5e/v0.65.0`. Rage's damage bonus had
  no ability/range check at all — it applied to *any* hit landed by the
  raging character, including DEX and ranged attacks; it now gates on
  `AbilityUsed == STR` and `IsMelee`, matching RAW. That required threading a
  new `IsMelee` field through `DamageChainEvent` — a general-purpose signal
  future damage-chain modifiers can read directly instead of re-deriving
  melee-ness from weapon/ability data. Raging also gained the STR check/save
  advantage the condition was missing (advantage on Strength checks and
  saving throws while raging), subscribing to `SavingThrowChain` the same way
  `DodgingCondition` does for DEX saves — Rage is the second consumer of that
  pattern — plus a new `AbilityCheckChain` subscription for the check side.
- **Monk Ki resource gated to level 2+** — PR #748 (2026-07-05), tagged
  `rulebooks/dnd5e/v0.65.0`. `character/draft.go` was creating a Ki resource
  for level-1 Monks, who don't have Ki per RAW (it's a level-2 feature); draft
  finalization now gates Ki resource creation on level >= 2.
- **Move-iteration OA damage application** — PR for issue #675 (2026-05-24) — Wave 2.11e
  SDK seam: `iterateMovementStepsForEntity` now captures `DamageReceivedEvent` on the
  encounter bus per step (alongside the existing `ReactionTriggerTopic` buffer) and
  dispatches HP delta + encounter-side `DamageDealtEvent` via new `applyMoveDamage`
  helper. Without this, Move-path OAs fired and rolled but never moved target HP — the
  goal sentence "OA-class reactions work end-to-end" silently failed at the encounter
  boundary. Mirror of `applyCapturedDamage` pattern with polymorphic source lookup.
  Director-review fix-up (#677) scoped NPCAct's outer damage subscriber to the
  attack-resolution window only, eliminating a double-apply path where movement-OA
  damage flowed through both the inner per-step subscriber AND the outer subscriber.
- **Monk Unarmored Defense WIS AC chain** — PR #609 (2026-04-05) — adds WIS modifier
  to AC when Monk is unarmored and has no shield; test covers the full chain.
- **Martial Arts DEX label fix** — PR #607 (2026-04-05) — `SourceRef.Label` was
  "STR" when Martial Arts overrides to DEX. Cosmetic but needed for correct breakdowns.
- **Unarmed strike damage / AbilityUsed propagation** — PR #604 (2026-03-29) —
  registers unarmed strike as a weapon, threads `AbilityUsed` through damage chain.
  Copilot review feedback addressed in follow-up commit.
- **Condition remove cleanup** — PR #603 (2026-03-22) — `Remove()` now collects all
  unsubscribe errors instead of returning on first failure.
- **UnconsciousCondition with death save automation** — PR #601 (2026-03-22).
- **EquipmentDetail types** — PR #600 (2026-03-22) — resolves equipment details,
  implements Equipment interface on Item.
- **Unified action economy types and persistence** — PR #597 (2026-03-22) —
  `ActionEconomyData` with `TurnNumber` tracking. Deep-copy on access; idempotent
  `AddCombatAbility`.

## Paused / on hold

- **Stale feature branches** — `origin/feat/505-attack-resolution`,
  `origin/feat/505-movement-integration-tests`, `origin/feat/546-character-speed-extra-attacks`,
  `origin/feat/546-turn-end-cleanup`, and a dozen others. No corresponding open PRs.
  Need triage: close if superseded, resume if still needed.
- **Experiences architecture** (`docs/adr/0017-experiences-architecture.md`) —
  ADR exists, no implementation.
- **Content provider interface** (ADR-0018) — Same state.

## Known rough edges

### Mechanics retirement and the remaining live dependency

`mechanics/resources` remains a live mechanics dependency. It backs the
rulebook's `combat.RecoverableResource`, character resource storage and rest
recovery; it is not dead infrastructure. Legacy effects, features and
proficiency are retired rather than migrated. The earlier conditions/spells
retirement is historical too, not an outstanding events-API migration.

The generic effects composer occupies `mechanics/effects`, with its own machine
inside the module; `mind/machine` remains independent. This is the new
implementation, not restoration of the retired API. Its release/adoption status
is tracked in [#705](https://github.com/KirkDiggler/rpg-project/issues/705), separately
from legacy retirement and later production condition migration. See the [mechanics guide](architecture/components/mechanics.md)
and [retirement record](https://github.com/KirkDiggler/rpg-project/issues/853).

### Spatial

- **`PathFinder` interface is hex-only.** `SimplePathFinder.FindPath` takes
  `CubeCoordinate` arguments. Square and gridless rooms have no in-room pathfinder
  — callers must use the multi-room `Orchestrator.FindPath` (room-level only) or
  do their own A* for square grid intra-room movement. This is undocumented as a
  gap.

- **No pathfinder tests cover cycles or very large grids.** `pathfinder_test.go`
  covers eight direct, obstructed, blocked, bounded-detour, and sealed-goal cases.
  There are no tests for large grids, performance bounds, or edge cases around
  the priority queue (equal-cost nodes).

### dnd5e rulebook

- **A description's effect can wait on a test, but nothing runs it yet.**
  `actions.EffectProfile.Test` (`EffectTest`) is a one-of: the d20 test the
  user must win before a heal or a status lands. Its one built arm is the
  check (`CheckGate`): a skill, against a DC of at least 1 or the passive score
  of the creatures a `CheckOf` names (only `watchers` is built; resolution
  decides who they are). The save arm, `saves.SaveGate`, comes with Stunning
  Strike, Trip Attack or Turn Undead as descriptions. `Definition.Validate`
  refuses an empty test, a check with no skill or an unknown one, against both
  or neither, a DC below 1, or an unknown `Of`. An effect refuses an unknown
  field at decode, all the way down. `Describe` states the test as a fact
  (`BaseFacts.Test`), and `EffectTest.Words` reads it as a player does.
  `EffectProfile.Parts` lists an effect's parts so a runner can refuse one it
  does not read, and inside the gate `CheckAgainst.Arm` names its one arm
  and `CheckOfs` the closed list of `Of` words, so a runner switches on both
  with a refusing default (rpg-project#2049). A passive score is a DC: meeting
  it beats it. Resolution's effect machine asks the parts and refuses a part it
  does not read, and runs the check (rpg-project#2025, from the resolution
  pin of rulebooks/dnd5e v0.337.19): it switches on the gate's arm and its
  `Of` word, each refusing by name what it does not read; one throw on the courier's test road,
  against a DC or against the passive Perception of everyone not on the
  user's side who sees it (a neutral guard included; rpg-project#2051), worked
  out from the lent world. A fail lands nothing and the price
  is still spent. The rulebook hands out one check, Hide's
  (`combatabilities.HideCheck`), on the Hide action's giving and Cunning
  Action's Hide option; `features.TestEveryTestTheRulebookHandsOutIsHidesCheck`
  fails if any other description carries a test, or another copy of the check
  (rpg-project#2027). The rulebook cannot ask what resolution reads (it would
  import the module that imports it): a resolution test that sweeps the
  rulebook's descriptions through its own preflight is the guard from the side
  that knows, not built.
  Not built: an opposed check, the save arm, the facts `skill` and
  `proficient` on a check event, and a status step that asks a check.
  What the user's worn gear imposes (`CheckImposed`: plate on Stealth) joins
  the disadvantage at the check door and on the gate's road, and the check
  door's route pick ranks a route the gear hinders below an equal one.
  Waiting: seen plainly, no roll gets past a watcher (rpg-project#2051
  item 2, on rpg-project#2050); `EffectTest` names no arm until its second
  kind, and `CheckGate` and `PassiveScore` have no field guard
  (rpg-project#2026).
  **The base Hide is refused on the activation path, not rolled at DC 0.**
  The Hide action's giving carries Hide's check (rpg-project#2027), and from
  resolution v0.117.11 the activation path refuses a giving with a test before
  its price. So a session at that resolution refuses the base Hide by name
  rather than rolling it against DC 0 (rpg-project#2034, from
  `ActivationInput.ObserverPassivePerceptions`, which no session code sets).
  A session on an older resolution still rolls it at DC 0.
  **The base Hide describes itself (rpg-project#2033).** A base combat action
  may answer `actions.Described` (`Definition(owner)`), the one question a
  described feature answers too (`features.Described` embeds it), and
  `Character.AbilityDefinition` asks the features first, then the combat
  abilities. Hide is the first: one action, giving `HideGiving()`, the same
  body as "Cunning Action: Hide" at a bonus action. Its prose says only what
  follows a pass; whom the check is against is the check's own words, so the
  two cannot disagree. Every sheet lists the rows
  it listed, and Hide is the one more that is described. Resolution's effect
  machine runs that description's check. A session takes the described branch
  wherever the sheet describes a row's ability (rpg-project#2030 proves it for
  Hide). The old `Hide.Activate` remains until #2032. The other base actions
  are undescribed. Dodge and Disengage join through `describedAs`, the one
  builder, with only their `Definition` method. Dash does not yet: it is a
  price with no body, and `describedAs` always sets an Effect, so the builder
  must widen to describe a body-less action before Dash can join.
- **An ending has words for why it ended (rpg-project#2059, rulebook
  half).** `status.Game.EndedWords` answers them: a status's own line for the
  reason where the rulebook has one (Frenzied ending with its rage: "the rage
  it came with ended"), else the reason's line. Every rulebook reason and
  every reason the leaf reports has a line, and a sweep fails on a new reason
  without one. A status a giving ended is worded from the given status's
  title. The words read after "<Title> ended: " for holder and observer
  alike, and a reason one status hands on to the statuses it ends (a
  lasting spell's, a kept record's) names no holder, so it reads true on its
  targets. A status held inert (its world entry gone, changed, broken or
  clashed) still ends over its link and reads the reason's line when the
  caller says it is inert; a status neither in the game nor held inert, and
  a giver with no title, are refused. Resolution tells every ending in them:
  each `Ended` row's and each concentration break's removal's
  `Description`, and `PlaceEnded`'s. An ending it cannot word is refused,
  never told blank (resolution half). Session copies them next.
- **An inert status keeps the name it was last saved under (rpg-project#2073).**
  A saved status keeps one word, `Data.Title`, unless that is its id or the
  title the rulebook gives its copy (a typed one, "Fire Immunity",
  included). A sheet copies its statuses with `status.Data.Clone`, the one
  copy, so a character's and a monster's saves keep it. It is the name last
  saved, not last shown: a rename followed by a deletion before the next
  save shows the old name. A status that plays is still read live; only
  the inert load reads it. A status gone, broken or clashed is titled by it;
  a changed one, whose entry compiles, by the entry's name as it now is. A
  save from before titles were kept is titled by its id; nothing migrates.
- **The rulebook says who handles each status do, and whether a status
  reads its link; resolution asks it.** `status.RoleOf(d)` answers
  `RoleStep` (the courier carries it out) or `RoleAnswer` (whoever asked or
  heard the event reads it). It fails on a do of no kind. `status.Kinds()`
  lists every kind with its roles, and a kind cannot be added to the table
  without its role. A `cancel` is an answer read only where an event is
  heard (`Kind.HeardOnly`), and `Game.Check` refuses it on a question in
  those words. A `show` is an answer with `does` or `drawn` and a step with
  `what`, `screen` or `words`; one with both is refused at decode
  (`Show.Check`). There is no `become`: a kind no sheet read and no status
  wrote is deleted (rpg-project#2045), and a status written with it is an
  unknown kind. A use case that sets a sheet (Wild Shape, Polymorph) brings
  it back with its reader. `Game.ReadsLink(id)` answers from
  the text's holes whether a status reads `$link`. Resolution's courier files
  dos by `RoleOf` and keeps no list of kinds. It refuses a `what`-only `show`
  (`ErrStepNotHere`), because nothing in resolution draws a scene yet. Its
  link fills ask `ReadsLink`, so a status that reads no link saves no `link`
  key.

- **A held status grants turn capacity, carried to its holder's sheet.**
  The `grant` step (`status.Grant`, kind `"grant"`) names capacities from
  package `capacity` and a count; Decode refuses an unknown capacity, a count
  below one, and a grant of the turn's own capacities (movement, the object
  interaction, the death save), which is not built rather than impossible: a
  haste-like status giving movement each turn would bring it.
  `Character.GrantFromStatus` banks it on its holder's turn and refuses a sheet
  with no turn; a monster's sheet refuses it in words (its ledger could hold the
  capacity, but no monster attack spends it). A grant heard when an action is
  taken is not built either: Dread Ambusher's extra attack comes only as part of
  the Attack action, and a TurnStart grant would let it be spent with the action
  unspent. The
  bonus melee attack (`capacity.BonusMeleeAttack`) is priced at one bonus action
  and one banked (`CostOfBonusMeleeAttack`), assembled from the main hand
  (`AssembleBonusMeleeAttack`). Resolution's courier carries a grant step to
  `GrantFromStatus` and tells a sheet's refusal on `Refused`; the session shows
  each refusal to its holder (rpg-toolkit#3211). The
  attack capacities (off-hand, Martial Arts, bonus melee, flurry strike) are
  four keys, each spent on its own assembly. They are the four entries of one
  table (`attackCapacities`, rpg-project#2058, #2060): each entry is its
  capacity's static check, price and assembly, and
  `Character.AttackCapacityRows` answers every banked row the sheet can make,
  in table order, so a host names no capacity; whether a row's price can be
  paid now (its bonus action may be spent) is the caller's `combat.CanPay`.
  The table owns spending only: a capacity a status or a press banks is one
  entry, but one the Attack action banks also needs its branch in
  `CostOfAttack`. Which capacity an attack spends is read from its price
  (`Definition.SpentCapacity`, the one action-banked key of `Cost.Capacity`;
  none is none, and two is an error, never none), not a field beside it; `status.FacetSpends` is that fact's vocabulary (each
  action-banked capacity, or `none`), which resolution sets and a when reads.
  The Attack action's first swing says it spends an attack (rpg-project#2060):
  `asOnePayment` sums the action and the strike without netting, and the
  gate lets a price spend what the same price banks, netting the two when it
  pays, so the sheet ends byte for byte as before
  (`TestTheFirstSwingLeavesTheSheetAsTheNettedPriceDid`). A price that pays a
  spend wholly from its own grant and charges nothing else (no slot, no pool,
  no capacity beyond its grant) is refused at `Validate`
  (`TestAPriceThatSpendsOnlyWhatItBanksIsNotAPrice`).
  A monk with two light weapons is not offered the two-weapon attack:
  `CostOfAttack` picks Martial Arts (rpg-project#2063). A capacity with a choice inside it (Polearm Master's other
  end), and a reaction-timed one, are written down, not built. Session compiles
  one Attack row per row of that table, one loop (rpg-toolkit#3211, at
  rulebooks/dnd5e v0.338.0). The legacy v1alpha1
  `ActionEconomy` proto has no field for the new capacity (#2012 G2).

- **Exhaustion applies levels 1, 2, 3 and 5** (`status/rulebook_exhaustion.go`,
  the 2014 rule). One status carries its level (1–6) in its own pool, with
  `Again: deepen`: a second giving through the leaf (`Held.Take`) raises the
  held level by one up to 6, and `RefusesGiving` does not refuse it. Finishing a
  long rest (`long_rest_finished`) takes one off and ends it at level 1. Level 1 gives disadvantage on ability
  checks, level 2 speed halved, level 3 disadvantage on attack rolls and saving
  throws, and level 5 speed 0 and "cannot move". The speed is a `scale` answer
  that `SheetRead.Speed` reads; a turn still seeds the base speed
  (rpg-project#2072). Not applied, because nothing in the vocabulary can say
  them yet: level 4's hit point maximum halved (`MaxHitPoints` takes only
  `Bonus` amounts; #3176), level 6's death (no kind kills its holder; #3177),
  and level 1 on initiative (the engine does not ask initiative as a check;
  #3189). Each link's share of a deepened count is not kept: ending the first
  giving's link ends every level, and ending a later one's takes none back
  (rpg-project#1999). Nor does level 5 keep its holder prone: at speed 0 a
  creature cannot stand up, but standing up asks no movement question yet, so a
  level 5 creature can still stand (#3175). The status's Detail names only what
  it applies.
- **Resolution deepens exhaustion through every door, and the session writes
  it.** From rpg-project#1999, every resolution door that gives a status
  (`GiveStatus`, a cast, a failed save, a strike's hit, an activation, a
  status's own apply step) deepens held exhaustion and tells it as `Deepened`
  (the leaf's report: before, after, Max) at the held copy's address. A second
  giving under the held copy's application id is still the same giving,
  answered `AlreadyHeld`. Any other id deepens it, including one that already
  deepened it once: nothing remembers a giving.
  - **Session (rpg-project#2000, rpg-toolkit#3211).** The session counts a
    deepened answer as given, writes the sheet at the new level, and tells the
    giving at the held copy's address. A deepened giving arms no rounds of its
    own. A giving of a status whose Again is Deepen is asked under its own
    occurrence (`status:…:<giver>|occurrence:<act>[/<window>]/<n>`), so a
    second dose from the same giver deepens too. Other Agains keep the
    per-giver id.
  - **A giving at the top is not told.** At level 6 a further giving changes
    nothing (`Deepened.Unchanged()`); the sheet is landed, and nothing is told.
  - **The table is not told the count.** Encounter's status-given result
    forbids Amount, Before and After, so the beat carries no level (G5). The
    sheet row's `have` shows it.
  - **A retry is a repeat.** No id formed inside the session tells a client's
    retry from a second dose. A request sent twice deepens twice, unless the
    verb's freshness token refuses the second: an Attack or Activate
    declaration whose economy or charges the first spent. A plain giving line
    keeps its Speak revision, so a resent line is a second dose. An
    idempotency key on every mutating command closes this (rpg-project#2047).
  - **A thing's deepening rides its activation beat.** The thing's giving is
    told by its own application's link, and a deepening is told at the held
    copy's, so it is recorded on the activation beat to that beat's audience
    rather than told to whoever sees its holder.
  - **Release rule.** No build may carry `rulebooks/dnd5e` v0.337.5 or later
    beside a resolution older than this change's tag. In such a build a second
    exhaustion fails loudly with `ErrAskHearDisagree` ("exhaustion ended and
    nothing says why") and writes nothing. Session and the server take
    dnd5e v0.337.5 or later only together with this resolution.
  - **Order.** Resolution first, then the one session PR that carries it with
    rpg-project#2000's reading (rpg-toolkit#3211, green at dnd5e v0.337.20),
    then the server's pins.
  - `frenzied` gives exhaustion as its rage ends; the session tells it to the
    table (rpg-toolkit#3211). A frenzied long rest leaves 1 where the rules
    give 0 (rpg-project#2048).
- **A save from a trap or an authored place says `seen: no`.** A trap or a place an author put in the room names itself as its save's source, and a place is no creature, so a status reading "an effect you can see" off such a save does not apply. Danger Sense does not cover traps yet (rpg-project#1988 G1).
- **A save whose sight cannot be answered leaves `seen` out.** That happens when there is a real other creature but the sight cannot say: a source off the map, or a call with no world. An attack frame does the same. A held status whose When reads `seen` then answers Depends, and the courier refuses the whole firing (`ErrStatusCannotAnswer`, law 9) instead of passing the save over. A save from another creature asked with no visibility installed is refused as `ErrBadWorld`, as the attack frame and the reactor's sight refuse it; every entry installs one.

- **Several `dnd5e` subpackages have zero test files:**
  `abilities`, `ammunition`, `armor`, `backgrounds`, `damage`, `effects`,
  `fightingstyles`, `items`, `languages`, `packs`, `proficiencies`, `race`,
  `races`, `refs/abilities` (only `refs_test.go` covers the whole refs package).
  These are mostly data/constant packages, but `backgrounds` and `races` include
  grant logic (`grants.go`) with no tests.

- **`character/choices` has testdata from a DnD 5e API** (`testdata/api/classes/`,
  `testdata/api/races/`). The provenance and freshness of this data is not
  documented. If the upstream API changes, tests silently test stale data.

- **Same-stage `DamageChain` modifier execution order is
  registration-order-dependent, not explicitly ordered.** Rage and Martial Arts both modify
  damage at the same chain stage; which one runs first depends on subscribe
  order rather than a declared priority. SneakAttack has the same latent
  shape. Irrelevant while every character is single-class (still today's only
  shape, though levels above 1 are now reachable) — revisit if multiclass
  ordering is ever exercised.

- **Danger Sense refuses a save whose source's sight cannot be answered.**
  `danger_sense` reads `{ability: dex, seen: yes}`. Where a creature is behind
  a Dexterity save but the sight cannot say whether the barbarian sees it (a
  source off the map), `seen` is left out, the status answers Depends, and the
  courier refuses the save (`ErrStatusCannotAnswer`, law 9), as it refuses an
  attack whose sight cannot be answered. A call with no visibility installed
  is refused before that as a broken world.
  `TestALevelTwoBarbariansSaveFromAnOffMapSourceIsRefused` pins it end to end.

### Retired top-level Encounter SDK (historical)

These gaps are preserved as delivery history for the retired module, not active module debt.

- **Snapshots don't carry active statuses (rpg-toolkit#752 follow-up).** The
  broker only streams `StatusApplied`/`StatusRemoved` live; `Encounter.Data`
  has no field projecting a held character's currently-active conditions. A
  condition hydrated in via `LoadFromData` (as opposed to activated while a
  client is connected and watching) is mechanically active but invisible to
  any viewer who wasn't already connected when it was applied — including a
  client that reconnects mid-encounter. Not a data-loss bug (the condition
  still functions correctly server-side), but a client-rendering gap. Not
  addressed by the encounter-end condition sweep (which prevents conditions
  from surviving *past* their encounter, not this in-encounter visibility
  gap) — tracked as a separate follow-up.

### Events

- **`events/bus.go` and `events/bus_effect.go`** — the dual-bus pattern (plain bus +
  effect bus) is unexplained in any ADR. ADR-0024 covers typed topics but not the
  two-bus split. Easy for new contributors to wire the wrong one.

## Per-subsystem confidence

See quality.md for grade and rationale.

| Subsystem | Confidence |
|---|---|
| core | High — stable foundation, clean interfaces, good tests |
| events | Medium-high — typed topics work well; dual-bus split undocumented |
| dice | High — well-tested including pool, lazy, modifier, notation |
| mechanics/resources | Medium-high — passes tests, no known gaps |
| tools/spatial | High — comprehensive hex/square/gridless + orchestrator; pathfinder gap in square grid |
| rulebooks/dnd5e (core) | High — character, combat, statuses, features all tested |
| rulebooks/dnd5e/combat | High — Wave 2.11d shipped AttackContext-as-pure-data refactor + PostAttackRollChain seam; phase 1/phase 2 input symmetry is clean |
| rulebooks/dnd5e/status | High — every condition, spell effect, feature state and monster trait is a status; the conditions, effects and monstertraits packages were deleted (#3136) |
| rulebooks/dnd5e/integration | High — Barbarian, Fighter, Monk, Rogue encounter tests all pass |
| rpgerr | High — scenario tests and accumulation tests cover the patterns |
| game | Medium-high — context pattern tested |

## Upcoming work

### go.mod replace directive cleanup

The legacy mechanics migration is retired, not upcoming work. For live
modules, use the [provider-pin workflow](how-to/fix-go-mod-replace-directives.md)
and inspect their current `go.mod` rather than reviving the old module list.

### Stale branch triage

40+ remote branches with no open PRs. A triage pass to close or label them would
reduce noise.

## Related references

- [rpg-project CLAUDE.md](../../rpg-project/CLAUDE.md) — cross-repo boundary rule
- [rpg-project milestones/4class-dungeon/](../../rpg-project/milestones/4class-dungeon/) — current milestone
- [Project board #10](https://github.com/users/KirkDiggler/projects/10)
- [docs/adr/](adr/) — 29 ADRs covering major design decisions
- [docs/journey/](journey/) — 48 journey docs, exploration history

## Burning Hands content checkpoint

The root spell registry now declares Burning Hands through the shared area save
path: one action/level-one slot, Dexterity save, 3d6 fire, half on success.
Its equilateral triangle has 15-foot altitude and its tip at the caster centre.
No push or concentration. Session geometry and consumer adoption are separate
release units; this root declaration alone does not complete live acceptance.
