module github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e

go 1.27.0

// v0.199.1 was tagged by an out-of-order tagging run at the commit before
// v0.199.0's change: a higher version with older content (rpg-toolkit#1941).
retract v0.199.1

require (
	github.com/KirkDiggler/rpg-toolkit/core v0.12.2
	github.com/KirkDiggler/rpg-toolkit/dice v0.3.2
	github.com/KirkDiggler/rpg-toolkit/events v0.6.3
	github.com/KirkDiggler/rpg-toolkit/mechanics/effects v0.8.0
	github.com/KirkDiggler/rpg-toolkit/mechanics/resources v0.3.1
	github.com/KirkDiggler/rpg-toolkit/npc v0.2.0
	github.com/KirkDiggler/rpg-toolkit/play/clock v0.2.0
	github.com/KirkDiggler/rpg-toolkit/play/game v0.4.0
	github.com/KirkDiggler/rpg-toolkit/play/pieces v0.1.0
	github.com/KirkDiggler/rpg-toolkit/play/tablegame v0.2.0
	github.com/KirkDiggler/rpg-toolkit/rpgerr v0.1.1
	github.com/KirkDiggler/rpg-toolkit/tools/environments v0.4.0
	github.com/KirkDiggler/rpg-toolkit/tools/spatial v0.15.0
	github.com/KirkDiggler/rpg-toolkit/world v0.3.0
	github.com/stretchr/testify v1.11.1
	go.uber.org/mock v0.5.2
)

require (
	github.com/KirkDiggler/rpg-toolkit/game v0.1.0 // indirect
	github.com/KirkDiggler/rpg-toolkit/tools/selectables v0.1.2 // indirect
	github.com/davecgh/go-spew v1.1.1 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/pmezard/go-difflib v1.0.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)
