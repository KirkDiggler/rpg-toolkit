// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// rulebookEventsPath is the package that owns the damage fact a concentration
// check hangs off, and the follow-up carrier it travels in. Matched by import
// PATH, so an alias cannot walk one in under another name.
const rulebookEventsPath = "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"

// savesPath is the package that turns an ability and a DC into an answer.
const savesPath = "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"

// conditionsPath is the package that owns the concentrating condition itself.
const conditionsPath = "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"

// savesReaders are the only names this module may reach in the saves package:
// the TYPES a stated save fact is made of and the CONSTANTS it is compared
// against. Reading them projects a fact somebody else resolved — the save
// gate a definition declares, whether success negates or halves, whether the
// save repeats — which is what the selector projection and the information
// renderer do (provider-design R11, R14).
//
// # Why the ban became an allow-list, and what it still forbids
//
// The first form refused the import outright, because computing a DC or
// asking for a saving throw is resolution's work. That reason is about
// RESOLVING a save, and it is still enforced: no non-test file may CALL
// anything through the saves import — no function, no method value taken off
// the package, no conversion — and every other name in the package fails
// this test. Rendering "success: half damage" by comparing against
// saves.Half reads the owner's constant; spelling "half" here would be a
// second copy of it that a rename leaves silently wrong.
//
// # What this pin does not see, and why that is harmless
//
// It reads syntax, not types, so a METHOD called through a value of an
// allowed type — (&saves.SaveGate{}).Validate() — is invisible to it. That is
// the carve-out, and it is harmless by construction: the one method that
// computes a DC takes a saves.DCInput, which is not on this list, so calling
// it needs a name this pin refuses. What remains reachable through a gate
// value are readers (Validate, Kind, MarshalJSON). Catching methods properly
// needs a type-checked load of the package and its dependencies, which costs
// more than it buys here.
//
// A string literal written back in place of a constant is caught by
// TestRenderSaveComparesSavesConstants (information_internal_test.go) for the
// renderer, the one place that compares them.
var savesReaders = map[string]bool{
	"SaveGate":            true,
	"SaveEffect":          true,
	"Negated":             true,
	"Half":                true,
	"Recurrence":          true,
	"RecurrenceNone":      true,
	"RecurrenceEndOfTurn": true,
}

// conditionReaders are the only names this module may reach in the conditions
// package: pure functions over the opaque blobs a sheet already carries, and
// the shape one of them returns. Nothing here constructs a condition, attaches
// one to a bus, or lets one run.
//
// # Why the ban became an allow-list
//
// The first form of this pin refused the import outright, and its reason was
// the concentrating condition: it ends itself and strips its own children, so
// a seam holding one would be holding a rule. That reason is about HOLDING a
// condition, and it is still enforced below — every other name in the package
// fails this test.
//
// Command made the difference visible (rpg-project ideas/spells/command §5.1).
// A compulsion is a condition on a sheet, and the module that reads sheets is
// this one, so somebody here has to answer "does this member hold one, and
// what does it say". The alternative considered was the peek holdsInspiration
// makes — unmarshal a private struct with the field names copied by hand —
// and that is worse in the way this codebase cares about most: a rename in the
// conditions package would leave this module compiling and silently answering
// no. A named function is a compile-time contract. A copied JSON tag is a
// guess that fails quietly.
var conditionReaders = map[string]bool{
	"HeldAddresses":          true,
	"HoldsRef":               true,
	"DecodeCommanded":        true,
	"CommandedConditionData": true,
	// DisplayFor reads the condition display catalogue: a condition's name and
	// its owner's explanation, by ref (provider-design R14). It is a lookup
	// over data, and holds, builds and runs nothing.
	"DisplayFor": true,
	// SeenAsOutput is the shape a sheet's own answer to how it is seen comes
	// back in (rpg-project#1715): the status that moves the body and what is
	// drawn on it, read off the sheet by the sheet. The seam only reads two
	// plain ids out of it and holds, builds and runs no condition.
	"SeenAsOutput": true,
	// FreeReactions is the rulebook's one list of the reactions every
	// combatant carries by existing. The monster mint serializes it into a new
	// sheet's stored conditions (tier 3 close-out R2) and attaches nothing: the
	// seam writes a list somebody else stated, which is projecting a fact.
	"FreeReactions": true,
	// InitiativeContribution is the shape a sheet's Initiative() answers with:
	// what adds to initiative, by ref, name and amount (rpg-project#1035). The
	// seam reads it to hand the rulebook's own roll its sources; it holds,
	// builds and runs nothing.
	"InitiativeContribution": true,
	// StatusNames is the rulebook's list of the conditions an author may read by
	// the `status:` word, each id with the name players see (rpg-project#1654).
	// It is a NAME LIST read off the registry, not a check: it holds, builds
	// and runs nothing, decides no rule, and the seam only hands it to a host
	// to pass to the content loader.
	"StatusNames": true,
	// LoadJSON decodes one stored condition blob into its value, bus-free: nothing is
	// subscribed, attached or run. The status landing (rpg-project#1656) reads the
	// ref and the origin a stored condition names, to tell what a monster holds
	// before and after a verb; it is the same decode HeldAddresses makes, and it
	// holds, builds-for-use and decides no rule.
	"LoadJSON": true,
}

// checkMachinery are the entries in the rulebook's events package that stand a
// concentration check up: the fact it triggers on, the event carrying it, the
// follow-up a condition answers with, and the trigger word the save is asked
// under. Reaching ANY of them from this module is this seam deciding a rule.
var checkMachinery = map[string]bool{
	"DamageTakenTopic":         true,
	"DamageTakenEvent":         true,
	"FollowUp":                 true,
	"Consequence":              true,
	"SaveTriggerConcentration": true,
}

// TestSessionConstructsNoCheck is the whole point of concentration's session
// slice, held as a test rather than as a comment.
//
// # The ruling
//
// Kirk, on where the concentration check lives: *"keep it out of session for
// sure. resolution is the place that should resolve things. it shouldn't have
// to leak out."* So the check runs inside the interaction that caused it — the
// strike, or the cast — and this seam projects what the composition recorded
// and decides nothing. It appends no beat of its own, computes no DC, asks for
// no saving throw, and never learns that damage was taken except as a number
// already written into an outcome.
//
// # What would break it, and what this catches
//
// The shape that would leak the rule up here is small and reads as helpful:
// the session takes the damage back out of a strike outcome, computes
// max(10, amount/2), and asks resolution for a save. Every piece of that needs
// a name from one of three packages — the damage fact and its follow-up from
// the rulebook's events package, the save from saves, the condition itself
// from conditions — and this refuses all three. The saves and conditions
// pins are allow-lists of READERS (savesReaders, conditionReaders): this seam
// may name a save gate's types and compare its constants, and may look a
// condition up, because projecting a stated fact is its job. It may call
// nothing through saves, and build, attach or run nothing from conditions.
//
// Imports are RESOLVED rather than matched as text, so an alias is no escape;
// TestTheAliasEscapeIsClosed already proves that machinery on its sibling pin
// and TestTheCheckEscapeIsCaught below proves it on this one. A dot-import of
// any of the three is refused outright rather than analysed, for the reason
// that pin gives: it puts the names in scope as bare identifiers, and telling
// those from any other identifier would be guessing.
//
// # Non-test files only, and why this one differs from its neighbour
//
// TestNoBusLivesInThisModule scans tests too, and says why: nothing in this
// module imports a bus, production or test, so the strong form costs nothing.
// Here it would cost the suite its fixtures. The tests in this package build
// worlds — a bard holding True Strike, a skeleton that swings — and building
// one legitimately names the condition and the save that a rule uses. What the
// ruling forbids is the SEAM doing it at runtime, which is what ships.
//
// # What it cannot say
//
// It does not prove the check is correct, or that resolution runs one at all.
// It proves this module cannot be the place that does, which is the specific
// claim slice three makes about it.
func TestSessionConstructsNoCheck(t *testing.T) {
	var machinery, saveReaches, conditionImports []string
	err := filepath.WalkDir(".", func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			// Walked recursively for the reason the bus pin walks: a helper
			// subpackage that grew a check is exactly the innocent regression
			// a single-directory scan waves through.
			if path != "." && (strings.HasPrefix(entry.Name(), ".") || entry.Name() == "testdata") {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}

		machinery = append(machinery, checkMachineryReachedBy(t, path)...)

		conditionImports = append(conditionImports, conditionRulesReachedBy(t, path)...)
		saveReaches = append(saveReaches, saveResolutionReachedBy(t, path)...)
		return nil
	})
	require.NoError(t, err)

	require.Empty(t, machinery,
		"a non-test file in this module reaches the machinery a concentration check is "+
			"built from. The check runs inside the interaction that caused it, in resolution, "+
			"and this seam projects the beat the composition already recorded. A damage fact "+
			"or a follow-up read here is this seam deciding a rule it does not own")

	require.Empty(t, saveReaches,
		"a non-test file in this module calls through the saves package, or reaches a name in "+
			"it that is not one of the types and constants savesReaders lists. Computing a DC or "+
			"asking for a saving throw is resolution's work; this seam reads the fact somebody "+
			"else stated")

	require.Empty(t, conditionImports,
		"a non-test file in this module reaches a name in the conditions package that is not "+
			"one of the pure readers conditionReaders lists. The concentrating condition ends "+
			"itself and strips its own children; a seam holding one would be holding a rule. "+
			"Asking a blob what ref it names is a lookup, which is this package's job; "+
			"building, attaching or running a condition is not")
}

// TestTheConditionEscapeIsCaught runs the narrowed pin over both shapes that
// matter, so the allow-list is a passing test rather than a claim: a
// constructor is still refused through an alias, and a reader is still let
// through.
func TestTheConditionEscapeIsCaught(t *testing.T) {
	dir := t.TempDir()

	held := filepath.Join(dir, "held.go")
	require.NoError(t, os.WriteFile(held, []byte(`package session

import cond "`+conditionsPath+`"

var _ = cond.NewDodgingCondition
`), 0o600))
	require.NotEmpty(t, conditionRulesReachedBy(t, held),
		"a session file that stands a condition up must not walk past this pin, "+
			"whatever the import is called locally")

	read := filepath.Join(dir, "read.go")
	require.NoError(t, os.WriteFile(read, []byte(`package session

import cond "`+conditionsPath+`"

var _ = cond.HoldsRef
`), 0o600))
	require.Empty(t, conditionRulesReachedBy(t, read),
		"and asking a stored blob what ref it names is the lookup this package exists to do")
}

// conditionRulesReachedBy reports every name the file reaches in the
// conditions package that is not one of the pure readers, however that package
// is named locally. Written as checkMachineryReachedBy is written, and for the
// same reason: a resolved import cannot be dodged by an alias.
func conditionRulesReachedBy(t *testing.T, path string) []string {
	t.Helper()

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, 0)
	require.NoError(t, err)

	local := ""
	for _, spec := range file.Imports {
		if spec.Path.Value != `"`+conditionsPath+`"` {
			continue
		}
		if spec.Name == nil {
			local = "conditions"
			continue
		}
		if spec.Name.Name == "." {
			require.Failf(t, "dot-import of the conditions package",
				"%s dot-imports %s. This pin cannot tell a bare NewDodgingCondition from any "+
					"other identifier, so the import shape itself is refused",
				path, conditionsPath)
		}
		local = spec.Name.Name
	}
	if local == "" {
		return nil
	}

	var reached []string
	ast.Inspect(file, func(node ast.Node) bool {
		selector, ok := node.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		pkg, ok := selector.X.(*ast.Ident)
		if !ok || pkg.Name != local || conditionReaders[selector.Sel.Name] {
			return true
		}
		reached = append(reached, fset.Position(selector.Pos()).String()+": "+selector.Sel.Name)
		return true
	})
	return reached
}

// TestTheCheckEscapeIsCaught runs this pin over the shape it exists to refuse,
// so the guarantee is a passing test rather than a claim — the same probe
// TestTheAliasEscapeIsClosed keeps for its sibling, and written the same way:
// through an alias, because an alias is what defeated the first version of
// that one.
func TestTheCheckEscapeIsCaught(t *testing.T) {
	dir := t.TempDir()
	leaked := filepath.Join(dir, "leaked.go")
	require.NoError(t, os.WriteFile(leaked, []byte(`package session

import ev "`+rulebookEventsPath+`"

var _ = ev.DamageTakenTopic
`), 0o600))

	require.NotEmpty(t, checkMachineryReachedBy(t, leaked),
		"a session file that reads the damage fact a concentration check hangs off must not "+
			"walk past this pin, whatever the import is called locally")
}

// checkMachineryReachedBy reports every check-building entry the file reaches
// through the rulebook's events package, however that package is named
// locally.
func checkMachineryReachedBy(t *testing.T, path string) []string {
	t.Helper()

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, 0)
	require.NoError(t, err)

	local := ""
	for _, spec := range file.Imports {
		if spec.Path.Value != `"`+rulebookEventsPath+`"` {
			continue
		}
		if spec.Name == nil {
			local = "events"
			continue
		}
		if spec.Name.Name == "." {
			// A dot-import puts every name in scope bare. Refused rather than
			// analysed, exactly as the standing pin refuses one.
			require.Failf(t, "dot-import of the rulebook events package",
				"%s dot-imports %s. This pin cannot tell a bare DamageTakenEvent from any "+
					"other identifier, so the import shape itself is refused",
				path, rulebookEventsPath)
		}
		local = spec.Name.Name
	}
	if local == "" {
		return nil
	}

	var reached []string
	ast.Inspect(file, func(node ast.Node) bool {
		selector, ok := node.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		pkg, ok := selector.X.(*ast.Ident)
		if !ok || pkg.Name != local || !checkMachinery[selector.Sel.Name] {
			return true
		}
		reached = append(reached, fset.Position(selector.Pos()).String()+": "+selector.Sel.Name)
		return true
	})
	return reached
}

// TestTheSaveEscapeIsCaught runs the saves pin over both shapes that matter,
// so its allow-list is a passing test rather than a claim: a call through the
// package is refused even through an alias, a function taken as a value is
// refused, and reading a type or comparing a constant is let through.
func TestTheSaveEscapeIsCaught(t *testing.T) {
	dir := t.TempDir()

	called := filepath.Join(dir, "called.go")
	require.NoError(t, os.WriteFile(called, []byte(`package session

import sv "`+savesPath+`"

var _ = sv.NewSaveGate(nil)
`), 0o600))
	require.NotEmpty(t, saveResolutionReachedBy(t, called),
		"a call through the saves package must not walk past this pin, whatever it is called locally")

	taken := filepath.Join(dir, "taken.go")
	require.NoError(t, os.WriteFile(taken, []byte(`package session

import "`+savesPath+`"

var roll = saves.Roll
`), 0o600))
	require.NotEmpty(t, saveResolutionReachedBy(t, taken),
		"a function taken as a value is a call waiting to happen")

	read := filepath.Join(dir, "read.go")
	require.NoError(t, os.WriteFile(read, []byte(`package session

import "`+savesPath+`"

var _ *saves.SaveGate

func half(effect saves.SaveEffect) bool { return effect == saves.Half }
`), 0o600))
	require.Empty(t, saveResolutionReachedBy(t, read),
		"naming the gate's type and comparing its constant is reading a stated fact")
}

// saveResolutionReachedBy reports every call through the saves package and
// every name reached in it that savesReaders does not list, however the
// package is named locally. A dot-import is refused outright, for the reason
// its siblings give.
func saveResolutionReachedBy(t *testing.T, path string) []string {
	t.Helper()

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, 0)
	require.NoError(t, err)

	local := ""
	for _, spec := range file.Imports {
		if spec.Path.Value != `"`+savesPath+`"` {
			continue
		}
		if spec.Name == nil {
			local = "saves"
			continue
		}
		if spec.Name.Name == "." {
			require.Failf(t, "dot-import of the saves package",
				"%s dot-imports %s. This pin cannot tell a bare saves function from any "+
					"other identifier, so the import shape itself is refused",
				path, savesPath)
		}
		local = spec.Name.Name
	}
	if local == "" {
		return nil
	}

	onSaves := func(expr ast.Expr) (*ast.SelectorExpr, bool) {
		selector, ok := expr.(*ast.SelectorExpr)
		if !ok {
			return nil, false
		}
		pkg, ok := selector.X.(*ast.Ident)
		return selector, ok && pkg.Name == local
	}

	var reached []string
	ast.Inspect(file, func(node ast.Node) bool {
		if call, ok := node.(*ast.CallExpr); ok {
			if selector, ok := onSaves(call.Fun); ok {
				reached = append(reached, fset.Position(call.Pos()).String()+": call "+selector.Sel.Name)
			}
			return true
		}
		expr, ok := node.(ast.Expr)
		if !ok {
			return true
		}
		if selector, ok := onSaves(expr); ok && !savesReaders[selector.Sel.Name] {
			reached = append(reached, fset.Position(selector.Pos()).String()+": "+selector.Sel.Name)
		}
		return true
	})
	return reached
}
