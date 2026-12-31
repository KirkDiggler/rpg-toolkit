// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

// The status sets the bench at prototypes/effects/status wrote, carried
// over with the data the leaf now asks for: every status writes "again"
// (the bench's unwritten again was replace), an effect with once_per and an
// ending with unless carry a name.

// benchArmorOfAgathys is from the bench's agathys_test.go.
//
// Armor of Agathys: a ward of 5 that damage eats into. While any is left, a
// creature that hits the holder in melee takes 5 cold damage. It ends when
// the ward is empty.
const benchArmorOfAgathys = `{"again": "replace",
  "resources": {"ward": {"max": 5, "start": 5}}, "ends_when_empty": ["ward"],
  "effects": [
    {"on": ["hurt"], "when": [{"reach": ["melee"]}], "do": [{"kind": "damage", "amount": 5, "type": "cold", "to": "attacker"}]},
    {"on": ["hurt"], "drain": {"ward": "damage"}}
  ]
}`

// benchCommandedToFlee is from the bench's agathys_test.go.
//
// Command, "flee": on its next turn the holder moves away from whoever gave
// the command, as far as it can. Then it is over.
const benchCommandedToFlee = `{"again": "replace",
  "ends": [{"on": ["turn_start"]}],
  "effects": [
    {"on": ["turn_start"],
     "do": [{"kind": "move", "away": "giver", "feet": "speed"}]}
  ]
}`

// benchBurning is from the bench's agathys_test.go.
//
// Burning: at the start of each of its turns the holder takes 3 fire damage
// and is seen in flames. It lasts three turns, or until water puts it out.
const benchBurning = `{"again": "replace",
  "resources": {"turns": {"max": 3, "start": 3}}, "ends_when_empty": ["turns"],
  "effects": [
    {"on": ["turn_start"], "drain": {"turns": 1},
     "do": [{"kind": "damage", "amount": 3, "type": "fire", "to": "holder"},
            {"kind": "show", "what": "flames"}]},
    {"on": ["doused"], "drain": {"turns": "all"}}
  ]
}`

// benchBook is from the bench's apply_test.go.
//
// Statuses that give statuses.
const benchBook = `{
  "cowards-buckler": {"again": "replace", "effects": [
    {"on": ["turn_start"], "do": [{"kind": "apply", "status": "guard-up", "to": "holder"}]}
  ]},
  "guard-up": {"again": "replace", "ends": [{"on": ["attack"]}], "effects": [
    {"on": ["armor_class"], "do": [{"kind": "bonus", "amount": 2}]}
  ]},
  "rusty-blade": {"again": "replace", "effects": [
    {"on": ["damage"], "do": [{"kind": "apply", "status": "bleeding", "to": "target"}]}
  ]},
  "bleeding": {"again": "stack", "effects": [
    {"on": ["turn_start"], "do": [{"kind": "damage", "amount": 1, "type": "slashing", "to": "holder"}]}
  ]},
  "wolfs-bite": {"again": "replace", "effects": [
    {"on": ["damage"], "do": [{"kind": "apply", "status": "prone", "to": "target"}]}
  ]},
  "prone": {"again": "replace", "ends": [{"on": ["stood_up"]}], "effects": [
    {"on": ["attack"], "do": [{"kind": "mode", "toward": "disadvantage"}]},
    {"on": ["attacked"], "when": [{"reach": ["melee"]}], "do": [{"kind": "mode", "toward": "advantage"}]},
    {"on": ["attacked"], "when": [{"reach": ["ranged"]}], "do": [{"kind": "mode", "toward": "disadvantage"}]}
  ]}
}`

// benchFires is from the bench's apply_test.go.
//
// Burning with holes, and three things that set a creature alight, each in
// its own way. The flame-tongue's own hole is filled when the sword is
// given, and passes straight through to the burning it applies.
const benchFires = `{
  "burning": {"again": "replace", "resources": {"turns": {"max": "$turns", "start": "$turns"}}, "ends_when_empty": ["turns"], "effects": [
    {"on": ["turn_start"], "drain": {"turns": 1},
     "do": [{"kind": "damage", "amount": "$damage", "type": "fire", "to": "holder"}]}
  ]},
  "alchemists-fire": {"again": "replace", "effects": [
    {"on": ["damage"], "do": [{"kind": "apply", "status": "burning", "to": "target", "with": {"turns": 2, "damage": 1}}]}
  ]},
  "dragons-breath": {"again": "replace", "effects": [
    {"on": ["damage"], "do": [{"kind": "apply", "status": "burning", "to": "target", "with": {"turns": 3, "damage": 5}}]}
  ]},
  "flame-tongue": {"again": "replace", "effects": [
    {"on": ["damage"], "do": [{"kind": "apply", "status": "burning", "to": "target", "with": {"turns": 1, "damage": "$heat"}}]}
  ]},
  "wet-match": {"again": "replace", "effects": [
    {"on": ["damage"], "do": [{"kind": "apply", "status": "burning", "to": "target", "with": {"turns": 1}}]}
  ]}
}`

// benchEndings is from the bench's apply_test.go.
//
// A berserker's frenzy leaves exhaustion behind however it ends: by running
// out, or by someone calming it early.
const benchEndings = `{
  "frenzy": {"again": "replace", "resources": {"rounds": {"max": 2, "start": 2}}, "ends_when_empty": ["rounds"], "effects": [
    {"on": ["damage"], "do": [{"kind": "bonus", "amount": 2}]},
    {"on": ["turn_end"], "drain": {"rounds": 1}},
    {"on": ["ends"], "do": [{"kind": "apply", "status": "exhaustion", "to": "holder"}]}
  ]},
  "exhaustion": {"again": "stack", "effects": [
    {"on": ["check"], "do": [{"kind": "mode", "toward": "disadvantage"}]}
  ]},
  "calm-emotions": {"again": "replace", "effects": [
    {"on": ["cast"], "do": [{"kind": "end", "status": "frenzy", "to": "target"}]}
  ]}
}`

// benchChoices is from the bench's choice_test.go.
//
// The holder chooses. An effect offers; the answer comes back as an event;
// another effect of the same status spends and does, if the answer was yes.
const benchChoices = `{
  "battle-master": {"again": "replace", "resources": {"dice": {"max": "$dice", "start": "$dice"}}, "effects": [
    {"on": ["damage"], "when": [{"weapon": ["yes"]}],
     "do": [{"kind": "offer", "to": "holder", "for": "trip attack", "label": "Trip Attack", "says": "Use Trip Attack?", "costs": {"battle-master": {"dice": 1}}}]},
    {"on": ["choice"], "when": [{"for": ["trip attack"], "choice": ["yes"]}],
     "do": [{"kind": "bonus", "dice": "1d8"},
            {"kind": "save", "to": "target", "ability": "str", "dc": "$dc", "for": "trip attack"}]},
    {"on": ["save_result"], "when": [{"for": ["trip attack"], "save": ["failed"]}],
     "do": [{"kind": "apply", "status": "prone", "to": "saver"}]},
    {"on": ["short_rest"], "fill": {"dice": "all"}}
  ]},
  "prone": {"again": "replace", "effects": [
    {"on": ["attacked"], "when": [{"reach": ["melee"]}], "do": [{"kind": "mode", "toward": "advantage"}]}
  ]},
  "bardic-inspiration": {"again": "replace", "resources": {"uses": {"max": "$uses", "start": "$uses"}}, "effects": [
    {"on": ["inspire"], "drain": {"uses": 1},
     "do": [{"kind": "apply", "status": "inspired", "to": "target", "with": {"die": "$die"}}]}
  ]},
  "inspired": {"again": "replace", "resources": {"die": {"max": 1, "start": 1}}, "ends_when_empty": ["die"], "effects": [
    {"on": ["attack", "check", "save"], "do": [{"kind": "offer", "to": "holder", "for": "bardic-inspiration", "label": "Bardic Inspiration", "says": "Use Bardic Inspiration?"}]},
    {"on": ["choice"], "when": [{"for": ["bardic-inspiration"], "choice": ["yes"]}], "drain": {"die": 1},
     "do": [{"kind": "bonus", "dice": "$die"}]}
  ]}
}`

// benchBroken is from the bench's compile_test.go.
//
// A book with one of each thing Compile finds.
const benchBroken = `{
  "spell-slots": {"again": "replace", "resources": {"slots": {"max": 2, "start": 2}}},
  "divine-smite": {"again": "replace", "effects": [
    {"on": ["damage"], "from": "spell-slot", "drain": {"slots": 1}},
    {"on": ["damage"], "from": "spell-slots", "when": [{"slot": ["some"]}], "drain": {"slits": 1}}
  ]},
  "bless": {"again": "replace", "effects": [{"on": ["cast"], "do": [
    {"kind": "apply", "status": "blesed"},
    {"kind": "apply", "status": "concentrating", "with": {"lnik": "bless#1"}},
    {"kind": "end", "status": "bane"}
  ]}]},
  "concentrating": {"again": "replace", "effects": [
    {"on": ["hurt"], "do": [{"kind": "save", "to": "holder", "ability": "con", "dc": 10, "for": "concentration"}]},
    {"on": ["save_result"], "when": [{"for": ["concentraton"], "save": ["failed"]}]},
    {"on": ["ends"], "do": [{"kind": "end", "link": "$link"}]}
  ]},
  "battle-master": {"again": "replace", "resources": {"dice": {"max": 2, "start": 2}}, "effects": [
    {"on": ["damage"], "do": [{"kind": "offer", "to": "holder", "for": "trip attack", "label": "Trip Attack", "says": "Use Trip Attack?", "costs": {"battle-mastr": {"dice": 1}, "battle-master": {"dise": 1}}},
                              {"kind": "offer", "to": "holder", "for": "riposte", "label": "Riposte", "says": "Use Riposte?"}]},
    {"on": ["choice"], "when": [{"for": ["trip attack"], "choice": ["yes"]}], "drain": {"dice": 2}}
  ]}
}`

// benchSpells is from the bench's concentration_test.go.
//
// Concentration. A spell gives its statuses and "concentrating" under one
// link. When concentrating ends, for any reason, it ends everything on
// everyone that carries its link.
const benchSpells = `{
  "bless": {"again": "replace", "effects": [
    {"on": ["cast"], "do": [
      {"kind": "apply", "status": "blessed", "to": "targets", "link": "$link"},
      {"kind": "apply", "status": "concentrating", "to": "holder", "link": "$link", "with": {"link": "$link"}}]}
  ]},
  "hex": {"again": "replace", "effects": [
    {"on": ["cast"], "do": [
      {"kind": "apply", "status": "hexed", "to": "targets", "link": "$link"},
      {"kind": "apply", "status": "concentrating", "to": "holder", "link": "$link", "with": {"link": "$link"}}]}
  ]},
  "blessed": {"again": "replace", "effects": [
    {"on": ["attack", "save"], "do": [{"kind": "bonus", "dice": "1d4"}]}
  ]},
  "hexed": {"again": "replace", "effects": [
    {"on": ["check"], "do": [{"kind": "mode", "toward": "disadvantage"}]}
  ]},
  "concentrating": {"again": "replace", "ends": [{"on": ["hurt"], "when": [{"save": ["failed"]}]}], "effects": [
    {"on": ["ends"], "do": [{"kind": "end", "link": "$link", "to": "everyone"}]}
  ]}
}`

// benchConditions is from the bench's conditions_test.go.
//
// Every condition, feature and spell the examples hold, written as data.
// Each is its resources and rules; each rule reads: on these events, when
// these facts hold, at this cost, do these things.
const benchConditions = `{
  "paralyzed": {"again": "replace", "effects": [
    {"on": ["save"], "when": [{"ability": ["str", "dex"]}], "do": [{"kind": "auto_fail"}]},
    {"on": ["attacked"], "do": [{"kind": "mode", "toward": "advantage"}]}
  ]},
  "blinded": {"again": "replace", "effects": [
    {"on": ["attacked"], "do": [{"kind": "mode", "toward": "advantage"}]},
    {"on": ["attack"], "do": [{"kind": "mode", "toward": "disadvantage"}]}
  ]},
  "rage": {"again": "replace", "ends": [{"name": "keeps going", "on": ["turn_end"], "unless": ["attack", "hurt"]}], "effects": [
    {"on": ["check", "save"], "when": [{"ability": ["str"]}], "do": [{"kind": "mode", "toward": "advantage"}]},
    {"on": ["damage"], "when": [{"reach": ["melee"], "ability": ["str"]}], "do": [{"kind": "bonus", "amount": 2}]},
    {"on": ["damaged"], "when": [{"type": ["bludgeoning", "piercing", "slashing"]}], "do": [{"kind": "resistance"}]}
  ]},
  "bless": {"again": "replace", "effects": [
    {"on": ["attack", "save"], "do": [{"kind": "bonus", "dice": "1d4"}]}
  ]},
  "giant-strength": {"again": "replace", "effects": [
    {"on": ["ability_score"], "when": [{"ability": ["str"]}], "do": [{"kind": "bonus", "amount": 2}]}
  ]},
  "ray-of-frost": {"again": "replace", "effects": [
    {"on": ["speed"], "do": [{"kind": "bonus", "amount": -10}]}
  ]},
  "archery": {"again": "replace", "effects": [
    {"on": ["attack"], "when": [{"reach": ["ranged"]}], "do": [{"kind": "bonus", "amount": 2}]}
  ]},
  "dueling": {"again": "replace", "effects": [
    {"on": ["damage"], "when": [{"reach": ["melee"], "hands": ["one"], "other_hand": ["empty", "shield"]}],
     "do": [{"kind": "bonus", "amount": 2}]}
  ]},
  "sneak-attack": {"again": "replace", "effects": [
    {"name": "sneak-attack", "on": ["damage"], "once_per": "turn_start",
     "when": [{"finesse": ["yes"], "mode": ["advantage"]},
              {"reach": ["ranged"], "mode": ["advantage"]},
              {"finesse": ["yes"], "enemy_beside_target": ["yes"], "mode": ["advantage", "normal"]},
              {"reach": ["ranged"], "enemy_beside_target": ["yes"], "mode": ["advantage", "normal"]}],
     "do": [{"kind": "bonus", "dice": "1d6"}]}
  ]}
}`

// benchArmorOfAgathysTemplate is from the bench's give_test.go.
//
// Armor of Agathys with holes. Whoever casts it works out the numbers and
// gives them; the status holds no arithmetic.
const benchArmorOfAgathysTemplate = `{"again": "replace",
  "resources": {"ward": {"max": "$ward", "start": "$ward"}},
  "ends_when_empty": ["ward"],
  "effects": [
    {"on": ["hurt"], "when": [{"reach": ["melee"]}],
     "do": [{"kind": "damage", "amount": "$cold", "type": "cold", "to": "attacker"}]},
    {"on": ["hurt"], "drain": {"ward": "damage"}}
  ]
}`

// benchRageDamageTemplate is from the bench's give_test.go.
//
// Rage and sneak-attack, with the one number that grows by level as a hole.
const benchRageDamageTemplate = `{"again": "replace", "effects": [
  {"on": ["damage"], "when": [{"reach": ["melee"], "ability": ["str"]}],
   "do": [{"kind": "bonus", "amount": "$rage_damage"}]}
]}`

// benchSneakAttackTemplate is from the bench's give_test.go.
const benchSneakAttackTemplate = `{"again": "replace", "effects": [
  {"on": ["damage"], "when": [{"finesse": ["yes"], "mode": ["advantage"]}],
   "do": [{"kind": "bonus", "dice": "$dice"}]}
]}`

// benchLifecycle is from the bench's lifecycle_test.go.
//
// Four statuses that used a resource only to remember something, written
// with lifecycle rules: nothing is paid, and none of them has a pool.
//
//	sneak-attack    was a pool of 1, drained by the bonus, filled at turn start
//	rage            was two pools: "continuation", and "raging" to run out
//	dodging         was a pool of 1, drained at turn start so it would end
//	concentrating   was a pool of 1, drained by a failed save so it would end
const benchLifecycle = `{
  "sneak-attack": {"again": "replace", "effects": [
    {"name": "sneak-attack", "on": ["damage"], "when": [{"finesse": ["yes"]}], "once_per": "turn_start",
     "do": [{"kind": "bonus", "dice": "1d6"}]}
  ]},
  "rage": {"again": "replace", "ends": [{"name": "keeps going", "on": ["turn_end"], "unless": ["attack", "hurt"]}], "effects": [
    {"on": ["damage"], "when": [{"reach": ["melee"]}], "do": [{"kind": "bonus", "amount": 2}]}
  ]},
  "dodging": {"again": "replace", "ends": [{"on": ["turn_start"]}], "effects": [
    {"on": ["attacked"], "do": [{"kind": "mode", "toward": "disadvantage"}]}
  ]},
  "concentrating": {"again": "replace", "ends": [{"on": ["save_result"], "when": [{"for": ["concentration"], "save": ["failed"]}]}], "effects": [
    {"on": ["hurt"], "do": [{"kind": "save", "to": "holder", "ability": "con", "dc": 10, "for": "concentration"}]},
    {"on": ["ends"], "do": [{"kind": "end", "link": "$link", "to": "everyone"}]}
  ]}
}`

// benchPooled is from the bench's pool_test.go.
//
// A when that reads the status's own pool: "dice" is some or empty.
//
// "desperate" has two luck, spends one on each attack, and has advantage
// once luck is empty. The attack that spends the last luck is normal: a
// when sees the pool as it was when the event arrived.
const benchPooled = `{
  "battle-master": {"again": "replace", "resources": {"dice": {"max": 1, "start": 1}}, "effects": [
    {"on": ["damage"], "when": [{"weapon": ["yes"], "dice": ["some"]}],
     "do": [{"kind": "offer", "to": "holder", "for": "trip attack", "label": "Trip Attack", "says": "Use Trip Attack?", "costs": {"battle-master": {"dice": 1}}}]},
    {"on": ["choice"], "when": [{"for": ["trip attack"], "choice": ["yes"]}],
     "do": [{"kind": "bonus", "dice": "1d8"}]},
    {"on": ["short_rest"], "fill": {"dice": "all"}}
  ]},
  "cowards-buckler": {"again": "replace", "resources": {"guard": {"max": 1, "start": 1}}, "effects": [
    {"on": ["armor_class"], "when": [{"guard": ["some"]}], "do": [{"kind": "bonus", "amount": 2}]},
    {"on": ["attack"], "drain": {"guard": "all"}},
    {"on": ["turn_start"], "fill": {"guard": "all"}}
  ]},
  "desperate": {"again": "replace", "resources": {"luck": {"max": 2, "start": 2}}, "effects": [
    {"on": ["attack"], "when": [{"luck": ["some"]}], "drain": {"luck": 1}},
    {"on": ["attack"], "when": [{"luck": ["empty"]}], "do": [{"kind": "mode", "toward": "advantage"}]}
  ]}
}`

// benchReactions is from the bench's reaction_test.go.
//
// Shield costs the reaction and a spell slot when its holder is hit, and
// may turn that hit into a miss. An opportunity-attack costs the reaction,
// when someone leaves the holder's reach. The bench held a "turn" status
// with an action and a reaction, filled at turn start; here "turn" is the
// reserved name of the sheet's own economy (status.TurnCost), priced by the
// courier, and no status holds it.
const benchReactions = `{
  "spell-slots": {"again": "replace", "resources": {"slots": {"max": "$slots", "start": "$slots"}}},
  "shield": {"again": "replace", "effects": [
    {"on": ["hit"],
     "do": [{"kind": "offer", "to": "holder", "for": "shield", "label": "Shield", "says": "Use Shield?", "costs": {"turn": {"reaction": 1}, "spell-slots": {"slots": 1}}}]},
    {"on": ["choice"], "when": [{"for": ["shield"], "choice": ["yes"]}],
     "do": [{"kind": "apply", "status": "shielded", "to": "holder"}]}
  ]},
  "shielded": {"again": "replace", "ends": [{"on": ["turn_start"]}], "effects": [
    {"on": ["armor_class"], "do": [{"kind": "bonus", "amount": 5}]}
  ]},
  "opportunity-attack": {"again": "replace", "effects": [
    {"on": ["left_reach"],
     "do": [{"kind": "offer", "to": "holder", "for": "opportunity-attack", "label": "Opportunity Attack", "says": "Use Opportunity Attack?", "costs": {"turn": {"reaction": 1}}}]},
    {"on": ["choice"], "when": [{"for": ["opportunity-attack"], "choice": ["yes"]}],
     "do": [{"kind": "strike", "to": "mover"}]}
  ]}
}`

// benchFight is from the bench's round_test.go.
//
// Everything four creatures bring to one fight.
const benchFight = `{
  "bless": {"again": "replace", "effects": [
    {"on": ["cast"], "do": [
      {"kind": "apply", "status": "blessed", "to": "targets", "link": "$link"},
      {"kind": "apply", "status": "concentrating", "to": "holder", "link": "$link", "with": {"link": "$link"}}]}
  ]},
  "blessed": {"again": "replace", "effects": [
    {"on": ["attack", "save"], "do": [{"kind": "bonus", "dice": "1d4"}]}
  ]},
  "concentrating": {"again": "replace", "ends": [{"on": ["save_result"], "when": [{"for": ["concentration"], "save": ["failed"]}]}], "effects": [
    {"on": ["hurt"], "do": [{"kind": "save", "to": "holder", "ability": "con", "dc": 10, "for": "concentration"}]},
    {"on": ["ends"], "do": [{"kind": "end", "link": "$link", "to": "everyone"}]}
  ]},
  "sneak-attack": {"again": "replace", "effects": [
    {"name": "sneak-attack", "on": ["damage"], "once_per": "turn_start",
     "when": [{"finesse": ["yes"], "mode": ["advantage"]},
              {"finesse": ["yes"], "enemy_beside_target": ["yes"], "mode": ["advantage", "normal"]}],
     "do": [{"kind": "bonus", "dice": "1d6"}]}
  ]},
  "battle-master": {"again": "replace", "resources": {"dice": {"max": "$dice", "start": "$dice"}}, "effects": [
    {"on": ["damage"], "when": [{"weapon": ["yes"], "dice": ["some"]}],
     "do": [{"kind": "offer", "to": "holder", "for": "trip attack", "label": "Trip Attack", "says": "Use Trip Attack?", "costs": {"battle-master": {"dice": 1}}}]},
    {"on": ["choice"], "when": [{"for": ["trip attack"], "choice": ["yes"]}],
     "do": [{"kind": "bonus", "dice": "1d8"},
            {"kind": "save", "to": "target", "ability": "str", "dc": "$dc", "for": "trip attack"}]},
    {"on": ["save_result"], "when": [{"for": ["trip attack"], "save": ["failed"]}],
     "do": [{"kind": "apply", "status": "prone", "to": "saver"}]}
  ]},
  "prone": {"again": "replace", "effects": [
    {"on": ["attack"], "do": [{"kind": "mode", "toward": "disadvantage"}]},
    {"on": ["attacked"], "when": [{"reach": ["melee"]}], "do": [{"kind": "mode", "toward": "advantage"}]}
  ]}
}`

// benchStored is from the bench's saved_test.go.
//
// Statuses saved half-way through and loaded again.
const benchStored = `{
  "armor-of-agathys": {"again": "replace", "resources": {"ward": {"max": "$ward", "start": "$ward"}}, "ends_when_empty": ["ward"], "effects": [
    {"on": ["hurt"], "when": [{"reach": ["melee"]}],
     "do": [{"kind": "damage", "amount": "$cold", "type": "cold", "to": "attacker"}]},
    {"on": ["hurt"], "drain": {"ward": "damage"}}
  ]},
  "blessed": {"again": "replace", "effects": [
    {"on": ["attack", "save"], "do": [{"kind": "bonus", "dice": "1d4"}]}
  ]},
  "concentrating": {"again": "replace", "ends": [{"on": ["hurt"], "when": [{"save": ["failed"]}]}], "effects": [
    {"on": ["ends"], "do": [{"kind": "end", "link": "$link", "to": "everyone"}]}
  ]}
}`

// benchSaves is from the bench's saves_test.go.
//
// Saves that change things. An effect asks for a save; the result comes
// back as an event; another effect of the same status goes on from it.
const benchSaves = `{
  "wolfs-bite": {"again": "replace", "effects": [
    {"on": ["damage"], "do": [{"kind": "save", "to": "target", "ability": "str", "dc": 11, "for": "bite"}]},
    {"on": ["save_result"], "when": [{"for": ["bite"], "save": ["failed"]}],
     "do": [{"kind": "apply", "status": "prone", "to": "saver"}]}
  ]},
  "prone": {"again": "replace", "effects": [
    {"on": ["attacked"], "when": [{"reach": ["melee"]}], "do": [{"kind": "mode", "toward": "advantage"}]}
  ]},
  "burning-hands": {"again": "replace", "effects": [
    {"on": ["cast"], "do": [{"kind": "save", "to": "targets", "ability": "dex", "dc": 13, "for": "burning-hands"}]},
    {"on": ["save_result"], "when": [{"for": ["burning-hands"], "save": ["failed"]}],
     "do": [{"kind": "damage", "amount": "$full", "type": "fire", "to": "saver"}]},
    {"on": ["save_result"], "when": [{"for": ["burning-hands"], "save": ["passed"]}],
     "do": [{"kind": "damage", "amount": "$half", "type": "fire", "to": "saver"}]}
  ]},
  "danger-sense": {"again": "replace", "effects": [
    {"on": ["save"], "when": [{"ability": ["dex"]}], "do": [{"kind": "mode", "toward": "advantage"}]}
  ]},
  "paralyzed": {"again": "replace", "effects": [
    {"on": ["save"], "when": [{"ability": ["str", "dex"]}], "do": [{"kind": "auto_fail"}]}
  ]},
  "blessed": {"again": "replace", "effects": [
    {"on": ["attack", "save"], "do": [{"kind": "bonus", "dice": "1d4"}]}
  ]},
  "concentrating": {"again": "replace", "ends": [{"on": ["save_result"], "when": [{"for": ["concentration"], "save": ["failed"]}]}], "effects": [
    {"on": ["hurt"], "do": [{"kind": "save", "to": "holder", "ability": "con", "dc": 10, "for": "concentration"}]},
    {"on": ["ends"], "do": [{"kind": "end", "link": "$link", "to": "everyone"}]}
  ]}
}`

// benchShared is from the bench's shared_test.go.
//
// A pool two statuses share. The slots are a status of their own. Divine
// smite and a spell each have effects that work "from" it: they drain it,
// and their whens read it, as if it were their own.
const benchShared = `{
  "spell-slots": {"again": "replace", "resources": {"slots": {"max": "$slots", "start": "$slots"}}, "effects": [
    {"on": ["long_rest"], "fill": {"slots": "all"}}
  ]},
  "divine-smite": {"again": "replace", "effects": [
    {"on": ["damage"], "from": "spell-slots", "when": [{"weapon": ["yes"], "slots": ["some"]}],
     "do": [{"kind": "offer", "to": "holder", "for": "divine-smite", "label": "Divine Smite", "says": "Use Divine Smite?", "costs": {"spell-slots": {"slots": 1}}}]},
    {"on": ["choice"], "when": [{"for": ["divine-smite"], "choice": ["yes"]}],
     "do": [{"kind": "bonus", "dice": "2d8"}]}
  ]},
  "shield-of-faith": {"again": "replace", "effects": [
    {"on": ["cast"], "from": "spell-slots", "drain": {"slots": 1},
     "do": [{"kind": "apply", "status": "shielded", "to": "holder"}]}
  ]},
  "shielded": {"again": "replace", "effects": [
    {"on": ["armor_class"], "do": [{"kind": "bonus", "amount": 2}]}
  ]}
}`

// benchSurvey is from the bench's survey_test.go.
//
// A survey: more features from levels 1 to 3, and some made-up items, written
// in today's shape with nothing added to either package. Each one here loads
// and runs. The words they use that status does not name (armor_class,
// armored, seen, target_hurt, weapon, ally_beside_target) are plain strings: the
// leaf matches them all the same. Hunter's mark asks whether the target holds
// the status it marks with, hunted, by its id (target_holds:hunted).
const benchSurvey = `{
  "defense": {"again": "replace", "effects": [
    {"on": ["armor_class"], "when": [{"armored": ["yes"]}], "do": [{"kind": "bonus", "amount": 1}]}
  ]},
  "shield-of-faith": {"again": "replace", "effects": [
    {"on": ["armor_class"], "do": [{"kind": "bonus", "amount": 2}]}
  ]},
  "danger-sense": {"again": "replace", "effects": [
    {"on": ["save"], "when": [{"ability": ["dex"], "seen": ["yes"]}], "do": [{"kind": "mode", "toward": "advantage"}]}
  ]},
  "hunters-mark": {"again": "replace", "effects": [
    {"on": ["damage"], "when": [{"target_holds:hunted": ["yes"]}], "do": [{"kind": "bonus", "dice": "1d6"}]}
  ]},
  "hunted": {"again": "replace", "told": "never", "ends": [{"on": ["long_rest"]}]},
  "colossus-slayer": {"again": "replace", "effects": [
    {"name": "colossus-slayer", "on": ["damage"], "when": [{"weapon": ["yes"], "target_hurt": ["yes"]}], "once_per": "turn_start",
     "do": [{"kind": "bonus", "dice": "1d8"}]}
  ]},
  "divine-favor": {"again": "replace", "effects": [
    {"on": ["damage"], "when": [{"weapon": ["yes"]}], "do": [{"kind": "bonus", "dice": "1d4"}]}
  ]},
  "dodging": {"again": "replace", "ends": [{"on": ["turn_start"]}], "effects": [
    {"on": ["attacked"], "when": [{"seen": ["yes"]}], "do": [{"kind": "mode", "toward": "disadvantage"}]},
    {"on": ["save"], "when": [{"ability": ["dex"]}], "do": [{"kind": "mode", "toward": "advantage"}]}
  ]},
  "guiding-bolts-mark": {"again": "replace", "ends": [{"on": ["attacked"]}], "effects": [
    {"on": ["attacked"], "do": [{"kind": "mode", "toward": "advantage"}]}
  ]},
  "stormcallers-ring": {"again": "replace", "resources": {"charge": {"max": 1, "start": 0}}, "effects": [
    {"on": ["damaged"], "when": [{"type": ["lightning"]}], "do": [{"kind": "resistance"}]},
    {"on": ["hurt"], "when": [{"type": ["lightning"]}], "fill": {"charge": 1}},
    {"on": ["damage"], "drain": {"charge": 1}, "do": [{"kind": "bonus", "dice": "1d8"}]}
  ]},
  "pack-tactics": {"again": "replace", "effects": [
    {"on": ["attack"], "when": [{"ally_beside_target": ["yes"]}], "do": [{"kind": "mode", "toward": "advantage"}]}
  ]},
  "cowards-buckler": {"again": "replace", "ends": [{"on": ["attack"]}], "effects": [
    {"on": ["armor_class"], "do": [{"kind": "bonus", "amount": 2}]}
  ]}
}`

// benchRefusals is from the bench's table_test.go.
//
// Three things a Table refuses. Compile passes all of this book: none of
// it can be seen from the data.
const benchRefusals = `{
  "hiccups": {"again": "replace", "effects": [
    {"on": ["ends"], "do": [{"kind": "apply", "status": "hiccups", "to": "holder"}]}
  ]},
  "fright": {"again": "replace", "effects": [
    {"on": ["hurt"], "do": [{"kind": "apply", "status": "hiccups", "to": "holder"}]}
  ]},
  "poison": {"again": "replace", "effects": [
    {"on": ["turn_start"], "do": [{"kind": "save", "to": "holder", "ability": "con", "dc": 12, "for": "poison"}]},
    {"on": ["save_result"], "when": [{"for": ["poison"], "save": ["failed"]}],
     "do": [{"kind": "damage", "amount": 3, "type": "poison", "to": "holder"}]}
  ]},
  "shove": {"again": "replace", "effects": [
    {"on": ["damage"], "do": [{"kind": "apply", "status": "poison", "to": "target"}]}
  ]}
}`
