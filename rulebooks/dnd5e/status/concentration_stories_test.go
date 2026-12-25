// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

// Six stories of a status kept by concentration (rpg-project#1708). Each says
// what the rules do and nothing the bench invents: every bench doing is a line
// at the foot of the story.

// kathysWard is a second status Kathy keeps up by concentration.
const kathysWard = `{"name":"Kathy's ward","kept_by":"giver","changes":[{"resistance":["fire"]}],"maintenance":[{"concentration":"constitution"}],"again":"refused"}`

// bobsBlessing is the same blessing, Bob's to give.
const bobsBlessing = `{"name":"Bob's blessing","kept_by":"giver","changes":[{"advantage":"saves"}],"maintenance":[{"concentration":"constitution"},{"ends_on":"rest"}],"again":"refused"}`

// ---------------------------------------------------------------------------
// A keeper keeps one giving of a named group (rpg-project#1711).

// kathysSong is Kathy's song, kept by its giver, one at a time in the group song.
const kathysSong = songDoc

// bobsSong is another status of the same group, Bob's to give.
const bobsSong = `{"name":"Bob's song","kept_by":"giver","changes":[{"resistance":["fire"]}],"maintenance":[{"one_at_a_time":"song"},{"ends_on":"rest"}],"again":"refused"}`

// ---------------------------------------------------------------------------
// A status asks for a saving throw when its keeper takes damage (rpg-project#1712).

// ---------------------------------------------------------------------------
// A status says how its holder is seen (rpg-project#1718).

const (
	// burningDoc draws flames until the fight ends; bubblesDoc draws green-bubbles
	// until a rest.
	burningDoc = `{"name":"On Fire","changes":[{"drawn_on":"dnd5e:visuals:flames"}],"maintenance":[{"ends_on":"fight ends"}],"again":"refused"}`
	bubblesDoc = `{"name":"Poisoned","changes":[{"drawn_on":"dnd5e:visuals:green-bubbles"}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
	// slumpedUntilNextTurn: its body does slumped until its holder's next turn.
	slumpedUntilNextTurn = `{"name":"Slumped","changes":[{"body_does":"dnd5e:activities:slumped"}],"maintenance":[{"ends_on":"next turn"}],"again":"refused"}`
	// tranceDoc is kept up by its giver and says what the body does.
	tranceDoc = `{"name":"Kathy's trance","kept_by":"giver","changes":[{"body_does":"dnd5e:activities:swaying"}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
)
