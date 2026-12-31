// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// sentinels_test.go is the sentinel-shaped sibling of boundary_test.go
// (rpg-toolkit#1058).
//
// The AST boundary test reads exported SIGNATURES, and a sentinel error is not
// a type in a signature — so an inner package can become part of the host's
// contract through a channel that test never looks at. A host that matched on
// encounter.ErrBadPlacement would be coupled to the module this seam exists to
// keep replaceable, exactly as surely as if a struct had leaked, and nothing in
// CI would have said a word.
//
// So every refusal this seam can be DRIVEN INTO is checked here against an
// explicit list of the sentinels the modules underneath export: our vocabulary
// must be present, and none of theirs may be reachable through errors.Is.
//
// THE COMPOSITION IS NOT THE ONLY MODULE UNDERNEATH. This file was scoped to
// encounter's sentinels when it was written, and said so — which left the same
// leak open one module over for a swing, and one more for a ref
// (rpg-toolkit#1066). The lists below are now every module a verb can be
// refused BY, because a list that covers one of them reads like a guarantee and
// is not one.
//
// Reachability is the discipline that keeps this honest. A case belongs here
// only if a caller or a stored blob can really produce it, which is why the
// list of scenarios below reads like a list of mistakes rather than a list of
// error values. The paths that exist but cannot be reached from a verb are
// pinned one layer down, on the translations themselves, in
// translate_internal_test.go.

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// compositionSentinels is every error value the composition exports, written
// out rather than derived.
//
// Written out for the same reason boundary_test.go writes out its permitted
// types: a rule like "anything named Err*" would be less typing and would
// quietly cover values nobody weighed, while a list makes every future entry a
// visible line in a diff. When the composition gains a sentinel, it is added
// here — and if that addition turns this test red, a leak has been found rather
// than a chore created.
var compositionSentinels = map[string]error{
	"encounter.ErrNilInput":        encounter.ErrNilInput,
	"encounter.ErrNoMember":        encounter.ErrNoMember,
	"encounter.ErrNotMember":       encounter.ErrNotMember,
	"encounter.ErrDuplicateMember": encounter.ErrDuplicateMember,
	"encounter.ErrBadMember":       encounter.ErrBadMember,
	"encounter.ErrNoEnding":        encounter.ErrNoEnding,
	"encounter.ErrClosed":          encounter.ErrClosed,
	"encounter.ErrNoField":         encounter.ErrNoField,
	"encounter.ErrBadPlacement":    encounter.ErrBadPlacement,
	// A stored world naming a site nobody holds (rpg-project#879 S5) reaches
	// a host as session.ErrUnknownSite beside ErrInvalidWorld, never as this.
	"encounter.ErrUnknownSite": encounter.ErrUnknownSite,
	// The field's construction refusals (rpg-project#256): a world that
	// trips one fails to LOAD, and a load failure reaches a host as
	// ErrInvalidWorld with the reason as text, never as one of these.
	"encounter.ErrRegionEmpty":            encounter.ErrRegionEmpty,
	"encounter.ErrRegionOverlap":          encounter.ErrRegionOverlap,
	"encounter.ErrRegionArchetypeMissing": encounter.ErrRegionArchetypeMissing,
	"encounter.ErrRegionLightingMissing":  encounter.ErrRegionLightingMissing,
	"encounter.ErrEdgeNotAdjacent":        encounter.ErrEdgeNotAdjacent,
	"encounter.ErrEdgeOffFloor":           encounter.ErrEdgeOffFloor,
	"encounter.ErrDoorEdgeOffFloor":       encounter.ErrDoorEdgeOffFloor,
	"encounter.ErrNoDoor":                 encounter.ErrNoDoor,
	"encounter.ErrBadDoor":                encounter.ErrBadDoor,
	"encounter.ErrLocked":                 encounter.ErrLocked,
	"encounter.ErrDoorShut":               encounter.ErrDoorShut,
	"encounter.ErrBodyInTheWay":           encounter.ErrBodyInTheWay,
	"encounter.ErrDoorHeld":               encounter.ErrDoorHeld,
	"encounter.ErrNoRegion":               encounter.ErrNoRegion,
	"encounter.ErrInBubble":               encounter.ErrInBubble,
	"encounter.ErrSeen":                   encounter.ErrSeen,
	"encounter.ErrNoBubble":               encounter.ErrNoBubble,
	"encounter.ErrBadClock":               encounter.ErrBadClock,
	"encounter.ErrInvalidData":            encounter.ErrInvalidData,
	"encounter.ErrTrimmed":                encounter.ErrTrimmed,
	"encounter.ErrNoInitiative":           encounter.ErrNoInitiative,
	"encounter.ErrNoParticipation":        encounter.ErrNoParticipation,
	// The sheet capability's two refusals (rpg-project#538), translated to
	// ErrNoSheet and ErrInvalidWorld.
	"encounter.ErrNoSheets":       encounter.ErrNoSheets,
	"encounter.ErrRefusingSheets": encounter.ErrRefusingSheets,
}

// resolutionSentinels is every error value the resolution module exports.
//
// Resolution is where a swing actually happens, and it is under S2 for the same
// reason the composition is: the day the strike machine is replaced, a host
// that branched on resolution.ErrBadParticipant breaks. translateResolution
// exists to keep that from being possible, and this list is what makes the
// claim mechanical rather than remembered.
//
// Written out whole rather than reduced to the four translateResolution names,
// because the arms are the answer to a question this list asks: an unlisted
// resolution error reaching a host is a leak whether or not anybody wrote an
// arm for it.
var resolutionSentinels = map[string]error{
	"resolution.ErrNilInput":              resolution.ErrNilInput,
	"resolution.ErrNoRoller":              resolution.ErrNoRoller,
	"resolution.ErrNoMachine":             resolution.ErrNoMachine,
	"resolution.ErrBadParticipant":        resolution.ErrBadParticipant,
	"resolution.ErrBadStep":               resolution.ErrBadStep,
	"resolution.ErrNoSaver":               resolution.ErrNoSaver,
	"resolution.ErrBadGate":               resolution.ErrBadGate,
	"resolution.ErrBadWorld":              resolution.ErrBadWorld,
	"resolution.ErrBadAttack":             resolution.ErrBadAttack,
	"resolution.ErrNoCombatant":           resolution.ErrNoCombatant,
	"resolution.ErrNoStatusKeeperSheet":   resolution.ErrNoStatusKeeperSheet,
	"resolution.ErrRecurrenceUnsupported": resolution.ErrRecurrenceUnsupported,
	// The economy's three, added with the slice that made them reachable
	// (rpg-toolkit#1097). ErrCannotPay is the one a PLAYER produces — a second
	// swing in a turn that bought one — and it is driven for real below. The
	// other two are wiring being wrong rather than an actor running out, and
	// they are here for the reason the whole list is written out: an unlisted
	// sentinel reaching a host is a leak whether or not anybody wrote an arm.
	"resolution.ErrCannotPay": resolution.ErrCannotPay,
	"resolution.ErrBadCost":   resolution.ErrBadCost,
	"resolution.ErrNoPayer":   resolution.ErrNoPayer,
	// The activation pair, added with the verb that made them reachable
	// (rpg-project#300), and split the same way for the same reason:
	// ErrActivationRefused is what a PLAYER produces (no charges, already
	// raging) and ErrBadActivation is wiring being wrong. Both are listed
	// because an unlisted sentinel reaching a host is a leak whether or not
	// anybody wrote an arm — Manager.Activate translates both to this
	// package's own vocabulary with %v, so neither is in the chain a host
	// sees.
	"resolution.ErrActivationRefused": resolution.ErrActivationRefused,
	// A held status's when reading a fact the moment left out, an ending's
	// as an effect's: translated to ErrStatusCannotAnswer with %v.
	"resolution.ErrStatusCannotAnswer": resolution.ErrStatusCannotAnswer,
	"resolution.ErrBadActivation":      resolution.ErrBadActivation,
	// A giving the rules refuse (a receiver that cannot hold the status):
	// translated to ErrGivingRefused with %v.
	"resolution.ErrGivingRefused": resolution.ErrGivingRefused,
}

// refSentinels is core's identifier vocabulary — what a malformed ref is
// refused with underneath ErrBadRef.
//
// This is the third list, and it is the one whose OWNER is worth stating.
// ErrBadCharacter and ErrBadRef both sit over the rulebook modules the entity
// loaders call into, and of those only the ref parser answers with sentinel
// VALUES: character and monster report through rpgerr's codes, which are not
// reachable by errors.Is at all. So the matchable set underneath the loaders is
// core's, and listing it is what this file can actually assert.
//
// A ref crosses this seam as a STRING (S2 keeps core.Ref off the surface), so
// which parser reads it is an implementation detail — and a host that matched
// on core.ErrTooFewSegments would be coupled to that detail through the one
// channel the boundary test cannot see. When character or monster grows a
// sentinel of its own, it is added here and this file will say whether it
// escapes.
var refSentinels = map[string]error{
	"core.ErrEmptyString":       core.ErrEmptyString,
	"core.ErrInvalidFormat":     core.ErrInvalidFormat,
	"core.ErrEmptyComponent":    core.ErrEmptyComponent,
	"core.ErrInvalidCharacters": core.ErrInvalidCharacters,
	"core.ErrTooManySegments":   core.ErrTooManySegments,
	"core.ErrTooFewSegments":    core.ErrTooFewSegments,
}

// tableplaySentinels is the game table's vocabulary (rpg-project#1458): the
// rulebook's own refusals and the leaf's underneath them. TableMove translates
// every one into this package's words with %v, so none is in the chain a host
// sees.
var tableplaySentinels = map[string]error{
	"tableplay.ErrNilInput":        tableplay.ErrNilInput,
	"tableplay.ErrBadSettings":     tableplay.ErrBadSettings,
	"tableplay.ErrAlreadySeated":   tableplay.ErrAlreadySeated,
	"tableplay.ErrNotSeated":       tableplay.ErrNotSeated,
	"tableplay.ErrTableFull":       tableplay.ErrTableFull,
	"tableplay.ErrGuardSeat":       tableplay.ErrGuardSeat,
	"tableplay.ErrHandOpen":        tableplay.ErrHandOpen,
	"tableplay.ErrNoHand":          tableplay.ErrNoHand,
	"tableplay.ErrNotEnoughSeats":  tableplay.ErrNotEnoughSeats,
	"tableplay.ErrCannotCover":     tableplay.ErrCannotCover,
	"tableplay.ErrNotYourTurn":     tableplay.ErrNotYourTurn,
	"tableplay.ErrNoCup":           tableplay.ErrNoCup,
	"tableplay.ErrBarred":          tableplay.ErrBarred,
	"tableplay.ErrTableClosed":     tableplay.ErrTableClosed,
	"tableplay.ErrBadAmount":       tableplay.ErrBadAmount,
	"tableplay.ErrNotInHand":       tableplay.ErrNotInHand,
	"tableplay.ErrAlreadyWatching": tableplay.ErrAlreadyWatching,
	"tableplay.ErrAlreadyTurned":   tableplay.ErrAlreadyTurned,
	"tableplay.ErrCheatNotAllowed": tableplay.ErrCheatNotAllowed,
	"tableplay.ErrBeatNotPassed":   tableplay.ErrBeatNotPassed,
	"tableplay.ErrNotShown":        tableplay.ErrNotShown,
	"tableplay.ErrBadAnswer":       tableplay.ErrBadAnswer,
	// the dice game's refusals, declared by tableplay since the dice settings went (S24e)
	"tableplay.ErrMustRoll":    tableplay.ErrMustRoll,
	"tableplay.ErrMustKeep":    tableplay.ErrMustKeep,
	"tableplay.ErrBadPick":     tableplay.ErrBadPick,
	"tableplay.ErrKeepTooFew":  tableplay.ErrKeepTooFew,
	"tableplay.ErrInvalidData": tableplay.ErrInvalidData,
}

// innerSentinels is the lists as one: everything a refusal is checked
// against, whichever module produced it.
//
// One collection rather than three call sites, so a new module underneath this
// seam is covered by every scenario in this file the moment its list is added
// here — which is the opposite of how the resolution and ref leaks survived
// rpg-toolkit#1058.
var innerSentinels = []map[string]error{compositionSentinels, resolutionSentinels, refSentinels, tableplaySentinels}

// sessionSentinels is the reviewed host-facing sentinel vocabulary. The AST
// completeness test below compares this allow-list with every exported Err*
// declaration in errors.go, so additions cannot silently escape review.
var sessionSentinels = map[string]error{
	"ErrNilInput":                 session.ErrNilInput,
	"ErrNilConfig":                session.ErrNilConfig,
	"ErrIncompleteConfig":         session.ErrIncompleteConfig,
	"ErrAmbiguousConfig":          session.ErrAmbiguousConfig,
	"ErrNoTurnDriver":             session.ErrNoTurnDriver,
	"ErrUnlandedAct":              session.ErrUnlandedAct,
	"ErrStatusCannotAnswer":       session.ErrStatusCannotAnswer,
	"ErrGivingRefused":            session.ErrGivingRefused,
	"ErrNotFound":                 session.ErrNotFound,
	"ErrBadRepository":            session.ErrBadRepository,
	"ErrNoSession":                session.ErrNoSession,
	"ErrNoEncounter":              session.ErrNoEncounter,
	"ErrNoCharacter":              session.ErrNoCharacter,
	"ErrBadCharacter":             session.ErrBadCharacter,
	"ErrNoRef":                    session.ErrNoRef,
	"ErrBadRef":                   session.ErrBadRef,
	"ErrBadNPC":                   session.ErrBadNPC,
	"ErrNoLoader":                 session.ErrNoLoader,
	"ErrUnknownContent":           session.ErrUnknownContent,
	"ErrShadowedRef":              session.ErrShadowedRef,
	"ErrNoMemberID":               session.ErrNoMemberID,
	"ErrNoDeclarationID":          session.ErrNoDeclarationID,
	"ErrStaleDeclaration":         session.ErrStaleDeclaration,
	"ErrNoMember":                 session.ErrNoMember,
	"ErrNotSeated":                session.ErrNotSeated,
	"ErrStoryTrimmed":             session.ErrStoryTrimmed,
	"ErrClosed":                   session.ErrClosed,
	"ErrNoEnding":                 session.ErrNoEnding,
	"ErrEmptyPath":                session.ErrEmptyPath,
	"ErrBrokenPath":               session.ErrBrokenPath,
	"ErrLocked":                   session.ErrLocked,
	"ErrDoorShut":                 session.ErrDoorShut,
	"ErrDoorHeld":                 session.ErrDoorHeld,
	"ErrNoConnection":             session.ErrNoConnection,
	"ErrNoIntel":                  session.ErrNoIntel,
	"ErrNoFaction":                session.ErrNoFaction,
	"ErrBadPosition":              session.ErrBadPosition,
	"ErrNoSessionID":              session.ErrNoSessionID,
	"ErrNoWorld":                  session.ErrNoWorld,
	"ErrNotOnWorldList":           session.ErrNotOnWorldList,
	"ErrNoEncounterID":            session.ErrNoEncounterID,
	"ErrSessionExists":            session.ErrSessionExists,
	"ErrSeatedElsewhere":          session.ErrSeatedElsewhere,
	"ErrNoSeat":                   session.ErrNoSeat,
	"ErrBadEquip":                 session.ErrBadEquip,
	"ErrArmorInFight":             session.ErrArmorInFight,
	"ErrBadRest":                  session.ErrBadRest,
	"ErrDuplicateMember":          session.ErrDuplicateMember,
	"ErrConflictingOffers":        session.ErrConflictingOffers,
	"ErrInvalidWorld":             session.ErrInvalidWorld,
	"ErrSharingNotBuilt":          session.ErrSharingNotBuilt,
	"ErrNoCalculation":            session.ErrNoCalculation,
	"ErrInBubble":                 session.ErrInBubble,
	"ErrSeen":                     session.ErrSeen,
	"ErrNotInFight":               session.ErrNotInFight,
	"ErrNotYourTurn":              session.ErrNotYourTurn,
	"ErrNoCause":                  session.ErrNoCause,
	"ErrNotACharacter":            session.ErrNotACharacter,
	"ErrNoSheet":                  session.ErrNoSheet,
	"ErrDowned":                   session.ErrDowned,
	"ErrBadAttack":                session.ErrBadAttack,
	"ErrBadInformation":           session.ErrBadInformation,
	"ErrCannotActivate":           session.ErrCannotActivate,
	"ErrBadActivation":            session.ErrBadActivation,
	"ErrBadCast":                  session.ErrBadCast,
	"ErrOutOfReach":               session.ErrOutOfReach,
	"ErrNotATarget":               session.ErrNotATarget,
	"ErrOutOfRange":               session.ErrOutOfRange,
	"ErrBadReach":                 session.ErrBadReach,
	"ErrBadRecordID":              session.ErrBadRecordID,
	"ErrNotVisible":               session.ErrNotVisible,
	"ErrUnwitnessed":              session.ErrUnwitnessed,
	"ErrNoOption":                 session.ErrNoOption,
	"ErrStaleOption":              session.ErrStaleOption,
	"ErrLineWeighed":              session.ErrLineWeighed,
	"ErrLockWorked":               session.ErrLockWorked,
	"ErrLockNeedsKey":             session.ErrLockNeedsKey,
	"ErrLockNeedsTool":            session.ErrLockNeedsTool,
	"ErrCannotMove":               session.ErrCannotMove,
	"ErrCannotAct":                session.ErrCannotAct,
	"ErrCannotSpeak":              session.ErrCannotSpeak,
	"ErrCannotAnswer":             session.ErrCannotAnswer,
	"ErrNoRoom":                   session.ErrNoRoom,
	"ErrNotDown":                  session.ErrNotDown,
	"ErrNoProp":                   session.ErrNoProp,
	"ErrNotHoldable":              session.ErrNotHoldable,
	"ErrAlreadyHeld":              session.ErrAlreadyHeld,
	"ErrCannotAfford":             session.ErrCannotAfford,
	"ErrBadCost":                  session.ErrBadCost,
	"ErrInvalidSession":           session.ErrInvalidSession,
	"ErrBadSessionLock":           session.ErrBadSessionLock,
	"ErrContinuationSpent":        session.ErrContinuationSpent,
	"ErrStaleCheckpoint":          session.ErrStaleCheckpoint,
	"ErrUnknownSite":              session.ErrUnknownSite,
	"ErrSaveFailed":               session.ErrSaveFailed,
	"ErrBadTurnOutcome":           session.ErrBadTurnOutcome,
	"ErrInvalidTradeOffer":        session.ErrInvalidTradeOffer,
	"ErrNotAVendor":               session.ErrNotAVendor,
	"ErrOutOfStock":               session.ErrOutOfStock,
	"ErrNotInInventory":           session.ErrNotInInventory,
	"ErrWrongPrice":               session.ErrWrongPrice,
	"ErrInsufficientFunds":        session.ErrInsufficientFunds,
	"ErrNoTable":                  session.ErrNoTable,
	"ErrBadTableMove":             session.ErrBadTableMove,
	"ErrAlreadyAtTable":           session.ErrAlreadyAtTable,
	"ErrNotAtTable":               session.ErrNotAtTable,
	"ErrTableFull":                session.ErrTableFull,
	"ErrHandOpen":                 session.ErrHandOpen,
	"ErrFightAtTable":             session.ErrFightAtTable,
	"ErrNoHand":                   session.ErrNoHand,
	"ErrNotEnoughSeats":           session.ErrNotEnoughSeats,
	"ErrCannotCover":              session.ErrCannotCover,
	"ErrCannotPayAtTable":         session.ErrCannotPayAtTable,
	"ErrNoCup":                    session.ErrNoCup,
	"ErrBarred":                   session.ErrBarred,
	"ErrTableClosed":              session.ErrTableClosed,
	"ErrTableFromBeforeTheChange": session.ErrTableFromBeforeTheChange,
	"ErrAlreadyWatching":          session.ErrAlreadyWatching,
	"ErrAlreadyTurned":            session.ErrAlreadyTurned,
	"ErrCheatNotAllowed":          session.ErrCheatNotAllowed,
	"ErrBeatNotPassed":            session.ErrBeatNotPassed,
	"ErrNotShown":                 session.ErrNotShown,
	"ErrInvalidUnpackRequest":     session.ErrInvalidUnpackRequest,
	"ErrNotAPack":                 session.ErrNotAPack,
	"ErrBadPackContents":          session.ErrBadPackContents,
	"ErrWindowOpen":               session.ErrWindowOpen,
	"ErrNoWindow":                 session.ErrNoWindow,
	"ErrNotAudience":              session.ErrNotAudience,
	"ErrNotOffered":               session.ErrNotOffered,
	"ErrStalePause":               session.ErrStalePause,
	"ErrLevelNotOffered":          session.ErrLevelNotOffered,
	"ErrBadLevelRequest":          session.ErrBadLevelRequest,
	"ErrCannotAdvance":            session.ErrCannotAdvance,
	"ErrSavedByOlderVersion":      session.ErrSavedByOlderVersion,
}

// TestExportedSentinelAllowListIsComplete makes sessionSentinels an actual
// allow-list rather than a list that can become incomplete unnoticed. It scans
// every Go file in the package, not just errors.go, so a stray exported Err*
// sentinel beside its one caller cannot bypass review.
func TestExportedSentinelAllowListIsComplete(t *testing.T) {
	paths, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatalf("glob package Go files: %v", err)
	}
	found := map[string]bool{}
	for _, path := range paths {
		file, parseErr := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if parseErr != nil {
			t.Fatalf("parse %s: %v", path, parseErr)
		}
		for _, declaration := range file.Decls {
			gen, ok := declaration.(*ast.GenDecl)
			if !ok || gen.Tok != token.VAR {
				continue
			}
			for _, spec := range gen.Specs {
				values, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for _, name := range values.Names {
					if name.IsExported() && strings.HasPrefix(name.Name, "Err") {
						found[name.Name] = true
					}
				}
			}
		}
	}
	for name := range found {
		if _, ok := sessionSentinels[name]; !ok {
			t.Errorf("exported sentinel %s is not reviewed in sessionSentinels", name)
		}
	}
	for name := range sessionSentinels {
		if !found[name] {
			t.Errorf("sessionSentinels lists %s, which is no longer declared", name)
		}
	}
}

// SentinelSuite drives each reachable refusal and checks what a host can match
// on afterwards.
type SentinelSuite struct {
	suite.Suite

	sessions   *fakeSessions
	encounters *fakeEncounters
	mgr        *session.Manager
}

func TestSentinelSuite(t *testing.T) { suite.Run(t, new(SentinelSuite)) }

// TestDeclarationSentinelVocabulary pins the selector-boundary additions as
// distinct host remedies. Completeness belongs to the exported allow-list/count
// test above rather than a tautological local len-two assertion.
func TestDeclarationSentinelVocabulary(t *testing.T) {
	selectorSentinels := []error{
		sessionSentinels["ErrNoDeclarationID"],
		sessionSentinels["ErrStaleDeclaration"],
	}
	for i, left := range selectorSentinels {
		for j, right := range selectorSentinels {
			if i != j && errors.Is(left, right) {
				t.Fatalf("selector sentinels %d and %d are not distinct", i, j)
			}
		}
	}
}

func (s *SentinelSuite) SetupTest() {
	s.sessions, s.encounters = newFakeSessions(), newFakeEncounters()
	characters := testCharacters()
	mgr, err := newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: session.Pass{}, Sessions: s.sessions, Encounters: s.encounters,
		Characters: characters,
	})
	s.Require().NoError(err)
	s.mgr = mgr

	// offsetWorld is the fixture with the most map in it: two regions
	// painted away from the origin, a door between them, and endings on both
	// sides. Painting it out there matters — a cell outside every region is
	// a real coordinate rather than a negative number, which is the mistake
	// a client actually makes.
	launchScene(s.T(), mgr, offsetWorld())
	lookAgainLive(s.T(), mgr, characters, s.sessions, "sess")
}

// refusedInOurVocabulary is the whole assertion of this file, in both
// directions: the sentinel a host is documented to match on is present, and not
// one of the inner modules' is.
//
// Asserting only the first half is what let this class of leak in. A refusal
// can carry our sentinel and theirs at the same time — errors.Is walks the
// whole chain — so the presence of ours proves nothing at all about what else
// the host can reach.
func (s *SentinelSuite) refusedInOurVocabulary(err error, want error) {
	s.T().Helper()
	s.Require().Error(err)
	s.Require().ErrorIs(err, want, "the host is answered in this package's vocabulary")
	for _, module := range innerSentinels {
		for name, inner := range module {
			s.NotErrorIs(err, inner,
				"a host can reach "+name+" through this refusal, and one that matched on it "+
					"would break the day that module is replaced (S2)")
		}
	}
}

// armedDuel rewires this suite onto a world where a swing means something.
//
// The map fixture in SetupTest is the wrong shape for one: its cast carries no
// weapon, and its rooms are anchored to make PATHING mistakes real rather than
// to put two people within reach of each other. duelWorld is already the
// smallest world a strike resolves in, so the swings below are the same swings
// attack_test.go pins rather than a second arrangement that could drift from
// them.
//
// The character repository is the parameter because every case here turns on
// what the host stored — an empty hand, one sheet under two names — which is
// the only part of a duel these refusals differ in.
func (s *SentinelSuite) armedDuel(chars *fakeCharacters) *session.Manager {
	encounters := newFakeEncounters()
	sessions := newFakeSessions()
	mgr, err := newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: session.Pass{}, Sessions: sessions, Encounters: encounters,
		Characters: chars,
	})
	s.Require().NoError(err)

	// Launch rests and re-saves every party sheet, and refuses one it cannot
	// read. What the host stored is this case's whole subject, so the duel is
	// launched on plain sheets and the stored ones are put back afterwards —
	// the state a host's repository is in once the run is under way.
	stored := map[string]*character.Data{}
	for _, id := range []string{"alice", "bob"} {
		if sheet, ok := chars.byID[id]; ok {
			stored[id] = sheet
		}
		chars.byID[id] = armedFighter(id)
	}
	launchDuel(s.T(), mgr, encounters)
	lookAgainLive(s.T(), mgr, chars, sessions, "sess")
	for _, id := range []string{"alice", "bob"} {
		if sheet, ok := stored[id]; ok {
			chars.byID[id] = sheet
		} else {
			delete(chars.byID, id)
		}
	}
	return mgr
}

func (s *SentinelSuite) swing(mgr *session.Manager) error {
	s.T().Helper()
	_, err := mgr.Attack(context.Background(), &session.AttackInput{
		Session: "sess", Attacker: "alice", Target: "bob",
		DeclarationID: currentAttackID(s.T(), mgr, "sess", "alice"),
	})
	return err
}

// TestAWalkOffTheMap is the headline case, and the reason this file exists.
//
// Pathing to a cell no room owns is arithmetic any client can get wrong — not
// corrupt state, not a defect in this package, just a route computed one cell
// too far. It is therefore the leak a real host hits first.
func (s *SentinelSuite) TestAWalkOffTheMap() {
	// alice stands on authored [41,21]; the hall is painted over columns
	// 40..45 of rows 20..25. She steps to its west edge, then off the map.
	off := hexCell(39, 21)
	_, err := s.mgr.Move(context.Background(), &session.MoveInput{
		Session: "sess", Member: "alice",
		Path: []spatial.Position{hexCell(40, 21), off},
	})
	s.refusedInOurVocabulary(err, session.ErrBadPosition)
	s.Contains(err.Error(), fmt.Sprintf("(%v, %v)", off.X, off.Y),
		"and the refusal still names the cell that was refused")
}

// TestAnEntryOffTheMap covers both doors onto a board with the same mistake.
//
// Join and Launch share one placement path, so a leak in it is a leak in both;
// asserting through both is what proves the sharing is real rather than
// remembered.
func (s *SentinelSuite) TestAnEntryOffTheMap() {
	nowhere := spatial.Position{X: 900, Y: 900}

	_, joinErr := s.mgr.Join(context.Background(), &session.JoinInput{
		Session: "sess", Member: "bob", Position: nowhere,
	})
	s.refusedInOurVocabulary(joinErr, session.ErrBadPosition)

	// A second run, so the monster is the only thing wrong with it: bob is
	// seated nowhere yet, and the authored cell is as far off the map as the
	// joiner's.
	sc := offsetWorld()
	sc.Session = "another"
	sc.Party = []sceneSeat{seatAt("bob", 41, 21)}
	sc.Monsters = []dungeonspec.MonsterPlacement{monsterAt("skel-1", refs.Monsters.Skeleton().String(), 900, 900)}
	_, launchErr := hostLaunch(s.mgr, context.Background(), sceneInput(sc))
	s.refusedInOurVocabulary(launchErr, session.ErrBadPosition)
}

// TestACorruptStoredWorld is the case every verb shares, because every verb
// begins by loading.
//
// A blob whose member stands in a room the field does not declare is exactly
// what a hand-edited or half-migrated store looks like, and the composition
// refuses it in its own vocabulary — several sentinels deep. The host is
// entitled to hear "the stored world is invalid" and nothing else: the leaves
// underneath the composition (clock, intel, record) are replaceable too, and
// they report through the same channel.
func (s *SentinelSuite) TestACorruptStoredWorld() {
	// A cell no region owns — the stored world naming somewhere that is
	// not on the map. Was `Room = "nowhere"` before members stopped
	// carrying a room at all (rpg-toolkit#1059).
	s.encounters.byID["sess"].Members[0].Cell = &encounter.PositionData{X: 9999, Y: 9999}
	ctx := context.Background()

	_, err := s.mgr.Status(ctx, &session.StatusInput{Session: "sess"})
	s.refusedInOurVocabulary(err, session.ErrInvalidWorld)

	_, err = s.mgr.Where(ctx, &session.WhereInput{Session: "sess", Member: "alice"})
	s.refusedInOurVocabulary(err, session.ErrInvalidWorld)

	_, err = s.mgr.Move(ctx, &session.MoveInput{
		Session: "sess", Member: "alice", Path: []spatial.Position{hexCell(42, 22)},
	})
	s.refusedInOurVocabulary(err, session.ErrInvalidWorld)

	s.Contains(err.Error(), "owned by no region",
		"and the refusal still names the room the blob invented")
}

// TestAWorldThatWillNotLoad is the corrupt blob's twin at the OTHER door: the
// same refusal, reached before anything is stored rather than after.
//
// A host authoring a world gets it wrong long before a store corrupts one, so
// this is the first refusal most integrations meet — and the composition
// answers it with several sentinels stacked, which is several ways to couple a
// host to a module we intend to replace.
func (s *SentinelSuite) TestAWorldThatWillNotLoad() {
	// A field that paints no floor at all: the authoring mistake a launch
	// builds the world from, refused before anything is stored.
	broken := offsetWorld()
	broken.Session = "another"
	broken.Party = []sceneSeat{seatAt("bob", 41, 21)}
	broken.Field.Regions = nil

	_, err := hostLaunch(s.mgr, context.Background(), sceneInput(broken))
	s.refusedInOurVocabulary(err, session.ErrInvalidWorld)
}

// TestAMemberTheEncounterDoesNotHave covers the reads that ask the composition
// about somebody by name.
func (s *SentinelSuite) TestAMemberTheEncounterDoesNotHave() {
	ctx := context.Background()

	_, err := s.mgr.View(ctx, &session.ViewInput{Session: "sess", Member: "nobody"})
	s.refusedInOurVocabulary(err, session.ErrNoMember)

	_, err = s.mgr.Turn(ctx, &session.TurnInput{Session: "sess", Member: "nobody"})
	s.refusedInOurVocabulary(err, session.ErrNoMember)
}

// TestAnEndingThatWasNeverDeclared and TestAClosedEncounter cover the write
// verbs' own refusals, which already route through translate — regression
// guards rather than new ground.
func (s *SentinelSuite) TestAnEndingThatWasNeverDeclared() {
	_, err := s.mgr.End(context.Background(), &session.EndInput{
		Session: "sess", Ending: "never-declared",
	})
	s.refusedInOurVocabulary(err, session.ErrNoEnding)
}

func (s *SentinelSuite) TestAClosedEncounter() {
	ctx := context.Background()

	// Walked onto rather than declared: offsetWorld's endings both fire on a
	// position, so the encounter is closed the way the game closes it.
	out, err := s.mgr.Move(ctx, &session.MoveInput{
		Session: "sess", Member: "alice",
		Path: []spatial.Position{hexCell(42, 21), hexCell(43, 21), hexCell(44, 21)},
	})
	s.Require().NoError(err)
	s.Require().NotNil(out.Outcome, "the walk ended the encounter")

	_, err = s.mgr.Move(ctx, &session.MoveInput{
		Session: "sess", Member: "alice", Path: []spatial.Position{hexCell(44, 22)},
	})
	s.refusedInOurVocabulary(err, session.ErrClosed)
}

// TestEndingATurnWhileFreeRoaming is the one refusal whose translation changes
// the WORD as well as the package — the composition's "no bubble" is this
// seam's "not in a fight" — so it also pins that translate is a mapping rather
// than a rewrap.
func (s *SentinelSuite) TestEndingATurnWhileFreeRoaming() {
	_, err := s.mgr.EndTurn(context.Background(), &session.EndTurnInput{
		Session: "sess", Member: "alice",
	})
	s.refusedInOurVocabulary(err, session.ErrNotInFight)
}

// TestASwingWithAnEmptyHandIsNotRefused pins the other side of rpg-toolkit#1168
// at this seam: a character with nothing in the main hand swings anyway — an
// unarmed strike, the rule rather than a gap — so this is no longer among the
// refusals a host meets from the rules. See attack_test.go's
// TestAnEmptyHandThrowsAnUnarmedStrike for the numbers.
func (s *SentinelSuite) TestASwingWithAnEmptyHandIsNotRefused() {
	mgr := s.armedDuel(newFakeCharacters(unarmedFighter("alice"), armedFighter("bob")))

	err := s.swing(mgr)
	s.NoError(err)
}

// TestOneSheetStoredUnderTwoNames pins repository identity validation ahead of
// resolution and offer policy. The roster holds two members and the repository
// answers both with Alice's sheet; the successful wrong-ID lookup is a host
// contract violation rather than a Conscious fallback or stale declaration.
func (s *SentinelSuite) TestOneSheetStoredUnderTwoNames() {
	chars := newFakeCharacters(armedFighter("alice"))
	chars.byID["bob"] = armedFighter("alice")
	mgr := s.armedDuel(chars)

	_, err := mgr.Afford(context.Background(), &session.AffordInput{Session: "sess", Member: "alice"})
	s.refusedInOurVocabulary(err, session.ErrBadRepository)
}

// TestASwingWithAnUnreadableSheet is the loader's own refusal on the swing
// path, kept here as the case that guards the OTHER wrap in the compiler.
//
// The rulebook answers this one through rpgerr rather than a sentinel value, so
// there is nothing for a host to match on beyond our own ErrBadCharacter. It is here because that is a property of the character module this
// package does not control: the day a sentinel appears underneath the strict
// load, this scenario is what notices.
func (s *SentinelSuite) TestASwingWithAnUnreadableSheet() {
	mgr := s.armedDuel(newFakeCharacters(unreadableFighter("alice"), armedFighter("bob")))

	err := s.swing(mgr)
	s.refusedInOurVocabulary(err, session.ErrBadCharacter)
}

// TestADownedActorIsRefusedInOurWords is the death lane's own refusal, and the
// reason it belongs in this file is the two sentinels standing right behind it.
//
// The capability that answers "who is down" lives in this package, but the
// question is the composition's, and the composition has two ways to complain
// about the answer: encounter.ErrNoStanding if none was supplied, and
// encounter.ErrNotMember if one names somebody who is not in the roster. Both
// are reachable through a mis-wired seam rather than through a caller mistake —
// which is exactly the kind of leak that arrives wearing a working feature's
// clothes. A host that came to match on either would be coupled to the module
// this seam exists to keep replaceable.
//
// So the refusal is driven for real: bob puts alice at zero hit points, and
// alice is then refused the verbs a downed member cannot drive.
func (s *SentinelSuite) TestADownedActorIsRefusedInOurWords() {
	alice := armedFighter("alice")
	setLevel(alice, 5)
	bob := armedFighter("bob")
	// The lawful damage die caps the longsword at 8 + 3 per swing, so two
	// swings (22) must be enough to put bob at zero inside alice's own
	// two-attack turn — which is the scene this test has always staged.
	bob.HitPoints = 12
	mgr := s.armedDuel(newFakeCharacters(alice, bob))
	ctx := context.Background()

	for i := 0; i < 2; i++ {
		_, err := mgr.Attack(ctx, &session.AttackInput{
			Session: "sess", Attacker: "alice", Target: "bob",
			DeclarationID: currentAttackID(s.T(), mgr, "sess", "alice"),
		})
		s.Require().NoError(err)
	}
	_, err := mgr.EndTurn(ctx, &session.EndTurnInput{
		Session: "sess", Member: "alice",
		DeclarationID: currentEndTurnID(s.T(), mgr, "sess", "alice"),
	})
	s.Require().NoError(err, "Dying bob retains and receives the next turn")

	_, moveErr := mgr.Move(ctx, &session.MoveInput{
		Session: "sess", Member: "bob", Path: []spatial.Position{{X: 2, Y: 2}},
	})
	s.refusedInOurVocabulary(moveErr, session.ErrDowned)

	_, swingErr := mgr.Attack(ctx, &session.AttackInput{
		Session: "sess", Attacker: "bob", Target: "alice",
	})
	s.refusedInOurVocabulary(swingErr, session.ErrDowned)
	s.Contains(swingErr.Error(), "bob", "and the refusal still names who could not act")
}

// TestASecondSwingInOneTurn is the economy's refusal, driven for real.
//
// This is the most ORDINARY mistake on the list. Every other case here is a
// caller getting something wrong — a route off the map, a malformed ref, one
// sheet stored under two names — and this one is a player doing exactly what
// the game invites them to do and being told they have already acted. It will be
// the refusal a host sees most often by a wide margin, which makes it the one a
// leaked sentinel would hurt through most.
//
// The scene is a real fight rather than the duel the rest of this file uses,
// because free roam charges nothing and the refusal has no path there. See
// aFight in economy_test.go.
func (s *SentinelSuite) TestASecondSwingInOneTurn() {
	mgr, _, _, _ := aFight(s.T(), armedFighter("alice"), []int{1, 1, 1, 1})
	ctx := context.Background()

	_, err := mgr.Attack(ctx, &session.AttackInput{
		Session: "sess", Attacker: "alice", Target: "skeleton",
		DeclarationID: currentAttackID(s.T(), mgr, "sess", "alice"),
	})
	s.Require().NoError(err, "the first swing is bought by the Attack action")

	_, err = mgr.Attack(ctx, &session.AttackInput{
		Session: "sess", Attacker: "alice", Target: "skeleton",
		DeclarationID: currentAttackID(s.T(), mgr, "sess", "alice"),
	})
	s.refusedInOurVocabulary(err, session.ErrStaleDeclaration)
}

// TestALaunchPlacingAMalformedRef is the third module and the second door.
//
// A ref crosses this seam as a string, so getting one wrong is the most
// ordinary mistake a host can make — a bare "skeleton" where the catalog wanted
// "dnd5e:monsters:skeleton". The parser underneath answers in core's
// vocabulary, and a host that matched on core.ErrTooFewSegments would be
// coupled to the fact that this package parses refs with core at all.
func (s *SentinelSuite) TestALaunchPlacingAMalformedRef() {
	sc := offsetWorld()
	sc.Session = "another"
	sc.Party = []sceneSeat{seatAt("bob", 41, 21)}
	sc.Monsters = []dungeonspec.MonsterPlacement{monsterAt("skel-1", "skeleton", 42, 22)}
	_, err := hostLaunch(s.mgr, context.Background(), sceneInput(sc))
	s.refusedInOurVocabulary(err, session.ErrBadRef)
	s.Contains(err.Error(), "skeleton",
		"and the refusal still names the ref it could not read")
	s.Contains(err.Error(), "segments",
		"and still says what was wrong with it")
}
