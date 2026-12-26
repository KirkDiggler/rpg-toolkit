// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

// castleContentHash is the castle's content hash. A change here is a change
// to the castle or to what the hash covers: make it deliberately.
// The combined compiled shape includes structural sections and material-channel
// fields, even nil. Channel intent is compiled content; it is not lighting logic.
// This pin must be recomputed after a base merge, not taken from either side.
// ContentHash is engine-version-local; legacy persisted SiteHash is separate.
//
// rpg-project#989 slice 8i EDIT: the hash walks compiled fields by reflection,
// so the new `TriggerRecognized.Anyone` field moves it though the castle's
// YAML is byte-identical. Old: 4bcaf68f2ab7eaba85181e0f5ec28e793a938924f46e65c76cc38fe51791f836.
// The committed compiled picture (TestEveryContentFileCompilesToItsCommittedPicture)
// is unchanged: the field is left out when false.
//
// rpg-project#989 slice 8n EDIT: the hash walks compiled fields by reflection,
// so the new `MonsterPlacement.RoleOutcomes` field moves it though the castle's
// YAML is byte-identical. Old: b9cf108f4e956bc5683d0de6b3656e720fca13a896bd675abc9e2de768554f75.
// The committed compiled picture (TestEveryContentFileCompilesToItsCommittedPicture)
// is unchanged: the field is left out when empty.
//
// rpg-project#989 slice 8r EDIT: the castle's gate is written in the new
// pieces (no interactions, arrest or jail), so the castle's content moved.
// Old: e91551bc6239792b170962d992cd99e33754545e1c8f2c067e03142b126d3ba4.
//
// rpg-project#989 slice R2a EDIT: the address, the arrest and custody are
// removed from the engine, and the hash walks compiled fields by reflection,
// so the fields that went (`Consequence.Arrest` and `Jail`, an interaction's
// approach, the arrest's records) move it. The castle's file is byte-identical.
// Old: 3586300dd13a15f440b0407738d2ea4e5004a6c7d9a2431330095018aeb147f3.
//
// rpg-project#989 slice R2b EDIT: the old conversation's code is removed from
// the engine, and the same walk is moved again by the fields that went
// (`FieldInput.Interactions`, `Option.Advance`, `TriggerData.Interaction`
// and `.States`, `OptionData.Advance`). The castle's file is byte-identical.
// Old: dfcf7db8052b683fc74a97b15c8f565061fc6239e1387f0e877e716bb438c052.
//
// rpg-project#1409 EDIT: a thing keeps notes, written where it lies. The hash
// walks compiled fields by reflection, so a field that did not exist moves
// it even where the castle never writes it: `Recognition.In` is new. The
// castle's file is byte-identical.
// Old: 3113846feb6030a42dff47c18afd3b06fde1fa181a2aa15c7c04f1ee261e41f6.
//
// rpg-project#1409 EDIT (reading): a thing keeps notes, read where it lies.
// The same reflection walk: `Recognition.From` is a new compiled field, so it
// moves the hash though the castle's file is byte-identical.
// Old: ab871622b500e4346413baa6c4dbe4c0e5bbcd7fd5e3ccc6bd1d6038f2b2f56c.
//
// rpg-project#1416 EDIT: the gate reacts to what its lines told it. The
// castle's file changed: `gate-claim` is given by the lines that move the
// gate, and the gate's routine waits for it.
// Old: 32bef326a7e75987e8db4fb3db28b57188e459274143f2ce02aad44dd4b8efb4.
//
// rpg-project#1451 EDIT: a row gives an item or coins. The hash walks compiled
// fields by reflection, so `Consequence.Item` and `Consequence.Coins`, two new
// compiled fields, move it though the castle's file is byte-identical.
// Old: 46cdde4996969cacf534954ec1b9acff087f3128a034e2aa32bb435353920c72.
//
// rpg-project#1476 EDIT: a lock opens to a key. The hash walks compiled fields
// by reflection, so `CheckApproach.Key`, a new compiled field, moves it though
// the castle's file is byte-identical and no committed picture changes (the
// field is left out of a lock's JSON when empty).
// Old: 8125edff720e174a061502d5a946e69e09cc0191bbc220aa423982a26f7a48c5.
//
// rpg-project#1470 EDIT: a row takes an item or coins. The hash walks compiled
// fields by reflection, so `Consequence.Take`, one new compiled field, moves it
// though the castle's file is byte-identical.
// Old: 6ed0f10c4e44d54bb42ed33446ae173b50b0b663958f8f5a06c1582a36ae506b.
//
// rpg-project#1458 EDIT: a site declares games and tables. The hash walks
// compiled fields by reflection, so Compiled.GameTables, a new compiled field,
// moves it though the castle's file is byte-identical.
// Old: 3680057605b5d34116e1278fb0bbf8beab8e4009278dc5e29ed93dea77d665df.
//
// rpg-project#1496 EDIT: a row hands a held thing over. The hash walks compiled
// fields by reflection, so Consequence.Prop, TakeGrant.Prop and the new
// TriggerSpokenToHolds, which the castle uses none of, move it though the
// castle's file is byte-identical.
// Old: 5e6976553660dbce3619a56e82cb9e72747164fe8f884187df2997416c73ac7c.
//
// rpg-project#1560 EDIT: pinning mind/behavior v0.30.0 adds the compiled fields
// Answer.Play (a row names a way of playing) and When.Status. The hash walks
// compiled fields by reflection, so they move it though the castle's file is
// byte-identical; this lane's own spec field, AnswerSpec.Play, moves nothing
// further.
// Old: 2501f44f1e37f277a71b5c78d9ca1bfcec457f384b38f957dff0a8121797dad3.
// Old: f20dfcb03d3d352aa91baadf4b1d19aaf9d3db078bfcf0656f4b33e76d0fbc09 (before the mind/behavior v0.31.0 pin added When.Number to every row's encoding).
// Old: ef5cb3f78315dc2061c1443fde6963096206ec2fd0d6a75fb6f90ac09587746e (before mind/machine added State.Answers to every compiled recipe: proved on a clean main with only that pin changed).
//
// rpg-project#1587 EDIT (one-door S3a): two moves, each proved on its own with
// the castle's file byte-identical. (1) Pinning mind/behavior v0.33.0 adds
// Answer.Host to every row's encoding: on a clean main with ONLY go.mod
// changed the hash is 3008bb96e79b0a9fedf6f75547994e79d5ce7abbfdb7dd5ede87cb326b4e376d.
// (2) BoundBehavior.Lists, the sender each list answers to, is a new compiled
// field: it moves 3008bb96... to the value below.
// Old: 7a1b977dc7c4ecaa305b88cbcd8f8c0d66d4418fa6a1fc8c7fd75b8897b564f6.
// Old: 3008bb96e79b0a9fedf6f75547994e79d5ce7abbfdb7dd5ede87cb326b4e376d (after the mind/behavior v0.33.0 pin alone).
//
// rpg-project#1591 EDIT (one-door S5b): pinning mind/behavior v0.34.0 adds
// When.Noted to every row condition's encoding. Proved on a clean main with ONLY
// go.mod changed (the castle's file byte-identical, no encounter code touched).
// Old: aca6cca12df823cab8eec081167ea859078fc59f6d27048554b3ab398921a4f5.
//
// rpg-project#1596 EDIT (one-door cleanup): pinning mind/behavior v0.34.1 and
// mind/machine v0.4.1 removes Answer.Play and State.Answers from every compiled
// row and recipe. Proved on a clean main with ONLY go.mod changed (the castle's
// file byte-identical, the encounter's own edits do not touch a hashed field).
// Old: a4878fa58e4c7a443204e570132c61151542363fefe77bde57a6a5ee9f423a05.
//
// rpg-project#1717 EDIT (select, site and encounter): BoundBehavior.Selects, how
// each list selects, is a new compiled field. The walker writes every field by
// name, so every site with behaviors gains `Selects:nil;`; the walker is unchanged.
// Old: 292075a99b3cc519160d75c488720848ea4bc01072dc2eee8b9ba227e8072d27.
//
// rpg-project#1812 EDIT (a lock's rolled way can need a thing): CheckApproach.Needs,
// the holdable prop a rolled way needs carried, is a new compiled field. The walker
// writes every field by name, so every locked door's ways gain `Needs:"";`; the walker
// and the castle's file are unchanged.
// Old: cb9769870ed3cf40cddb86e3bf3e801c76ff06e63b0c56b0228605e632002fb7.
//
// rpg-project#1821 EDIT (tool is the word; needs is withdrawn): CheckApproach.Needs is
// removed, so every locked door's ways lose `Needs:"";`, and the castle's two
// thieves'-tools ways now write `thieves-tools` for `dnd5e:item:thieves-tools`; the
// walker is unchanged.
// Old: 43d393137a91c94f30f151d7705317904f2bd54a28360052069bb12d836c55b6.
//
// rpg-project#1830 EDIT: the kitchen and cells lock ways carry
// `dnd5e:tools:thieves-tools` instead of `thieves-tools`.
// Old: 1faea27fc7d7e97111c9198e98807f4fc29f96fb96b1f10c4aee93a25fb2dbac.
//
// rpg-project#1845 EDIT: the canonical bytes differ only in the three weapon
// field names on templates and monster placements.
// Old: 7cb78df811d4ffbcd23c3fe45da8896bb025f8c0b660792979a4f273bf9b1832.
//
// Repeat-giving words EDIT: the castle's statuses write `again: refused`
// where they wrote `again: ignored`, the root's renamed word.
// Old: e4361d0d9006823c7cef449692394783b5b95c7c32a5d16fe0e556023d47f864.
//
// Names-only EDIT (rpg-project#1932): the castle's five statuses leave the
// site for the world's list, the compile names each by id with its paths, and
// the march's giving names `place: region-cells`, carried as {place: …}.
// Old: defa2979d048a6faa1f8a3c333cafe731f20b0f97ab6e0ada7b6d7cc6cb76603
// (and 4dc62743… on the trial branch, when the giving wrote a general
// `with: { region: … }`).
//
// Givings EDIT (rpg-project#1932): each named status says which of its paths
// give it and the place each names, so a host can refuse an unplaced giving
// of a relocating status at its own path.
// Old: 733b44a28fb303cb3935d1425ef3293a4ac54ca8e37ea68499ac91bd4a188828.
const castleContentHash = "b12e3ad493279675b93aead0752182290739d496c42778944be86c57c168cd71"

func contentHashOf(t *testing.T, src string) encounter.ContentHash {
	t.Helper()
	c, err := dungeonspec.Load([]byte(src))
	require.NoError(t, err)
	h, err := c.ContentHash()
	require.NoError(t, err)
	return h
}

// fileOf is a content file's source.
func fileOf(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	return string(raw)
}

// hashEdited is src with the first place it writes old changed.
func hashEdited(t *testing.T, src, old, replacement string) string {
	t.Helper()
	require.Contains(t, src, old, "precondition: the file writes %q", old)
	return strings.Replace(src, old, replacement, 1)
}

// TestTheCastlesContentHashIsPinned: a change to the castle, or to what the
// hash covers, is made deliberately.
func TestTheCastlesContentHashIsPinned(t *testing.T) {
	require.Equal(t, encounter.ContentHash(castleContentHash), contentHashOf(t, fileOf(t, "testdata/world-builder-v4-castle.yaml")))
}

// TestTheContentHashNamesAStatus (rpg-project#1024, rpg-project#1932): which
// status a row gives is content, so its id changes the hash, and so does how
// long it lasts. Its words are the world's and are no part of a site's hash.
// Cut from the small vault so it stays quick.
func TestTheContentHashNamesAStatus(t *testing.T) {
	t.Parallel()
	const timed = "                apply_status: { status: rested, to: speaker, until: { rounds: 3 } }\n"
	vault := vaultWithAStatus(t, vaultApply, timed)
	v := contentHashOf(t, vault)
	require.Equal(t, v, contentHashOf(t, vault), "two compiles of one file")
	require.NotEqual(t, v, contentHashOf(t, hashEdited(t, vault, "status: rested", "status: weary")), "which status")
	require.NotEqual(t, v, contentHashOf(t, hashEdited(t, vault, "rounds: 3", "rounds: 4")), "how long")
	require.Equal(t, v, contentHashOf(t, hashEdited(t, vault, "until: { rounds: 3 }", "until: {rounds: 3}")),
		"a giving's layout is not content")
}

// TestTheContentHashNamesWhatTheAuthorWrote (rpg-project#1001): two compiles
// of one file hash alike; a comment does not change it; a line's words, a
// DC, a machine's step and a post each do.
func TestTheContentHashNamesWhatTheAuthorWrote(t *testing.T) {
	machine := fileOf(t, "readback/testdata/machine-site.yaml")
	site := fileOf(t, "testdata/world-builder-v4-site.yaml")
	m, s := contentHashOf(t, machine), contentHashOf(t, site)
	require.Equal(t, m, contentHashOf(t, machine), "two compiles of one file")
	require.Equal(t, m, contentHashOf(t, hashEdited(t, machine, "# THE MACHINE SITE", "# The machine site")), "a comment is not content")
	require.NotEqual(t, m, contentHashOf(t, hashEdited(t, machine, "say: Halt.", "say: Stop.")), "a line's words")
	require.NotEqual(t, m, contentHashOf(t, hashEdited(t, machine, "reason: stood aside", "reason: stood back")), "a machine's step")
	require.NotEqual(t, m, contentHashOf(t, hashEdited(t, machine, "against: entering", "against: leaving")), "a post")
	require.NotEqual(t, s, contentHashOf(t, hashEdited(t, site, "dc: ", "dc: 2")), "a check's DC")

	// WHAT THE TYPES' JSON DROPS (rpg-project#1001): a void and an
	// orientation encode as {}, and still change the hash.
	tomb := fileOf(t, "testdata/reference-tomb.yaml")
	require.NotEqual(t, contentHashOf(t, tomb), contentHashOf(t, hashEdited(t, tomb, "void: opaque", "void: transparent")),
		"the void changes what every creature can see")
	pointy := dungeonspec.Compiled{Key: "k", Field: encounter.FieldInput{Canvas: encounter.CanvasInput{
		Void: encounter.VoidIsOpaque(), Orientation: encounter.HexesArePointyTop()}}}
	flat := pointy
	flat.Field.Canvas.Orientation = encounter.HexesAreFlatTop()
	hp, err := pointy.ContentHash()
	require.NoError(t, err)
	hf, err := flat.ContentHash()
	require.NoError(t, err)
	require.NotEqual(t, hp, hf, "the hex orientation")
}
