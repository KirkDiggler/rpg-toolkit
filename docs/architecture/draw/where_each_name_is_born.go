package main

const (
	corePath       = "core"
	typeField      = "Type"
	moduleField    = "Module"
	keyField       = "Key"
	namesBornClaim = "The rulebook mints a name in the refs package; other packages spell a type the refs package " +
		"does not hand them; and a site mints types of its own, each spelled where it is used."
)

func whereEachNameIsBorn() figure {
	f := figure{name: "where-each-name-is-born", file: "docs/architecture/draw/where_each_name_is_born.go", claim: namesBornClaim, width: 1260, height: 810}
	f.band(2, 10, 10, 1240, 310, "", "THE REFS PACKAGE: EVERY TYPE, ITS NAMESPACE, ITS ACCESSORS", "rulebooks/dnd5e/refs")
	f.band(1, 10, 340, 1240, 260, "", "THE SAME VOCABULARY, SPELLED AGAIN OUTSIDE REFS", "")
	f.band(5, 10, 620, 1240, 170, "", "A SITE'S OWN THINGS", `module "site"`)

	names := func(title string, x, w int, rows ...row) box {
		return box{kind: noteBox, title: title, layer: 2, x: x, y: 60, w: w, nameWidth: 150, rows: rows}
	}
	first := names("Types abilities to languages", 30, 600,
		row{name: "abilities", value: "refs.Abilities · Strength()"},
		row{name: "actions", value: "refs.Actions · Move()"},
		row{name: "armor", value: "refs.Armor · Padded()"},
		row{name: "backgrounds", value: "refs.Backgrounds · Acolyte()"},
		row{name: "classes", value: "refs.Classes · Barbarian()"},
		row{name: "combat_abilities", value: "refs.CombatAbilities · Attack()"},
		row{name: "conditions", value: "refs.Conditions · Raging()"},
		row{name: "damage_types", value: "refs.DamageTypes · Bludgeoning()"},
		row{name: "features", value: "refs.Features · Rage()"},
		row{name: "languages", value: "refs.Languages · Common()"},
	)
	rest := names("Types monster_actions to weapons", 650, 580,
		row{name: "monster_actions", value: "refs.MonsterActions · AnimatedArmorSlam()"},
		row{name: "monsters", value: "refs.Monsters · Skeleton()"},
		row{name: "monster_traits", value: "refs.MonsterTraits · PackTactics()"},
		row{name: "npcs", value: "refs.NPCs · Vendor()"},
		row{name: "races", value: "refs.Races · Human()"},
		row{name: "rules", value: "refs.Rules · Initiative()"},
		row{name: "skills", value: "refs.Skills · Athletics()"},
		row{name: "spells", value: "refs.Spells · FireBolt()"},
		row{name: "tools", value: "refs.Tools · ThievesTools()"},
		row{name: "weapons", value: "refs.Weapons · Longsword()"},
	)
	spelled := func(title string, x, y, w, nw int, rows ...row) box {
		return box{kind: noteBox, title: title, layer: 1, x: x, y: y, w: w, nameWidth: nw, rows: rows}
	}
	seen := spelled("effects/seen_as.go: private constants", 30, 386, 600, 110,
		row{name: "activities", value: `seenTypeActivity = "activities"`, flag: 1},
		row{name: "visuals", value: `seenTypeVisual = "visuals"`, flag: 1},
	)
	privateCopy := spelled("encounter/dungeonspec/validate.go: a private copy of the types", 650, 386, 580, 90,
		row{name: "types", value: "props, items, weapons, armor, tools, equipment, env, monsters", flag: 1},
	)
	resources := spelled("character/character.go: one ref built inline", 30, 486, 600, 100,
		row{name: "resources", value: "Type: refs.TypeResources, ID: <key>, line 777", flag: 1},
	)
	status := spelled("status/compile.go: the same types, spelled again", 650, 486, 580, 155,
		row{name: "activities, visuals", value: `wantType, what = "activities", "an activity"`, flag: 1},
	)
	item := box{ref: typeRef{dnd5ePath + "magicitems", "Description"}, layer: 5, x: 30, y: 666, w: 520, nameWidth: 60, rows: []row{
		{name: refField}, {name: "Name"},
	}}
	site := spelled("Spelled where it is used", 580, 666, 650, 100,
		row{name: "items", value: "magicitems/compile.go; session/given.go; session/land.go", flag: 2},
		row{name: "coins", value: "session/given.go:133,192", flag: 2},
		row{name: "bundles", value: "encounter/dungeonspec/stated_lists.go:270", flag: 2},
		row{name: "statuses", value: "resolution/maintenance_information.go:53", flag: 2},
	)
	f.boxes = []box{first, rest, seen, privateCopy, resources, status, item, site}

	f.path("M580 680 H557", "3", site.titleLeft(), item.titleRight(), left, dashedLine)
	return f
}
