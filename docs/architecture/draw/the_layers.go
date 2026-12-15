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
	const enc = dnd5ePath + "encounter"
	const res = dnd5ePath + "resolution"
	const fx = dnd5ePath + "effects"
	const cond = dnd5ePath + "conditions"
	const sess = dnd5ePath + "session"
	f := figure{name: "the-layers", file: "docs/architecture/draw/the_layers.go", claim: layersClaim, width: 1260, height: 1370}
	for _, b := range []struct {
		layer, y, h int
		name        string
	}{
		{5, 15, 148, sess}, {4, 178, 157, res}, {5, 350, 163, enc}, {3, 528, 138, statusPackage},
		{1, 681, 161, cond}, {2, 857, 130, fx}, {2, 1002, 181, mech}, {1, 1198, 152, mech + "/machine"},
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
	act := shape(sess, "Act", 5, 30, 59, "ID", "Body")
	land := shape(sess, "landing", 5, 863, 59, "Live")
	output := shape(res, outputType, 4, 30, 222, "Outcome", endedField, "Saved")
	give := shape(res, "GiveStatusInput", 4, 863, 222, libraryField, "StatusID")
	train := shape(enc, "RecordTrainInput", 5, 30, 394, "Units")
	world := shape(enc, "Encounter", 5, 863, 394, "story")
	compiled := shape(statusPackage, "CompileOutput", 3, 30, 572, libraryField, "DefinitionID")
	linked := shape(cond, "LinkedCondition", 1, 30, 725, "bindings", "assembly", "definition")
	bindings := shape(cond, "LinkedBindings", 1, 863, 725, "Parts", "Owner")
	bind := shape(fx, "BindPartInput", 2, 30, 901, "Declaration")
	part := shape(fx, "PartDeclaration", 2, 863, 901, kindField, guardField)
	assembly := shape(mech, "AssemblyInput", 2, 30, 1046, "Parts")
	assembly.title = "mechanics/effects.AssemblyInput"
	compose := shape(mech, "ComposeInput", 2, 863, 1046, "Recipe", "MachineVocabulary", "OutputVocabulary")
	compose.title = "mechanics/effects.ComposeInput"
	recipe := shape(mech+"/machine", "Recipe", 1, 30, 1242, "States", bagField)
	vocab := shape(mech+"/machine", "Vocabulary", 1, 863, 1242, "Beats", "Facts")
	f.boxes = []box{act, land, output, give, train, world, compiled, linked, bindings, bind, part, assembly, compose, recipe, vocab}

	joint := func(p, q point, x int, dir direction, style string) {
		end := q.x - arrowSize
		if dir == left {
			end = q.x + arrowSize
		}
		f.path(fmt.Sprintf("M%d %d H%d V%d H%d", p.x, p.y, x, q.y, end), "4", p, q, dir, style)
	}
	joint(land.right(0), world.titleRight(), 1241, left, "")
	joint(train.titleLeft(), act.titleLeft(), 19, right, dashedLine)
	f.label(34, 152, "recorded beats fold into acts", "4")
	joint(output.titleRight(), train.titleRight(), 476, left, dashedLine)
	f.label(489, 311, "session maps answers to record inputs", "4")
	joint(compiled.titleRight(), give.titleLeft(), 715, right, dashedLine)
	f.label(727, 513, "session passes the compiled library", "4")
	joint(compiled.titleLeft(), linked.titleLeft(), 19, right, dashedLine)
	f.label(34, 663, "library supplies the giving's declarations", "4")
	f.curve(linked.right(0), bindings.titleLeft(), "4")
	joint(bindings.right(0), part.titleRight(), 1241, left, "")
	joint(linked.left(2), assembly.titleLeft(), 14, right, "")
	f.curve(bind.right(0), part.titleLeft(), "4")
	p, q := bind.titleLeft(), compose.titleLeft()
	f.path(fmt.Sprintf("M%d %d H23 V991 H760 V%d H%d", p.x, p.y, q.y, q.x-arrowSize), "4", p, q, right, dashedLine)
	f.label(453, 980, "binding supplies recipe and vocabulary", "4")
	joint(compose.left(0), recipe.titleRight(), 503, left, "")
	joint(compose.left(1), vocab.titleLeft(), 807, right, "")
	return f
}
