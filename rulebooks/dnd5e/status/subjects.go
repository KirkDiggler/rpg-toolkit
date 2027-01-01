// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"

// The events a 5e status hears, named from the holder's side. An effect's
// "on" and "once_per", and an ending's "on" and "unless", name one of these
// or the leaf's [effects.Ends]; [Decode] refuses any other word.
const (
	// Attack is the holder making an attack that proceeds: heard by the
	// attacker after the target has heard [Attacked] and nothing there
	// stopped it, before the d20. See [DeclaresAttack] for the order.
	Attack effects.Subject = "attack"
	// Attacked is the holder being attacked: heard by the target after the
	// attacker has heard [DeclaresAttack] and before the attacker hears
	// [Attack]. The attack is pending: a [Stop] among its answers, or among
	// the answers of a [SaveResult], [RollResult] or [Choice] fired back
	// while it is pending (sanctuary: the attacker saves, and on a failure
	// the attack is lost), stops the attack, and the attacker never hears
	// Attack.
	Attacked effects.Subject = "attacked"
	// AttackProceeds is an attack on the holder going ahead: heard by the
	// target after the attacker has heard [Attack], only when nothing
	// stopped the attack at [Attacked], and before the d20, with the same
	// facts as Attacked. It answers nothing (the roll's modes were answered
	// on Attacked); it is where a target's status that an attack made
	// against it spends is spent (guiding bolt).
	AttackProceeds effects.Subject = "attack_proceeds"
	// DeclaresAttack is the holder declaring an attack, heard by the
	// attacker first, before the target is asked anything. The order of one
	// attack is: DeclaresAttack (attacker), [Attacked] (target, where a ward
	// may stop it), [Attack] (attacker, only when the attack proceeds),
	// [AttackProceeds] (target, likewise), [OtherAttacked] (each bystander,
	// likewise), the d20, [Rolled], [Hit], [Damage] (dealer), [Damaged]
	// (target), [DroppedToZero] (target, the blow pending) and [Hurt]
	// (target). A status that ends on any attempt
	// (sanctuary's self-break) ends here; one that is spent by an attack
	// that is made is spent on Attack by the attacker (helped, true strike,
	// hidden, vicious mockery) or on AttackProceeds by the target (guiding
	// bolt), so a warded attack spends nothing.
	DeclaresAttack effects.Subject = "declares_attack"
	// Damage is the holder dealing damage: heard by the dealer once per
	// blow, with the primary component's type and FacetCritical, and the
	// number "damage".
	Damage effects.Subject = "damage"
	// Damaged is the holder taking damage: a QUESTION, asked once per typed
	// component of a blow (FacetType, FacetCritical, FacetBy, FacetToZero,
	// FacetRadiant, the number "damage" as dealt), before the blow lands.
	// What answers it is [Resistance], [Immunity], [Vulnerability] (read by
	// [Taken]) and [LeaveAt]. It is never heard, so steps, drains and
	// endings on it never happen; [Game.Check] refuses them and points at
	// [Hurt].
	Damaged effects.Subject = "damaged"
	// Hurt is the holder having taken a blow: heard ONCE per blow, after
	// [Damaged] has been asked per component and the blow has landed, with
	// FacetType only when the blow had a single type, FacetBy,
	// FacetCritical, FacetAttacker and FacetRadiant (and, for a blow from an
	// attack, the attack's facts such as FacetReach), and the number
	// "damage", the total taken. Steps fire here (concentration's save,
	// Armor of Agathys' damage back), and a status that ends on damage ends
	// here (asleep).
	Hurt effects.Subject = "hurt"
	// Save is the holder making a saving throw.
	Save effects.Subject = "save"
	// Check is the holder making an ability check, with the facts
	// [CheckFacts] builds: FacetAbility, the ability the check rolls, and
	// FacetProficient, whether the check already adds the holder's
	// proficiency bonus. The roll asks it (resolution's check door) and the
	// sheet asks it ([ReadCheck]) the same way, so a bonus on it is shown on
	// the sheet's skills and added at the roll from the one effect.
	Check effects.Subject = "check"
	// Hit is the holder being hit by an attack, before damage is dealt.
	Hit effects.Subject = "hit"

	// AbilityScore is one of the holder's ability scores being worked out.
	AbilityScore effects.Subject = "ability_score"
	// Speed is the holder's speed being worked out.
	Speed effects.Subject = "speed"
	// ArmorClass is the holder's armor class being worked out.
	ArmorClass effects.Subject = "armor_class"
	// Sheet is the holder's sheet being read: what [Compelled] answers.
	Sheet effects.Subject = "sheet"

	// TurnStart is the holder's turn starting.
	TurnStart effects.Subject = "turn_start"
	// TurnEnd is the holder's turn ending.
	TurnEnd effects.Subject = "turn_end"
	// OtherTurnStart is another creature's turn starting.
	OtherTurnStart effects.Subject = "other_turn_start"
	// OtherTurnEnd is another creature's turn ending.
	OtherTurnEnd effects.Subject = "other_turn_end"
	// ShortRest is the holder's short rest being taken: every short-rest
	// ending is on it, and it is heard before the rest's recovery (hit
	// dice spent, pools refilled). It names the part [PartHearers]: who
	// hears the holder as the rest is taken, the holder among them, which
	// Song of Rest gives its song to. The host fills it; a step naming it
	// on a hearing that leaves it out is refused, never given to nobody.
	// What finishing the rest gives back is [ShortRestFinished].
	ShortRest effects.Subject = "short_rest"
	// ShortRestFinished is the holder finishing a short rest: heard after
	// [ShortRest] and after the rest's recovery, so a status that lasts
	// until the rest is over (rest_song) is still held when the hit dice are
	// rolled ([HitDice]). It is modelled on [LongRestFinished]; its next
	// user is Arcane Recovery, whose slots are chosen when a short rest
	// finishes. The host hears it once the recovery is done.
	ShortRestFinished effects.Subject = "short_rest_finished"
	// LongRest is the holder's long rest passing: whatever lasts less than
	// it is over, so every rest ending is on it, and so is every count
	// that a rest clears (Sneak Attack's once per turn end or long rest).
	// What finishing the rest gives back is [LongRestFinished], heard after
	// what this ending caused has been carried (rpg-project#2048).
	LongRest effects.Subject = "long_rest"
	// LongRestFinished is the holder finishing a long rest: what finishing
	// it gives back (a level of exhaustion). It is heard after [LongRest]
	// and after everything that hearing caused, so a level a rage's ending
	// gives (frenzied) is one the finish can take.
	LongRestFinished effects.Subject = "long_rest_finished"

	// Cast is the holder casting a spell.
	Cast effects.Subject = "cast"
	// CastSeen is the holder seeing someone cast a spell.
	CastSeen effects.Subject = "cast_seen"
	// Inspire is the holder using bardic inspiration on someone.
	Inspire effects.Subject = "inspire"
	// Doused is the holder being put out with water.
	Doused effects.Subject = "doused"
	// StoodUp is the holder standing up.
	StoodUp effects.Subject = "stood_up"
	// LeftReach is someone leaving the holder's reach.
	LeftReach effects.Subject = "left_reach"
	// Given is a status about to be given to the holder, with the facts
	// FacetStatus and FacetGiver. The courier asks it first, a question
	// that changes nothing: a [Stop] among the answers keeps the status
	// from landing, and then Given is not heard at all, so a giving that is
	// stopped changes nothing the holder holds (no ending on Given fires,
	// such as a recast's). Only a giving that lands is heard, before the
	// status is taken. A door asks the same Stop before anything is paid
	// through [Game.RefusesGiving], which refuses the giving in the
	// stopping status's words; this is the old cast's RecipientBlockedBy.
	Given effects.Subject = "given"
	// LinkEnded is a status that shares a link with one the holder holds
	// leaving someone, with the facts FacetLink and FacetLeft.
	LinkEnded effects.Subject = "link_ended"

	// SaveResult is the answer to an [AskSave] the status made, fired back
	// at it with the facts FacetSave and FacetFor.
	SaveResult effects.Subject = "save_result"
	// RollResult is the answer to an [AskRoll] the status made, fired back
	// at it with the facts FacetRoll and FacetFor.
	RollResult effects.Subject = "roll_result"
	// Choice is the answer to an [Offer] the status made, fired back at it
	// with the facts FacetChoice and FacetFor.
	Choice effects.Subject = "choice"

	// FightStart is a fight starting with the holder in it.
	FightStart effects.Subject = "fight_start"
	// FightEnd is the fight the holder is in ending.
	FightEnd effects.Subject = "fight_end"
	// LeftFight is the holder being out of the fight it was in, however that
	// came about: heard by a member leaving a fight that goes on (encounter's
	// MemberLeftFight: dropped out when down, stepped back when opposed to
	// nobody, moved out by the host), and by every member still in a fight
	// when it ends, after [FightEnd]. One fact, so a status that lasts only
	// while its holder is in the fight names one ending.
	//
	// [FightEnd] stays the narrower fact, the fight itself ending, heard only
	// by those in it then. Whether a status that ends "when the fight ends"
	// (Rage, Inspired, a site's "combat_end") ends on leaving instead is
	// rpg-project#2078's ruling, so only surprised and yet_to_act end on this.
	LeftFight effects.Subject = "left_fight"
	// RunEnd is the run (the site's play-through) the holder is in ending.
	RunEnd effects.Subject = "run_end"
	// Relocated is the holder being moved to another place of the site.
	Relocated effects.Subject = "relocated"
	// Lapsed is a named count of world rounds, kept by the host for this
	// status, running out: one a [Count] step started, or one the giving
	// set. FacetCount names the count. The courier fires it at the status
	// the count was started for.
	Lapsed effects.Subject = "lapsed"

	// DroppedToZero is a blow dropping the holder to 0 hit points: heard
	// once, after the blow is settled and before it is applied to the
	// sheet, with the blow's facts (FacetType only when it had a single
	// type, FacetBy, FacetCritical, FacetAttacker, FacetRadiant) and the
	// number "damage", the total. The blow is pending while the steps of
	// this hearing are carried out: a [LeaveAt] among its answers, or among
	// the answers of a [SaveResult], [RollResult] or [Choice] fired back
	// while it is pending (undead fortitude's Constitution save), leaves the
	// holder at that many hit points instead (the lowest wins), and a
	// [Stop] keeps the blow from landing. A status that ends here (raging)
	// ends with the blow, whatever a LeaveAt keeps.
	DroppedToZero effects.Subject = "dropped_to_zero"
	// Targeted is the holder being chosen as the target of a spell, before
	// anything is rolled, with FacetAttacker (the caster), FacetBy,
	// FacetSpell and FacetHarms. (An attack's targeting is [Attacked], in the
	// order [DeclaresAttack] gives.) Targeted means the cast NAMES the
	// holder. A creature merely caught in a spell's area (a burst, a cone, a
	// line) is not targeted and does not hear it: an area's effects are on
	// the area, and nobody in it is targeted (call 25a, rpg-toolkit#3325).
	// What a caught creature's statuses do hear is its own saving throw
	// ([Save], which carries no spell fact today), the damage it takes
	// ([Damaged], [Hurt]) and any status the spell gives it ([Given], and
	// the status's own [effects.Taken]). No moment says "caught in an area"
	// yet: that is a named gap, built when a use case brings it. The
	// targeting is
	// pending while its steps are carried out: a [Stop] among its answers,
	// or among the answers of a [SaveResult], [RollResult] or [Choice] fired
	// back while it is pending (sanctuary: the attacker saves, and on a
	// failure the attack is lost), loses the attack or the spell against the
	// holder.
	Targeted effects.Subject = "targeted"

	// Initiative is the holder's initiative being rolled: a question. Its
	// [Bonus] answers add to the roll; its [Mode] answers push it.
	Initiative effects.Subject = "initiative"
	// MaxHitPoints is the holder's hit point maximum being worked out: a
	// question. Its [Bonus] amounts add to the maximum.
	MaxHitPoints effects.Subject = "max_hit_points"
	// HitDice is the holder's spent hit dice being rolled at a short rest:
	// a question, asked with no facts and the holder's numbers, and only
	// when at least one hit die is spent. A [Bonus] answers with dice or an
	// amount added once to what the dice heal (Song of Rest's die); a
	// [Scale] multiplies the whole, after every bonus, rounding down once
	// (a Periapt of Wound Closure's doubling). Each answer joins the
	// healing's calculation as its own line, named by its status and
	// sourced to its giver ([Game.ReadHitDice]). A floor on each die (the
	// Durable feat's) is no answer here yet.
	HitDice effects.Subject = "hit_dice"
	// Can is the question "may the holder do this?", with FacetWhat one of
	// CanMove, CanAct, CanNotice or CanSpeak. A [Cannot] answer that names
	// it takes it away. See [CannotAny].
	Can effects.Subject = "can"
	// Appearance is the question "how is the holder seen?": what its body
	// does and what is drawn on it. Its answers are [Show]s with Does or
	// Drawn. See [SeenFrom].
	Appearance effects.Subject = "appearance"
	// Wield is the question asked while the holder's weapon attack is
	// assembled, before anything is rolled, with the attack's facts
	// (FacetUnarmed, FacetMonkWeapon, FacetWeaponKind, FacetItem, FacetSlot
	// and the rest). Its answers are [Use]s. Written "weapon" in data.
	Wield effects.Subject = "weapon"

	// THE ROLL'S MOMENTS are one family, told apart by who hears and when:
	// the roller's own ([DeclaresAttack] through [Attack] before the d20,
	// [Rolled] after it) and a bystander's ([OtherAttacked] before an
	// attack's d20, [OtherRolled] after any d20). In each, the roll is
	// pending: the [Choice] an [Offer] made there brings back applies its
	// [Mode] and [Bonus] answers to that roll, whoever offered.
	//
	// Rolled is the holder's d20 rolled and seen, its outcome not yet
	// decided. FacetRollKind says which (RollAttack, RollSave or RollCheck)
	// and the roll's other facts ride along. The roll is pending while the
	// steps of this firing are carried out: an [Offer] heard here is put to
	// its chooser before the outcome is decided, the courier fires [Choice]
	// back at the offering status with the same facts and the number
	// "roll", and the [Bonus] and [Mode] answers that firing returns apply
	// to the pending roll.
	Rolled effects.Subject = "rolled"
	// OtherAttacked is a creature other than the holder being attacked,
	// before the roll, with the attack's facts and FacetTarget,
	// FacetAttacker, FacetTargetAlly and FacetBesideHolder. The attack is
	// pending: an [Offer] heard here is answered before the roll, and the
	// [Mode] answers of the [Choice] it brings back apply to the attacker's
	// pending roll. In the order written on [DeclaresAttack] it comes after
	// the target's [AttackProceeds] and before the d20: only an attack that
	// nothing stopped (a ward's save on [Attacked]) is heard by bystanders,
	// so Protection is never asked to spend a reaction on an attack a ward
	// stopped.
	OtherAttacked effects.Subject = "other_attacked"
	// OtherRolled is another creature's d20 rolled and seen, its outcome not
	// yet decided, heard by each creature but the roller: [Rolled] as a
	// bystander hears it. It carries FacetRollKind (RollAttack, RollCheck or
	// RollSave: the moment carries saves, which Bend Luck reads and Cutting
	// Words does not), FacetRoller (who rolled), FacetRollerAlly (the
	// roller's stance toward the holder), FacetSeen (the holder sees the
	// roller), FacetWithin60ft (the roller is within 60 feet of the holder)
	// and FacetHolderHeard (the roller can hear the holder), and no other
	// fact ([bystanderCarries]: a status narrowed by another is refused by
	// [Game.Check]); and the number [NumberRoll] (the d20's kept face). The
	// roll is pending: an [Offer] heard
	// here is put to its chooser before the outcome is decided, and the
	// [Bonus] and [Mode] answers of the [Choice] it brings back apply to the
	// ROLLER's pending roll: Cutting Words' subtracted die.
	//
	// What the chooser may be shown is the roll's kind and its d20 face,
	// never its total, what it is rolled against (an armor class, a DC) nor
	// whether it succeeds: 2014 has the choice made after the roll and
	// before the outcome is known. The post-roll design's R7 keeps the
	// target number out of a window: "The target AC is not on it. ... a
	// window that leaked it would tell a player whether their swing lands
	// before they choose, which is the whole decision." R7's window shows
	// the ROLLER their own total; a bystander's is another matter, for the
	// same reason:
	//   - On an attack roll the total leaks the outcome: an attack on the
	//     holder's ally is rolled against an armor class the holder knows,
	//     so the total says hit or miss. It also shows the roller's attack
	//     bonus (total less face), which its stat block hides. Face only.
	//   - On an ability check the DC is hidden, but the total still shows
	//     the roller's modifier, and in a contest against the holder's ally
	//     (a grapple) it is compared with a roll the holder has seen, which
	//     tells the outcome. The same reasoning: face only.
	//   - A saving throw (Bend Luck's) shows the roller's save modifier the
	//     same way: face only.
	// So the moment carries no total. A user that wants one (an ally's roll,
	// whose modifiers the holder knows) brings its own ruling.
	//
	// A roll's damage is not this moment: damage dice rolled and pending
	// are a moment of their own, not yet written (the dealer's own, which
	// the College of Valor's Combat Inspiration would hear, and a
	// bystander's, which Cutting Words would). Nor is a roll whose outcome
	// is known (Silvery Barbs hears a success).
	OtherRolled effects.Subject = "other_rolled"
	// LeavingReach is the holder about to leave another creature's reach,
	// with FacetAttacker naming the creature whose reach it is. A [Stop]
	// answer here means the move provokes nothing from that creature.
	LeavingReach effects.Subject = "leaving_reach"

	// Sight is the question "how does the holder bear on sight?". Asked of
	// a place, its answers are [Obscures]: what the place takes away from
	// sight. Asked of a creature, they are [SeesThrough]: which veils it
	// sees through, and how far. [ReadVeils] asks both.
	Sight effects.Subject = "sight"

	// Entered is heard by a place (see the package doc) when a creature enters it:
	// a step of a walk that ends in the place from outside it, with the
	// part [PartOccupant] naming the creature and FacetForced Yes when it
	// was moved rather than walked. It is heard inside the walk's step, so
	// an offer on what it gives may pause the walk.
	Entered effects.Subject = "entered"
	// Left is [Entered] mirrored: heard by a place when a creature in it
	// leaves it, with the same part and facts.
	Left effects.Subject = "left"
	// OccupantTurnStart is heard by a place when a creature standing in it
	// starts its turn, after the creature's own [TurnStart], with the part
	// [PartOccupant] naming it. It is heard at a turn's boundary, which
	// cannot pause: an offer on what it gives is passed over.
	OccupantTurnStart effects.Subject = "occupant_turn_start"
	// OccupantRound is heard by a place outside a fight, at each round of
	// the world the host passes, once for every creature inside it, with
	// the part [PartOccupant] naming the creature: the world clock's
	// [OccupantTurnStart], so a creature standing in fire outside a fight
	// burns each round, not only as it steps in. The host lapses the
	// round's counts ([Lapsed]) BEFORE it raises OccupantRound: a once-a-
	// round marker given the round before (a place's -touched,
	// [TouchedSuffix]) has then gone, and the round gives it afresh;
	// raised first, the marker still held refuses the giving, and the
	// place burns every other round. It is heard at the world clock's
	// boundary, which cannot pause: an offer on what it gives (a reroll
	// of its save) is passed over and recorded, as at a turn's start.
	OccupantRound effects.Subject = "occupant_round"
)

// PartOccupant is the part an occupant event ([Entered], [Left],
// [OccupantTurnStart], [OccupantRound]) names: the creature that entered,
// left, or starts its turn or a world round in the place. A place's step
// reaches it with To "occupant" (a burning floor's [Apply] of its
// marker).
//
// The courier's contract for what a place gives: the giving records the
// place as what it came from ([FromHole], [OriginOfPlace] of the place's
// id) and as its giver ([GiverHole]), through the courier's one writer,
// as any status's giving records its source. Damage a status deals
// ([DealDamage]) whose giving came from a place, with no creature behind
// it, names the place itself as the one who dealt it: an author's
// burning pit is credited with no kill and draws no one's anger, and a
// concentration save it asks is "damage from the burning pit". A place a
// cast opened gives under the cast's link, and the courier names the
// caster as it does for the cast.
const PartOccupant = "occupant"

// PartHearers is the part a [ShortRest] names: everyone who hears the
// holder as the rest is taken, the holder among them (the encounter's
// VoiceHearers). Song of Rest's [Apply] reaches them with To "hearers".
// Resolution fills it on the short rest's hearing; a hearing that leaves
// it out refuses the giving, naming the part, so a song is never given to
// nobody in silence.
const PartHearers = "hearers"

// The facts 5e names about an event. An event carries every one that
// applies; an effect's "when" names only the ones it cares about. A "when"
// may also name one of its status's own resources; [Decode] refuses any
// other word.
const (
	// FacetAbility is an [Ability]: what is rolled or worked out.
	FacetAbility effects.Facet = "ability"
	// FacetReach is Melee or Ranged.
	FacetReach effects.Facet = "reach"
	// FacetFinesse is Yes when the weapon has finesse.
	FacetFinesse effects.Facet = "finesse"
	// FacetHands is One or Two: the hands the weapon is held in.
	FacetHands effects.Facet = "hands"
	// FacetOtherHand is Empty, Shield or Weapon.
	FacetOtherHand effects.Facet = "other_hand"
	// FacetType is a [DamageType].
	FacetType effects.Facet = "type"
	// FacetWeapon is Yes when the attack or damage is made with a weapon.
	FacetWeapon effects.Facet = "weapon"
	// FacetMode is how the attack was rolled, once advantage and
	// disadvantage have cancelled: ModeAdvantage, ModeDisadvantage or
	// ModeNormal. A damage event carries its attack's mode.
	FacetMode effects.Facet = "mode"
	// FacetEnemyBesideTarget is Yes when another enemy of the creature being
	// attacked is within 5 feet of it and is not incapacitated. The enemy
	// need not be the attacker's ally: anyone hostile to the target counts.
	FacetEnemyBesideTarget effects.Facet = "enemy_beside_target"
	// FacetAllyBesideTarget is Yes when an ally of the attacker is within 5
	// feet of the target and is not incapacitated.
	FacetAllyBesideTarget effects.Facet = "ally_beside_target"
	// FacetArmored is Yes when the holder wears armor.
	FacetArmored effects.Facet = "armored"
	// FacetSeen is Yes when the holder can see what it is reacting to.
	FacetSeen effects.Facet = "seen"
	// FacetTargetHurt is Yes when the target is below its hit point maximum.
	FacetTargetHurt effects.Facet = "target_hurt"
	// FacetSpell names the spell being cast.
	FacetSpell effects.Facet = "spell"

	// FacetSave is Passed or Failed, on SaveResult.
	FacetSave effects.Facet = "save"
	// FacetRoll is Passed or Failed, on RollResult.
	FacetRoll effects.Facet = "roll"
	// FacetChoice is Yes or No, on Choice.
	FacetChoice effects.Facet = "choice"
	// FacetFor is what a save, roll or offer was for, as the asking do
	// named it.
	FacetFor effects.Facet = "for"

	// FacetStatus names the status about to be given, on Given.
	FacetStatus effects.Facet = "status"
	// FacetGiver names who gives it, on Given.
	FacetGiver effects.Facet = "giver"
	// FacetWhose names whose turn it is, on OtherTurnStart and OtherTurnEnd.
	FacetWhose effects.Facet = "whose"
	// FacetLink is the link that lost a holder, on LinkEnded.
	FacetLink effects.Facet = "link"
	// FacetLeft is how many statuses with that link are still held by
	// others, written as a number, on LinkEnded.
	FacetLeft effects.Facet = "left"

	// FacetCritical is Yes when the attack is a critical hit.
	FacetCritical effects.Facet = "critical"
	// FacetOpportunity is Yes when the attack is an opportunity attack.
	FacetOpportunity effects.Facet = "opportunity"
	// FacetOffHand is Yes when the attack is made with the off hand (the
	// two-weapon fighting bonus attack). FacetOtherHand says only what the
	// other hand holds.
	FacetOffHand effects.Facet = "off_hand"
	// FacetSpends is which banked capacity the attack spends, read from its
	// price ([actions.Definition.SpentCapacity], rpg-project#2060): an
	// action-banked capacity's name (capacity.FlurryStrike's
	// "flurry_strike", the Martial Arts bonus attack, the bonus melee
	// attack, the off-hand attack, or "attack" for the Attack action's own
	// swing), or [NoCapacity] for an attack that spends none (an opportunity
	// attack spends the reaction). One fact for every capacity attack, so a
	// when answering "a flurry strike's hit" is data. Resolution sets it.
	FacetSpends effects.Facet = "spends"
	// FacetUnarmed is Yes when the attack is an unarmed strike.
	FacetUnarmed effects.Facet = "unarmed"
	// FacetWeaponKind is the weapon's category, Melee or Ranged, whatever
	// the attack's delivery (FacetReach): a thrown dagger is a melee weapon
	// attacking at range.
	FacetWeaponKind effects.Facet = "weapon_kind"
	// FacetMonkWeapon is Yes when the weapon is a monk weapon: a shortsword,
	// or a simple melee weapon without heavy or two-handed.
	FacetMonkWeapon effects.Facet = "monk_weapon"
	// FacetItem is the item id of the weapon the attack is made with.
	FacetItem effects.Facet = "weapon_item"
	// FacetSlot is the hand (equipment slot) the weapon is held in.
	FacetSlot effects.Facet = "weapon_slot"
	// FacetToZero, on [Damaged], is Yes when the damage would drop the
	// holder to 0 hit points. It is asked before the damage lands, so a
	// [LeaveAt] can answer it.
	FacetToZero effects.Facet = "to_zero"
	// FacetRadiant, on [Damaged], [Hurt] and [DroppedToZero], is Yes when
	// the blow carried any radiant damage, whatever its other types (undead
	// fortitude's save is denied by any radiant component).
	FacetRadiant effects.Facet = "radiant"
	// FacetShield is Yes when the holder has a shield in hand. It is asked
	// outside an attack too (on ArmorClass); FacetOtherHand is the attack's
	// own view of the other hand.
	FacetShield effects.Facet = "shield"
	// FacetWithin5ft is Yes when the attacker is within 5 feet of the
	// target.
	FacetWithin5ft effects.Facet = "within_5ft"
	// FacetWithin30ft is Yes when the attacker is within 30 feet of the
	// holder, on [Attacked]. The courier supplies it from the room, as it
	// does FacetWithin5ft; a missing one answers Depends (warding flare).
	FacetWithin30ft effects.Facet = "within_30ft"
	// FacetTarget is the id of the creature attacked, so a when can compare
	// it with a hole such as "$target" or "$giver".
	FacetTarget effects.Facet = "target"
	// FacetAttacker is the id of the creature attacking.
	FacetAttacker effects.Facet = "attacker"
	// FacetBy is how damage or an effect was delivered: ByAttackRoll or
	// BySave.
	FacetBy effects.Facet = "by"
	// FacetHolderSeen is Yes when the other creature of the event (the
	// attacker, on Attacked) can see the holder. FacetSeen is the holder's
	// own view.
	FacetHolderSeen effects.Facet = "holder_seen"
	// FacetTargetAlly, on OtherAttacked, is Yes when the target is the
	// holder's ally.
	FacetTargetAlly effects.Facet = "target_ally"
	// FacetBesideHolder, on OtherAttacked, is Yes when the target is within
	// 5 feet of the holder.
	FacetBesideHolder effects.Facet = "beside_holder"
	// FacetRoller, on OtherRolled, is the id of the creature whose d20 was
	// rolled, so a when can compare it with a hole such as "$giver".
	FacetRoller effects.Facet = "roller"
	// FacetRollerAlly, on OtherRolled, is Yes when the roller is the
	// holder's ally, by the holder's stance toward it, and No when the
	// stance is known and not allied.
	FacetRollerAlly effects.Facet = "roller_ally"
	// FacetWithin60ft, on OtherRolled, is Yes when the roller is within 60
	// feet of the holder.
	FacetWithin60ft effects.Facet = "within_60ft"
	// FacetHolderHeard is Yes when the other creature of the event (the
	// roller, on OtherRolled) can hear the holder's voice, as the encounter
	// reads who would hear it (Encounter.HearsVoiceOf): FacetHolderSeen's
	// twin for hearing. An asker that cannot say leaves it out.
	FacetHolderHeard effects.Facet = "holder_heard"
	// FacetHarms, on Cast and Targeted, is whether the cast is aimed at an
	// enemy, as the old cast path decided it (resolution/action.go
	// castIsHostile): Yes when the caster's authoritative stance toward the
	// target is hostile, No when it is known and not hostile. It is not
	// whether the spell does damage: a hostile Bane harms, a heal aimed at an
	// enemy harms, a Bless on a friend does not. On Targeted it is about the
	// one target hearing it; on Cast (heard by the caster) it is Yes when any
	// target's stance is hostile, and No only when every target's is known
	// and none is. When a stance it needs is unknown the courier leaves the
	// fact out, so a status that reads it (sanctuary) answers Depends and the
	// courier refuses the cast, as the old path failed it (law 9).
	FacetHarms effects.Facet = "harms"
	// FacetYourTurn is Yes when the event happens on the holder's own turn.
	FacetYourTurn effects.Facet = "your_turn"
	// FacetWhat is what is asked on Can: CanMove, CanAct, CanNotice,
	// CanSpeak or CanUnequip.
	FacetWhat effects.Facet = "what"
	// FacetCount names the count that ran out, on Lapsed.
	FacetCount effects.Facet = "count"
	// FacetHalved is Yes on a Lapsed whose count a halving ([Count] Halve)
	// took to nothing, and No on every other Lapsed.
	FacetHalved effects.Facet = "halved"
	// FacetRollKind is which d20 was rolled, on Rolled and OtherRolled:
	// RollAttack, RollSave or RollCheck.
	FacetRollKind effects.Facet = "roll_kind"
	// FacetForced is Yes on [Entered] and [Left] when the occupant was
	// moved (shoved, pulled, relocated) rather than walked, and No when it
	// walked.
	FacetForced effects.Facet = "forced"
	// FacetProficient is Yes on [Check] when the check adds the holder's
	// proficiency bonus (a skill she is proficient or expert in), and No
	// when it does not (a skill she is untrained in, or an ability check
	// with no skill). An asker that cannot say leaves it out, so a status
	// that reads it (Jack of All Trades) Depends and adds nothing it might
	// get wrong ([CheckFacts]).
	FacetProficient effects.Facet = "proficient"
)

// Ability is one of the six scores, or [NoAbility]. It is a fact's value.
type Ability = effects.Value

// The six abilities, and NoAbility.
const (
	// Str is Strength.
	Str Ability = "str"
	// Dex is Dexterity.
	Dex Ability = "dex"
	// Con is Constitution.
	Con Ability = "con"
	// Int is Intelligence.
	Int Ability = "int"
	// Wis is Wisdom.
	Wis Ability = "wis"
	// Cha is Charisma.
	Cha Ability = "cha"
	// NoAbility is a roll tied to no ability score: in the 2014 rules, a
	// death save. It is a value of [FacetAbility] only, so a When can name
	// it and an event can state it; it is never a score, and nothing that is
	// rolled or looked up by its ability ([AskSave], [Use]) takes it.
	NoAbility Ability = "none"
)

// DamageType is a kind of damage. It is a fact's value.
type DamageType = effects.Value

// The thirteen damage types.
const (
	// Acid damage.
	Acid DamageType = "acid"
	// Bludgeoning damage.
	Bludgeoning DamageType = "bludgeoning"
	// Cold damage.
	Cold DamageType = "cold"
	// Fire damage.
	Fire DamageType = "fire"
	// Force damage.
	Force DamageType = "force"
	// Lightning damage.
	Lightning DamageType = "lightning"
	// Necrotic damage.
	Necrotic DamageType = "necrotic"
	// Piercing damage.
	Piercing DamageType = "piercing"
	// Poison damage.
	Poison DamageType = "poison"
	// Psychic damage.
	Psychic DamageType = "psychic"
	// Radiant damage.
	Radiant DamageType = "radiant"
	// Slashing damage.
	Slashing DamageType = "slashing"
	// Thunder damage.
	Thunder DamageType = "thunder"
)

// The other fact values 5e uses.
const (
	// Melee is a FacetReach value.
	Melee effects.Value = "melee"
	// Ranged is a FacetReach value.
	Ranged effects.Value = "ranged"
	// Yes is a yes-or-no fact's yes, and FacetChoice's yes.
	Yes effects.Value = "yes"
	// No is a yes-or-no fact's no, and FacetChoice's no.
	No effects.Value = "no"
	// One is a FacetHands value.
	One effects.Value = "one"
	// Two is a FacetHands value.
	Two effects.Value = "two"
	// Empty is a FacetOtherHand value: nothing in the other hand.
	Empty effects.Value = "empty"
	// Shield is a FacetOtherHand value.
	Shield effects.Value = "shield"
	// Weapon is a FacetOtherHand value.
	Weapon effects.Value = "weapon"
	// Passed is a FacetSave or FacetRoll value.
	Passed effects.Value = "passed"
	// Failed is a FacetSave or FacetRoll value.
	Failed effects.Value = "failed"

	// ModeAdvantage is a FacetMode value and a [Mode] toward advantage.
	ModeAdvantage effects.Value = "advantage"
	// ModeDisadvantage is a FacetMode value and a [Mode] toward
	// disadvantage.
	ModeDisadvantage effects.Value = "disadvantage"
	// ModeNormal is a FacetMode value: neither, or both cancelled.
	ModeNormal effects.Value = "normal"

	// ByAttackRoll is a FacetBy value: delivered by an attack roll.
	ByAttackRoll effects.Value = "attack_roll"
	// BySave is a FacetBy value: delivered by a saving throw.
	BySave effects.Value = "save"

	// CanMove is a FacetWhat value: moving.
	CanMove effects.Value = "move"
	// CanAct is a FacetWhat value: taking actions, bonus actions and
	// reactions.
	CanAct effects.Value = "act"
	// CanReact is a FacetWhat value: taking reactions alone. A status that
	// takes acting away ([CanAct]) takes reacting with it, so a reader of
	// reacting counts both ([CannotAny]); one that takes only reacting
	// leaves actions and bonus actions. Turned takes it (the cleric's Turn
	// Undead, and the paladin's Turn the Unholy, its second giver); the
	// reaction offers' price is what asks it.
	//
	// NOT combat.Member's CanReact(), which asks whether a reaction SLOT is
	// left this turn (the ledger: spent or not). This word asks whether a
	// status FORBIDS reacting, slot or no slot. A reaction needs both. The
	// sheet's slot read folds in what forbids acting today (a character's
	// SlotsLeft asks CanAct); when the reaction offers move to this word,
	// the reaction slot read folds in [CannotReactOf] the same way, so the
	// slot question and this one cannot disagree. Until then nothing asks
	// it, which is why an author's cannot: react is held back.
	CanReact effects.Value = "react"
	// CanNotice is a FacetWhat value: perceiving at all, seeing and
	// hearing (asleep, unconscious). A creature that cannot notice
	// perceives nothing, by sight or without it.
	CanNotice effects.Value = "notice"
	// CanSee is a FacetWhat value: seeing (blinded). A creature that
	// cannot see still notices, and still perceives without sight as far
	// as its blindsight reaches ([SheetRead.SightFeet]).
	CanSee effects.Value = "see"
	// CanSpeak is a FacetWhat value: speaking.
	CanSpeak effects.Value = "speak"
	// CanUnequip is a FacetWhat value: putting away or dropping what is in
	// a hand (shillelagh keeps its club in hand).
	CanUnequip effects.Value = "unequip"

	// RollAttack is a FacetRollKind value: an attack roll.
	RollAttack effects.Value = "attack"
	// RollSave is a FacetRollKind value: a saving throw.
	RollSave effects.Value = "save"
	// RollCheck is a FacetRollKind value: an ability check.
	RollCheck effects.Value = "check"
)

// subjects and facets are the words a status may use in an "on" and in a
// "when". A word that is not here is refused when the status is read, so a
// typo cannot load and then never fire.
var (
	subjects = wordSet(Attack, Attacked, AttackProceeds, Damage, Damaged, Save, Check, Hit,
		AbilityScore, Speed, ArmorClass, Sheet,
		TurnStart, TurnEnd, OtherTurnStart, OtherTurnEnd, ShortRest, ShortRestFinished, LongRest, LongRestFinished,
		Cast, CastSeen, Inspire, Doused, StoodUp, LeftReach, Given, LinkEnded,
		SaveResult, RollResult, Choice, effects.Ends,
		FightStart, FightEnd, LeftFight, RunEnd, Relocated, Lapsed, DroppedToZero, Initiative, MaxHitPoints, HitDice,
		Can, Appearance, Wield, Rolled, OtherAttacked, OtherRolled, LeavingReach, Targeted, effects.Taken,
		Hurt, DeclaresAttack, Sight, Entered, Left, OccupantTurnStart, OccupantRound)
	facets = wordSet(FacetAbility, FacetReach, FacetFinesse, FacetHands, FacetOtherHand, FacetType,
		FacetWeapon, FacetMode, FacetEnemyBesideTarget, FacetAllyBesideTarget, FacetArmored, FacetSeen,
		FacetTargetHurt, FacetSpell, FacetSave, FacetRoll, FacetChoice, FacetFor,
		FacetStatus, FacetGiver, FacetWhose, FacetLink, FacetLeft, effects.Reason,
		FacetCritical, FacetOpportunity, FacetOffHand, FacetSpends, FacetUnarmed, FacetWeaponKind, FacetMonkWeapon,
		FacetItem, FacetSlot, FacetShield, FacetWithin5ft, FacetWithin30ft, FacetHalved, FacetTarget, FacetAttacker, FacetBy,
		FacetHolderSeen, FacetTargetAlly, FacetBesideHolder, FacetHarms, FacetToZero,
		FacetYourTurn, FacetWhat, FacetCount, FacetRollKind, FacetRadiant, FacetForced, FacetProficient,
		FacetRoller, FacetRollerAlly, FacetWithin60ft, FacetHolderHeard)
)

// wordSet is the words given, as a set.
func wordSet[W comparable](words ...W) map[W]bool {
	out := make(map[W]bool, len(words))
	for _, word := range words {
		out[word] = true
	}
	return out
}

// The turn's economy and the payer's pools as a cost. An [Offer]'s Costs
// (an effects.Cost) may name the reserved status TurnCost with the
// resources CostAction, CostBonusAction, CostReaction and CostMovement, and
// the reserved status PoolCost with resource keys of pools on the payer's
// sheet (warding_flare): no creature holds a status of either name; the
// courier prices both parts through the payer's sheet and pays the rest
// with Held.Pay ([SplitCost]). [Game.Check] accepts a cost on either
// without a declared status, and refuses a pool cost that is not a whole
// number above zero; it cannot know the payer's sheet, so it does not check
// a pool's name. A status whose id is TurnCost or PoolCost is refused
// wherever an id is taken ([NewGame], [Game.WithShapes], a world's list,
// [CompileStatus]).
const (
	// TurnCost is the reserved name of the turn's economy in a cost.
	TurnCost = "turn"
	// PoolCost is the reserved name of the payer's pools in a cost: under
	// it, each entry is a resource key on the payer's sheet and how many.
	PoolCost = "pool"
	// CostAction is the action, under TurnCost.
	CostAction = "action"
	// CostBonusAction is the bonus action, under TurnCost.
	CostBonusAction = "bonus_action"
	// CostReaction is the reaction, under TurnCost.
	CostReaction = "reaction"
	// CostMovement is feet of movement, under TurnCost.
	CostMovement = "movement"
)

// turnResources are the resources a cost may name under TurnCost.
var turnResources = map[string]bool{CostAction: true, CostBonusAction: true, CostReaction: true, CostMovement: true}

// The numbers the courier supplies on an event, beside the holder's own,
// by name. A status reads them through [Fill]'s From and By fields.
const (
	// NumberDamage is "damage": on [Damage], the primary component's total;
	// on [Damaged], the component as dealt; on [Hurt] and [DroppedToZero],
	// the blow's total.
	NumberDamage = "damage"
	// NumberRoll is "roll": on [Rolled] and [OtherRolled], and the
	// [Choice] fired back from an offer made there, the d20's kept face.
	NumberRoll = "roll"
	// NumberWeaponDie is "weapon_die": on [Damage] and [Attack] for a weapon
	// attack, the number of faces of the primary weapon component's damage
	// die (12 for a greataxe's 1d12; a versatile weapon's die as wielded).
	// Brutal critical reads it through Bonus.DieFrom. The courier leaves it
	// out when the attack has no weapon die, so a status that names it
	// refuses there.
	NumberWeaponDie = "weapon_die"
	// NumberDamageBonus is raging's damage bonus, given with the status:
	// the rage feature's level table (2, 3 at 9th, 4 at 16th), or an NPC or
	// item rage's fixed number. Raging's Bonus reads it through AmountFrom.
	NumberDamageBonus = "damage_bonus"
	// NumberCritFrom is the lowest d20 that is a critical hit, given with
	// improved critical (19; 18 for Superior Critical). Its CritRange reads
	// it through FromNumber.
	NumberCritFrom = "crit_from"
	// NumberTurnEnds is how many of its holder's turn ends a status given
	// for a count of them lasts (blade ward's 2, commanded's 1): its "turns"
	// resource is sized by it at [Game.Give] (pools.Resource.From).
	NumberTurnEnds = "turn_ends"
	// NumberRounds is how many rounds a status given for a count of rounds
	// lasts (spell_lasting's, the spell's time with one minute ten rounds):
	// its [Count]'s RoundsFrom reads it. Only the giving supplies it.
	NumberRounds = "rounds"
	// NumberUses is how many uses a status holds, given with it: a
	// resource sized {From: NumberUses} is sized by it at [Game.Give]. No
	// rulebook status reads it: the cleric's reaction uses are pools on the
	// sheet a cost names ([PoolCost]).
	NumberUses = "uses"
	// NumberSaveDC is the holder's current spell save DC (8 + proficiency
	// bonus + spellcasting modifier), which the courier puts on every
	// event: a status's own save reads it through AskSave.DCFrom (wrath of
	// the storm), so a level-up or a new score reaches it with nothing
	// given again. A DC that is another creature's is never this one: it
	// is [NumberCasterSaveDC].
	NumberSaveDC = "save_dc"
	// NumberCasterSaveDC is "caster_save_dc": the spell save DC of the
	// creature whose casting gave the status (sanctuary's caster), fixed
	// when it was given. It is supplied only by the giving, never put on
	// an event by the courier; [Game.Give] refuses a status that reads it
	// when the giving does not carry it, so a ward can never fall back on
	// its holder's own DC.
	NumberCasterSaveDC = "caster_save_dc"
	// NumberFeet is a sense's range in feet, given with it (darkvision's
	// 60 off a stat block or a race): its SeesThrough reads it through
	// FeetFrom. Only the giving supplies it.
	NumberFeet = "feet"
	// NumberHalfProficiency is "half_proficiency": half the holder's
	// proficiency bonus, rounded down, one of a character's own numbers
	// beside "proficiency" (Jack of All Trades reads it through AmountFrom).
	NumberHalfProficiency = "half_proficiency"
)

// givenOnly are the numbers only a giving supplies: the courier puts none
// of them on an event, and [Game.Give] refuses a status that reads one its
// giving does not carry. (turn_ends and uses size resources, which Give
// refuses the same way.)
var givenOnly = map[string]bool{NumberRounds: true, NumberCasterSaveDC: true, NumberDamageBonus: true, NumberCritFrom: true, NumberFeet: true}

// Why a status ended, beyond the leaf's own reasons: the value an ending's
// Why reports as Gone.Why and as the [effects.Reason] fact on Ends. The
// first eight are the released author words' reasons (an "ends_on" rule in
// words.go), spelled exactly as they are; the rest are the old conditions'
// reasons that no author word has. [Decode] refuses any other Why.
const (
	// ReasonRunEnded is "ends when the run ends".
	ReasonRunEnded effects.Value = "run_ended"
	// ReasonRested is "ends at the next rest" (the old conditions' "rest").
	ReasonRested effects.Value = "rested"
	// ReasonFightStarted is "ends when a fight the holder is in starts".
	ReasonFightStarted effects.Value = "fight_started"
	// ReasonFightEnded is "ends when the fight ends" (the old "combat_end",
	// "combat_ended").
	ReasonFightEnded effects.Value = "fight_ended"
	// ReasonLeftFight is "ends when the holder is out of the fight"
	// ([LeftFight]): it left a fight that goes on, or the fight ended.
	ReasonLeftFight effects.Value = "left_fight"
	// ReasonRelocated is "ends when the holder is relocated".
	ReasonRelocated effects.Value = "relocated"
	// ReasonNextTurn is "ends when the holder's next turn starts".
	ReasonNextTurn effects.Value = "next_turn"
	// ReasonDroppedToZero is "ends when the holder drops to zero hit points"
	// (the old "unconscious", "caster_down").
	ReasonDroppedToZero effects.Value = "dropped_to_zero"
	// ReasonDamaged is "ends when its holder takes damage" (the old
	// concentration "damage").
	ReasonDamaged effects.Value = "damaged"
	// ReasonExpired is a count of turns or rounds running out (the old
	// "expired", "duration", "duration_expired").
	ReasonExpired effects.Value = "expired"
	// ReasonConsumed is a status used up by what it is for (true strike,
	// guiding bolt, vicious mockery).
	ReasonConsumed effects.Value = "consumed"
	// ReasonDeparted is the holder leaving the run (resolution's
	// DepartedReason).
	ReasonDeparted effects.Value = "departed"
	// ReasonRecast is a status displaced by a new casting: concentration
	// by another spell, or a spell's status by the same caster casting it
	// again on the same creature.
	ReasonRecast effects.Value = "recast"
	// ReasonMembersEmpty is concentration whose last linked status is gone.
	ReasonMembersEmpty effects.Value = "members_empty"
	// ReasonNoCombatActivity is rage ending at a turn without an attack or
	// a hurt.
	ReasonNoCombatActivity effects.Value = "no_combat_activity"
	// ReasonStoodUp is prone ending because its holder stood up.
	ReasonStoodUp effects.Value = "stood_up"
	// ReasonCured is a status ended by a cure given to its holder
	// (poisoned by an antidote).
	ReasonCured effects.Value = "cured"
	// ReasonBroken is a ward broken by its own holder (sanctuary ending
	// on its holder's attack or harmful cast).
	ReasonBroken effects.Value = "broken"
	// ReasonGiven is a status ended by its holder being given another
	// that ends it (ends_when_given, and a count of turns or rounds
	// halved to nothing by a giving); the Given event names which.
	ReasonGiven effects.Value = "given"
	// ReasonSaved is a status its holder threw off with a saving throw made:
	// a giving's until save, or an author's save_when that ends on success.
	ReasonSaved effects.Value = "saved"
	// ReasonSaveFailed is a status ended by its holder failing a saving
	// throw: an author's save_when that ends on failure.
	ReasonSaveFailed effects.Value = "save_failed"
	// ReasonConcentrationBroken is a spell's status ended because its
	// caster's concentration ended: the reason concentrating's [End] gives
	// what carries its link, whatever ended the concentration.
	ReasonConcentrationBroken effects.Value = "concentration_broken"
	// ReasonLetGo is a status ended because the one who kept it up let go:
	// the reason an author's kept record (kept_by) gives what carries its
	// link when it was ended by anything but a time or an occasion
	// ([WhyAsKeptEnded]).
	ReasonLetGo effects.Value = "let_go"
	// ReasonDoused is a status ended by being put out with water ([Doused]):
	// an author's `ends_on: doused`.
	ReasonDoused effects.Value = "doused"
)

// Why a host ends a status, beyond any ending's own: the reasons resolution
// writes when it, not a status's rule, ends one. They are worded like every
// reason ([Game.EndedWords]) and are no author's word: [Decode] refuses one
// as an ending's Why.
const (
	// ReasonClosed is a place's status ended because the host closed the
	// place (a row or a state of the site closing it). It says nothing the
	// status's own words said: the host cannot know whether the row was a
	// dousing.
	ReasonClosed effects.Value = "closed"
	// ReasonRestarted is a kept giving's benefit ended because the same
	// giving was made again and did not make it again.
	ReasonRestarted effects.Value = "restarted"
)

// hostReasons are the reasons a host writes ([ReasonClosed],
// [ReasonRestarted]).
var hostReasons = map[effects.Value]bool{ReasonClosed: true, ReasonRestarted: true}

// reasons are the Why values an ending may write.
var reasons = map[effects.Value]bool{
	ReasonRunEnded: true, ReasonRested: true, ReasonFightStarted: true, ReasonFightEnded: true, ReasonLeftFight: true,
	ReasonRelocated: true, ReasonNextTurn: true, ReasonDroppedToZero: true, ReasonDamaged: true,
	ReasonExpired: true, ReasonConsumed: true, ReasonDeparted: true, ReasonRecast: true,
	ReasonMembersEmpty: true, ReasonNoCombatActivity: true, ReasonStoodUp: true, ReasonCured: true,
	ReasonBroken: true, ReasonGiven: true, ReasonSaved: true, ReasonSaveFailed: true,
	ReasonConcentrationBroken: true, ReasonLetGo: true, ReasonDoused: true,
}

// NoCapacity is [FacetSpends] for an attack that spends no banked capacity.
const NoCapacity effects.Value = "none"
