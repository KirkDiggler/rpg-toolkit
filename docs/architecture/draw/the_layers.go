package main

import "fmt"

const layersClaim = "Generic recipes become rulebook parts, parts become held records, and the session lands the result of an interaction in the encounter."

const (
	dnd5ePath      = "rulebooks/dnd5e/"
	endedField     = "Ended"
	abilityField   = "Ability"
	rollerField    = "Roller"
	followUpsField = "FollowUps"
	saverIDField   = "SaverID"
	libraryField   = "Library"
	displayType    = "Display"
	outputType     = "Output"
	saveField      = "Save"
	causeField     = "Cause"
	dashedLine     = "dash"
)

func theLayers() figure {
	const mech = "mechanics/effects"
	f := figure{name: "the-layers", file: "docs/architecture/draw/the_layers.go", claim: layersClaim, width: 1260, height: 1370}
	for _, b := range []struct {
		layer, y, h int
		name        string
	}{
		{5, 15, 148, dnd5ePath + "session"}, {5, 178, 157, dnd5ePath + "encounter"},
		{4, 350, 163, dnd5ePath + "resolution"}, {3, 528, 138, statusPackage},
		{1, 681, 161, dnd5ePath + "conditions"}, {2, 857, 130, dnd5ePath + "effects"},
		{2, 1002, 181, mech}, {1, 1198, 152, mech + "/machine"},
	} {
		f.band(b.layer, 10, b.y, 1240, b.h, "", b.name, "")
	}
	shape := func(pkg, name string, layer, x, y int, fields ...string) box {
		b := box{ref: typeRef{pkg, name}, layer: layer, x: x, y: y, w: 365, nameWidth: 132}
		for _, field := range fields {
			b.rows = append(b.rows, row{name: field})
		}
		return b
	}
	act := shape(dnd5ePath+"session", "Act", 5, 30, 59, "ID", "Body")
	land := shape(dnd5ePath+"session", "landing", 5, 863, 59, "Live")
	train := shape(dnd5ePath+"encounter", "RecordTrainInput", 5, 30, 222, "Units")
	world := shape(dnd5ePath+"encounter", "Encounter", 5, 863, 222, "story")
	output := shape(dnd5ePath+"resolution", outputType, 4, 30, 394, "Outcome", endedField, "Saved")
	give := shape(dnd5ePath+"resolution", "GiveStatusInput", 4, 863, 394, libraryField, "StatusID")
	compiled := shape(statusPackage, "CompileOutput", 3, 30, 572, libraryField, "DefinitionID")
	linked := shape(dnd5ePath+"conditions", "LinkedCondition", 1, 30, 725, "bindings", "assembly", "definition")
	bindings := shape(dnd5ePath+"conditions", "LinkedBindings", 1, 863, 725, "Parts", "Owner")
	part := shape(dnd5ePath+"effects", "PartDeclaration", 2, 863, 901, kindField, guardField)
	assembly := shape(mech, "AssemblyInput", 2, 30, 1046, "Parts")
	compose := shape(mech, "ComposeInput", 2, 863, 1046, "Recipe", "MachineVocabulary", "OutputVocabulary")
	recipe := shape(mech+"/machine", "Recipe", 1, 30, 1242, "States", bagField)
	vocab := shape(mech+"/machine", "Vocabulary", 1, 863, 1242, "Beats", "Facts")
	f.boxes = []box{act, land, train, world, output, give, compiled, linked, bindings, part, assembly, compose, recipe, vocab}

	// Connect across the middle, leaving from the selected row or header.
	joint := func(p, q point, x int, dir direction, style string) {
		end := q.x - arrowSize
		if dir == left {
			end = q.x + arrowSize
		}
		f.path(fmt.Sprintf("M%d %d H%d V%d H%d", p.x, p.y, x, q.y, end), "4", p, q, dir, style)
	}
	joint(land.left(0), world.titleLeft(), 812, right, "")
	joint(train.titleRight(), act.titleRight(), 444, left, dashedLine)
	f.label(453, 155, "recorded beats fold into acts", "4")
	joint(output.titleRight(), train.titleRight(), 476, left, dashedLine)
	f.label(489, 313, "session maps the outcome to record inputs", "4")
	joint(compiled.titleRight(), give.titleLeft(), 687, right, dashedLine)
	f.label(432, 559, "session passes the compiled library", "4")
	joint(compiled.titleRight(), linked.titleRight(), 455, left, dashedLine)
	f.label(466, 649, "library supplies the giving's declarations", "4")
	f.curve(linked.right(0), bindings.titleLeft(), "4")
	joint(bindings.left(0), part.titleLeft(), 790, right, "")
	joint(linked.right(2), assembly.titleRight(), 431, left, "")
	joint(part.titleLeft(), compose.titleLeft(), 752, right, dashedLine)
	f.label(510, 1000, "binding supplies recipe and vocabulary", "4")
	joint(compose.left(0), recipe.titleRight(), 503, left, "")
	joint(compose.left(1), vocab.titleLeft(), 807, right, "")
	return f
}
