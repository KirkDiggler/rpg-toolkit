package main

const (
	moduleField    = "Module"
	keyField       = "Key"
	namesBornClaim = "The rulebook mints a name in the refs package; four other packages spell a type the refs " +
		"package does not hand them; and a site mints four types of its own, each spelled where it is used."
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
		row{name: "abilities", value: "refs.Abilities · 6 accessors"},
		row{name: "actions", value: "refs.Actions · 7 accessors"},
		row{name: "armor", value: "refs.Armor · 13 accessors"},
		row{name: "backgrounds", value: "refs.Backgrounds · 17 accessors"},
		row{name: "classes", value: "refs.Classes · 12 accessors"},
		row{name: "combat_abilities", value: "refs.CombatAbilities · 7 accessors"},
		row{name: "conditions", value: "refs.Conditions · 51 accessors"},
		row{name: "damage_types", value: "refs.DamageTypes · 13 accessors"},
		row{name: "features", value: "refs.Features · 15 accessors"},
		row{name: "languages", value: "refs.Languages · 16 accessors"},
	)
	rest := names("Types monster_actions to weapons", 650, 580,
		row{name: "monster_actions", value: "refs.MonsterActions · 15 accessors"},
		row{name: "monsters", value: "refs.Monsters · 18 accessors"},
		row{name: "monster_traits", value: "refs.MonsterTraits · 5 accessors"},
		row{name: "npcs", value: "refs.NPCs · 2 accessors"},
		row{name: "races", value: "refs.Races · 18 accessors"},
		row{name: "rules", value: "refs.Rules · 4 accessors"},
		row{name: "skills", value: "refs.Skills · 18 accessors"},
		row{name: "spells", value: "refs.Spells · 163 accessors"},
		row{name: "tools", value: "refs.Tools · 39 accessors"},
		row{name: "weapons", value: "refs.Weapons · 41 accessors"},
	)
	spelled := func(title string, x, y, w, nw int, rows ...row) box {
		return box{kind: noteBox, title: title, layer: 1, x: x, y: y, w: w, nameWidth: nw, rows: rows}
	}
	seen := spelled("effects/seen_as.go: two types, private constants", 30, 386, 600, 110,
		row{name: "activities", value: `seenTypeActivity = "activities"`, flag: 1},
		row{name: "visuals", value: `seenTypeVisual = "visuals"`, flag: 1},
	)
	privateCopy := spelled("encounter/dungeonspec/validate.go: a private copy of eight types", 650, 386, 580, 90,
		row{name: "types", value: "props, items, weapons, armor, tools, equipment, env, monsters", flag: 1},
	)
	resources := spelled("character/character.go: one ref built inline", 30, 486, 600, 100,
		row{name: "resources", value: "Type: refs.TypeResources, ID: <key>, line 777", flag: 1},
	)
	status := spelled("status/compile.go: the same two types, spelled again", 650, 486, 580, 155,
		row{name: "activities, visuals", value: `wantType, what = "activities", "an activity"`, flag: 1},
	)
	item := box{ref: typeRef{dnd5ePath + "magicitems", "Description"}, layer: 5, x: 30, y: 666, w: 520, nameWidth: 60, rows: []row{
		{name: refField}, {name: "Name"},
	}}
	site := spelled("Spelled where it is used: eight places in four packages", 580, 666, 650, 100,
		row{name: "items", value: "magicitems/compile.go; session/given.go; session/land.go", flag: 2},
		row{name: "coins", value: "session/given.go:133,192", flag: 2},
		row{name: "bundles", value: "encounter/dungeonspec/stated_lists.go:270", flag: 2},
		row{name: "statuses", value: "resolution/maintenance_information.go:53", flag: 2},
	)
	f.boxes = []box{first, rest, seen, privateCopy, resources, status, item, site}

	f.path("M580 680 H557", "3", site.titleLeft(), item.titleRight(), left, dashedLine)
	return f
}
