package dungeonspec

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"gopkg.in/yaml.v3"
)

// THE SHAPE WALK STOPS AT THE PRESENTATION (rpg-project#479, R3). The
// scene and the coordinate frame are the World Builder's
// content: the editor's scalar bounds, its frame
// vocabulary, its item and group caps and its parent/support graph were
// mirrored here and are gone, along with the typed shapes they judged. What
// this decoder still reads out of those three subtrees is the handful of
// values play depends on, and single_room_lowering.go names every one of them
// by path and by the gameplay fact that needs it.
//
// STRICTNESS OVER THE PRESENTATION BELONGS TO THE CODEC THAT OWNS IT — the
// web's, which already validates the draft it authors and refuses what it
// does not know. An unknown key inside `scene` or `coordinateFrame`
// therefore decodes here without a word. (`workspace` is not presentation any
// more: it is gone, and `room.workspace` is refused as the unknown key it is —
// rpg-project#725, R3.) Strictness over the
// GAMEPLAY grammar is unchanged: KnownFields(true) and the shape walk below
// still cover the root, `play`, `room.room` and every site key, and a typo
// in any of them is still refused at its own path.

// Approved gameplay values (the play block's policies, and the ref type
// monster placements carry).
const (
	transparentVoid     = "transparent"
	brightLighting      = "bright"
	centreCoverStanding = "centre-covered"
	monstersRefType     = "monsters"
)

// Field-error messages. Constant so the same defect always reports the same
// words.
const (
	errRequired      = "is required"
	errNotNull       = "must not be null"
	errNotAString    = "must be a string"
	errNotAnInteger  = "must be an integer"
	errNotABool      = "must be true or false"
	errNotAMapping   = "must be a mapping"
	errNotAList      = "must be a list"
	errLiveSceneProp = "must name a live scene prop"
	errDuplicateID   = "duplicate id"
)

// DecodeSingleRoom strictly reads one lossless single-room dungeon YAML (v5)
// document.
//
// # What it refuses
//
// Strictness is about the file, not just the decoded value. Unknown keys,
// empty input, a second YAML document, duplicate keys and scalar kinds that
// do not fit their field all fail with the offending thing named — an unknown
// key at its PATH and with the keys that shape does take (rpg-project#481, R2;
// unknown_key.go), the rest at the line — over the GAMEPLAY grammar: the root,
// `play`, `room` above the presentation, and `room.room` with every site key. A v3 document is COMPLETE there: every
// required field must be authored, because a key the decoder never saw would
// silently become the Go zero value. Missing play values, monster cells,
// declaration flags and footprint corners are each refused at the YAML path
// that is wrong.
//
// Explicit null is never a v3 value. Optional gameplay fields (partyStart, a
// monster's faction, a creature's orders) may be ABSENT, but an authored
// null is refused: absence means "not supplied", null means "supplied
// nothing", and silently reading both as zero would lose that distinction.
// Integer fields (the version fields and every cell q/r) must be authored as
// integer scalars, because yaml.v3 would otherwise truncate 0.5 into the int
// 0 without a word; string identifiers must be authored as text for the same
// reason.
//
// # What it validates
//
// play carries only its approved values. The floor is `room.room.regions`
// (rpg-project#725): each region has an id no other region has, a lighting
// intensity in [0, 1] and canonical row runs ([ExpandRows]); no cell is in two
// regions, and at least one cell is floor. A region may list no cells. There
// is no workspace and no bound on the canvas beyond the integer defenses in
// single_room_cells.go. Monster and party-start cells are required and
// integral, but whether they STAND is the compiler's question, not a
// floor-membership rule.
//
// propDeclarations must name live scene props; arrangementDeclarations are
// template declarations and may name IDs that were never instantiated.
// Declaration flags and footprints are validated identically for both.
// Monster refs are checked for grammar and the `monsters` type only — no
// rulebook definition is resolved (design C1). Root `templates` are checked
// the same way — their refs, scores and hit dice for shape, never for what
// they name (rpg-project#555). `monsterDeclarations` is required and
// may be empty; `partyStart` is optional while editing, so a draft without
// it is valid source, and no playable result is implied by any successful
// decode.
//
// # What it does NOT validate
//
// The presentation (`room.coordinateFrame`, `room.scene`).
// It is carried as the authored nodes it is, and only the values play
// depends on are read out of it — single_room_lowering.go names them, and the
// codec that owns the scene is the one that judges the rest
// (rpg-project#479, R3).
//
// The returned spec preserves exactly what was authored: no defaults, no
// repairs, no second scene shape. Every defect comes back as one
// [*ValidationError] listing each [FieldError] at its YAML path.
func DecodeSingleRoom(in SingleRoomDecodeInput) (*SingleRoomDecodeResult, error) {
	if len(bytes.TrimSpace(in.Source)) == 0 {
		return nil, singleRoomErrors("source: empty document")
	}
	dec := yaml.NewDecoder(bytes.NewReader(in.Source))
	dec.KnownFields(true)
	var spec SingleRoomSpec
	if err := dec.Decode(&spec); err != nil {
		// An unknown key comes back at its path and in this package's own
		// words, the same translation [Decode] runs — see unknown_key.go. The
		// two dialects share the shapes and they share the refusal
		// (rpg-project#481, R2).
		errs := decodeErrorsIn(err, in.Source, singleRoomCells{}.forms())
		// Typed decoding can fail before the normal shape walk (for example
		// an attempts list where a mapping belongs). Preserve its error and
		// also report source-shape defects at their authoring paths.
		var root yaml.Node
		if parseErr := yaml.Unmarshal(in.Source, &root); parseErr == nil {
			for _, shapeErr := range sourceShapeErrors(&root) {
				// A misspelled key already has its own decode refusal. Do not
				// add a second "required" error for its correctly spelled twin.
				if shapeErr.Message != errRequired {
					errs = append(errs, shapeErr)
				}
			}
			// AND THE VERSION, which the value walk would have named had the
			// typed decode got that far. A file of the retired shape fails
			// the typed decode on its first retired key, and the one sentence
			// that tells its author why must not be lost behind that.
			if v := childNode(resolveNode(documentRoot(&root)), "version"); v != nil && v.Tag == "!!int" {
				if n, convErr := strconv.Atoi(v.Value); convErr == nil {
					if defect := rootVersionDefect(n); defect != "" {
						errs = append(errs, FieldError{Path: "version", Message: defect})
					}
				}
			}
			sortFieldErrors(errs)
		}
		return nil, &ValidationError{Errors: errs}
	}
	var extra yaml.Node
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return nil, singleRoomErrors("source: more than one YAML document")
		}
		return nil, singleRoomErrors(err.Error())
	}
	var root yaml.Node
	if err := yaml.Unmarshal(in.Source, &root); err != nil {
		return nil, singleRoomErrors(err.Error())
	}
	// THE LINES AS AUTHORED (rpg-project#1025): validation expands every
	// `use:` entry in a copy of the carriers' lists, so the decoded spec
	// hands back each list as written.
	spec.tools = in.Tools
	spec.itemNames = in.ItemNames
	_, errs := validateSingleRoom(withOwnLines(&spec))
	errs = append(errs, sourceShapeErrors(&root)...)
	if len(errs) > 0 {
		sortFieldErrors(errs)
		return nil, &ValidationError{Errors: errs}
	}
	return &SingleRoomDecodeResult{Spec: &spec}, nil
}

func singleRoomErrors(msg string) error {
	return &ValidationError{Errors: []FieldError{{Message: msg}}}
}

// sortFieldErrors gives the error list one deterministic order regardless of
// map iteration, so the same file always reports the same list.
func sortFieldErrors(errs []FieldError) {
	sort.SliceStable(errs, func(i, j int) bool {
		if errs[i].Path != errs[j].Path {
			return errs[i].Path < errs[j].Path
		}
		return errs[i].Message < errs[j].Message
	})
}

// # Source shape validation
//
// yaml.v3 decodes a missing key into the Go zero value and truncates float
// scalars into Go ints without a word, so presence, null-ness and scalar
// kind are judged on the ORIGINAL nodes. The shape walk knows the v3 schema;
// the decoded-value walk below knows the semantics. Together they leave no
// silent default: every accepted field was authored, and every authored
// field has the type its Go field claims.

// errSink appends one defect at its YAML path.
type errSink func(path, message string)

func documentRoot(root *yaml.Node) *yaml.Node {
	if root == nil {
		return nil
	}
	if root.Kind == yaml.DocumentNode {
		if len(root.Content) == 0 {
			return nil
		}
		return root.Content[0]
	}
	return root
}

// childNode returns the value node for key in a mapping, or nil when absent.
// The struct decode honors YAML anchors, aliases and merge keys, so the node
// walk honors them too: an alias resolves to its anchor, and a `<<` merged
// mapping supplies the value only when the key is not authored here.
func childNode(m *yaml.Node, key string) *yaml.Node {
	if m == nil || m.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return resolveNode(m.Content[i+1])
		}
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Tag == mergeKeyTag {
			if found := mergedChild(m.Content[i+1], key, 0); found != nil {
				return found
			}
		}
	}
	return nil
}

const (
	mergeKeyTag = "!!merge"
	// maxNodeHops bounds alias and merge chasing. Struct decode refuses an
	// alias that contains itself, so this cap only keeps the walk from
	// hanging on a file decode should have refused.
	maxNodeHops = 16
)

// resolveNode follows an alias to the node the author anchored.
func resolveNode(n *yaml.Node) *yaml.Node {
	for i := 0; n != nil && n.Kind == yaml.AliasNode && n.Alias != nil && i < maxNodeHops; i++ {
		n = n.Alias
	}
	if n != nil && n.Kind == yaml.AliasNode {
		return nil
	}
	return n
}

// mergedChild looks key up inside a `<<` merge source: a mapping or a
// sequence of mappings, each of which may itself merge further maps.
func mergedChild(n *yaml.Node, key string, depth int) *yaml.Node {
	if depth > maxNodeHops {
		return nil
	}
	n = resolveNode(n)
	if n == nil {
		return nil
	}
	switch n.Kind {
	case yaml.MappingNode:
		for i := 0; i+1 < len(n.Content); i += 2 {
			if n.Content[i].Value == key && n.Content[i].Tag != mergeKeyTag {
				return resolveNode(n.Content[i+1])
			}
		}
		for i := 0; i+1 < len(n.Content); i += 2 {
			if n.Content[i].Tag == mergeKeyTag {
				if found := mergedChild(n.Content[i+1], key, depth+1); found != nil {
					return found
				}
			}
		}
	case yaml.SequenceNode:
		for _, item := range n.Content {
			if found := mergedChild(item, key, depth+1); found != nil {
				return found
			}
		}
	}
	return nil
}

func isNull(n *yaml.Node) bool { return n != nil && n.Tag == "!!null" }

// requiredNode reports a missing key, or an authored null under a required
// key, and returns the value node when usable.
func requiredNode(m *yaml.Node, key, p string, add errSink) *yaml.Node {
	n := childNode(m, key)
	if n == nil {
		add(fieldPath(p, key), errRequired)
		return nil
	}
	if isNull(n) {
		add(fieldPath(p, key), errNotNull)
		return nil
	}
	return n
}

// optionalNode permits absence but refuses an authored null under an
// optional key: leaving heightScale out means normal height, writing null
// means the author deleted a number, and that is not the same event.
func optionalNode(m *yaml.Node, key, p string, add errSink) *yaml.Node {
	n := childNode(m, key)
	if n == nil {
		return nil
	}
	if isNull(n) {
		add(fieldPath(p, key), errNotNull)
		return nil
	}
	return n
}

func requireString(m *yaml.Node, key, p string, add errSink) *yaml.Node {
	n := requiredNode(m, key, p, add)
	if n != nil && n.Tag != "!!str" {
		add(fieldPath(p, key), errNotAString)
		return nil
	}
	return n
}

// requireInteger demands an integer SCALAR: `2.0` and `0.5` are !!float
// scalars that yaml.v3 would silently truncate into the Go int 2 or 0.
func requireInteger(m *yaml.Node, key, p string, add errSink) *yaml.Node {
	n := requiredNode(m, key, p, add)
	if n != nil && n.Tag != "!!int" {
		add(fieldPath(p, key), errNotAnInteger)
		return nil
	}
	return n
}

func requireBoolean(m *yaml.Node, key, p string, add errSink) *yaml.Node {
	n := requiredNode(m, key, p, add)
	if n != nil && n.Tag != "!!bool" {
		add(fieldPath(p, key), errNotABool)
		return nil
	}
	return n
}

// requireNumber accepts any non-null scalar: yaml.v3 already refuses text
// that is not numeric, and .nan/.inf are refused by the finite check on the
// decoded value.
func requireNumber(m *yaml.Node, key, p string, add errSink) *yaml.Node {
	return requiredNode(m, key, p, add)
}

func requireMapping(m *yaml.Node, key, p string, add errSink) *yaml.Node {
	n := requiredNode(m, key, p, add)
	if n != nil && n.Kind != yaml.MappingNode {
		add(fieldPath(p, key), errNotAMapping)
		return nil
	}
	return n
}

func requireSequence(m *yaml.Node, key, p string, add errSink) *yaml.Node {
	n := requiredNode(m, key, p, add)
	if n != nil && n.Kind != yaml.SequenceNode {
		add(fieldPath(p, key), errNotAList)
		return nil
	}
	return n
}

func fieldPath(p, key string) string {
	if p == "" {
		return key
	}
	return p + "." + key
}

// sourceShapeErrors reads the whole v3 document node by node and reports
// every required key that is absent, every authored null, and every scalar
// whose kind does not match its field.
func sourceShapeErrors(root *yaml.Node) []FieldError {
	var e []FieldError
	add := func(p, m string) { e = append(e, FieldError{Path: p, Message: m}) }
	doc := resolveNode(documentRoot(root))
	if doc == nil || doc.Kind != yaml.MappingNode {
		add("", "the single room source must be a mapping")
		return e
	}
	requireInteger(doc, "version", "", add)
	requireString(doc, "key", "", add)
	if play := requireMapping(doc, "play", "", add); play != nil {
		requireString(play, "void", "play", add)
		requireString(play, "lighting", "play", add)
		requireString(play, "standing", "play", add)
	}
	// THE SITE SCOPE IS WALKED BEFORE THE ROOM, so a typo in a faction is
	// reported as the typo it is rather than as a room problem — the order
	// the web's own decoder keeps (singleRoomDungeon.ts).
	siteScopeShape(doc, add)
	// THE STAT BLOCKS BEFORE THE ROOM, for the same reason: a placement's
	// ref names one of these, so a typo in a template is reported as the
	// typo it is rather than as a placement problem (rpg-project#555).
	templatesShape(doc, add)
	// THE RECORDS BEFORE THE ROOM, for [siteScopeShape]'s reason one key
	// over: a `holds:` inside the room names one of these, so a typo in a
	// record is reported as the typo it is rather than as a holder problem.
	intelShape(doc, add)
	// AND THE SECRETS, before the room for [intelShape]'s reason one key
	// over: a record's `reveals` names one of these, so a typo in a
	// concealment is reported as the typo it is rather than as a record
	// problem (rpg-project#490).
	concealmentsShape(doc, add)
	// AND THE THREE KEYS THE RUN ITSELF IS MADE OF, still before the room:
	// a scenario binds the things the room places, so a typo in an exit is
	// reported as the typo it is rather than as a binding problem
	// (rpg-project#488, single_room_gameplay.go).
	runShape(doc, add)
	if room := requireMapping(doc, "room", "", add); room != nil {
		roomShape(room, add)
	}
	return e
}

// roomShape walks the room's GAMEPLAY keys. `coordinateFrame` and `scene`
// are deliberately absent from it: the presentation is content
// and this decoder reads only the values play depends on out of it, at
// single_room_lowering.go's own paths (rpg-project#479, R3).
func roomShape(room *yaml.Node, add errSink) {
	requireInteger(room, "version", "room", add)
	requireString(room, "id", "room", add)
	requireString(room, "name", "room", add)
	if gameplay := requireMapping(room, "room", "room", add); gameplay != nil {
		gameplayShape(gameplay, add)
	}
}

// entryShape requires a list entry to be a non-null mapping before its
// fields can be read.
func entryShape(n *yaml.Node, p string, add errSink) {
	n = resolveNode(n)
	if n == nil || isNull(n) {
		add(p, errNotNull)
		return
	}
	if n.Kind != yaml.MappingNode {
		add(p, errNotAMapping)
	}
}

// optionalReference permits absence but refuses an authored null or an
// authored empty string: a reference left out is absent, while "" is a name
// that names nothing.
func optionalReference(m *yaml.Node, key, p string, add errSink) {
	n := optionalNode(m, key, p, add)
	if n != nil && n.Kind == yaml.ScalarNode && n.Tag == "!!str" && n.Value == "" {
		add(fieldPath(p, key), "must not be empty")
	}
}

func gameplayShape(gp *yaml.Node, add errSink) {
	requireString(gp, "implicitRegionId", "room.room", add)
	regionsShape(gp, add)
	if decls := requireMapping(gp, "propDeclarations", "room.room", add); decls != nil {
		for i := 0; i+1 < len(decls.Content); i += 2 {
			declarationShape(decls.Content[i+1], "room.room.propDeclarations."+decls.Content[i].Value, add)
		}
	}
	if arrangements := requireMapping(gp, "arrangementDeclarations", "room.room", add); arrangements != nil {
		for i := 0; i+1 < len(arrangements.Content); i += 2 {
			arrangementShape(arrangements.Content[i+1],
				"room.room.arrangementDeclarations."+arrangements.Content[i].Value, add)
		}
	}
	if ps := optionalNode(gp, "partyStart", "room.room", add); ps != nil {
		cellShape(ps, "room.room.partyStart", add)
	}
	if monsters := requireSequence(gp, "monsterDeclarations", "room.room", add); monsters != nil {
		for i, m := range monsters.Content {
			monsterShape(m, fmt.Sprintf("room.room.monsterDeclarations[%d]", i), add)
		}
	}
	monsterBindingsShape(gp, add)
	doorBindingsShape(gp, add)
	propBindingsShape(gp, add)
	wallsShape(gp, add)
}

// cellShape reads an axial cell. Both coordinates are required, and the
// original scalars must be integers: yaml.v3 truncates 0.5 into the Go int
// 0, which would quietly move a monster to the origin.
// regionsShape walks `room.room.regions` (rpg-project#725): a list of
// mappings, each with a text id and name, a lighting mapping with its
// intensity, and a list of rows — each row an integer r and a non-empty list
// of [qStart, qEnd] integer pairs. Whether the rows are canonical and the
// values in range is [regionValues]' question, on the decoded value.
func regionsShape(gp *yaml.Node, add errSink) {
	regions := requireSequence(gp, "regions", "room.room", add)
	if regions == nil {
		return
	}
	for i, region := range regions.Content {
		p := fmt.Sprintf("room.room.regions[%d]", i)
		region = resolveNode(region)
		entryShape(region, p, add)
		if region == nil || region.Kind != yaml.MappingNode {
			continue
		}
		requireString(region, "id", p, add)
		requireString(region, "name", p, add)
		if lighting := requireMapping(region, "lighting", p, add); lighting != nil {
			requireNumber(lighting, "intensity", p+".lighting", add)
		}
		groundShape(region, p, add)
		rows := requireSequence(region, "cells", p, add)
		if rows == nil {
			continue
		}
		cellRowsShape(rows, p+".cells", add)
	}
}

// cellRowsShape is the shared row-run shape for region floor and ground paint.
func cellRowsShape(rows *yaml.Node, path string, add errSink) {
	for j, row := range rows.Content {
		rp := fmt.Sprintf("%s[%d]", path, j)
		row = resolveNode(row)
		entryShape(row, rp, add)
		if row == nil || row.Kind != yaml.MappingNode {
			continue
		}
		requireInteger(row, "r", rp, add)
		spans := requireSequence(row, "q", rp, add)
		if spans == nil {
			continue
		}
		for k, span := range spans.Content {
			if !integerPair(resolveNode(span)) {
				add(fmt.Sprintf("%s.q[%d]", rp, k), errNotAnIntegerPair)
			}
		}
	}
}

// errNotAnIntegerPair is the defect for a span that is not `[qStart, qEnd]`.
const errNotAnIntegerPair = "must be a pair of integers"

// integerPair reports whether n is a two-entry list of integer scalars.
func integerPair(n *yaml.Node) bool {
	if n == nil || n.Kind != yaml.SequenceNode || len(n.Content) != 2 {
		return false
	}
	for _, v := range n.Content {
		if v = resolveNode(v); v == nil || v.Tag != "!!int" {
			return false
		}
	}
	return true
}

func cellShape(c *yaml.Node, p string, add errSink) {
	c = resolveNode(c)
	if c == nil || isNull(c) {
		add(p, errNotNull)
		return
	}
	if c.Kind != yaml.MappingNode {
		add(p, errNotAMapping)
		return
	}
	requireInteger(c, "q", p, add)
	requireInteger(c, "r", p, add)
}

func monsterShape(m *yaml.Node, p string, add errSink) {
	m = resolveNode(m)
	entryShape(m, p, add)
	if m == nil || m.Kind != yaml.MappingNode {
		return
	}
	requireString(m, "id", p, add)
	requireString(m, "ref", p, add)
	readMaterialChannels(m, p, add)
	if appearance := optionalNode(m, "appearanceRef", p, add); appearance != nil {
		if appearance.Tag != "!!str" {
			add(p+".appearanceRef", errNotAString)
		} else if appearance.Value == "" {
			add(p+".appearanceRef", errRequired)
		}
	}
	if activity := optionalNode(m, "defaultActivityRef", p, add); activity != nil {
		if activity.Tag != "!!str" {
			add(p+".defaultActivityRef", errNotAString)
		} else if activity.Value == "" {
			add(p+".defaultActivityRef", errRequired)
		}
	}
	if sc := requireMapping(m, "startingCell", p, add); sc != nil {
		startingCellShape(sc, p+".startingCell", add)
	}
}

// startingCellShape reads a monster's start: a required location cell beside
// an optional facing. The location is a cell in the author's own frame; the
// facing is a word the value pass validates against the closed set, and this
// walk only pins its shape.
func startingCellShape(sc *yaml.Node, p string, add errSink) {
	if c := requiredNode(sc, "location", p, add); c != nil {
		cellShape(c, p+".location", add)
	}
	// Optional, and refused when authored null: an author deleting the word
	// wrote a different event than one who never wrote it. The word itself
	// is [monsterValues]'s to validate against the closed set.
	if f := optionalNode(sc, "facing", p, add); f != nil && f.Tag != "!!str" {
		add(fieldPath(p, "facing"), errNotAString)
	}
}

// declarationShape is the shared shape for prop and arrangement-template
// declarations: both flags and all four footprint scalars must be authored,
// because false and 0 are real gameplay values, not stand-ins for "never
// said".
func declarationShape(d *yaml.Node, p string, add errSink) {
	d = resolveNode(d)
	if d == nil || isNull(d) {
		add(p, errNotNull)
		return
	}
	if d.Kind != yaml.MappingNode {
		add(p, errNotAMapping)
		return
	}
	requireBoolean(d, "blocksMovement", p, add)
	requireBoolean(d, "blocksLineOfSight", p, add)
	if f := requireMapping(d, "footprint", p, add); f != nil {
		for _, k := range [...]string{"width", "depth", "offsetX", "offsetZ"} {
			requireNumber(f, k, p+".footprint", add)
		}
	}
}

// arrangementShape reads one arrangement-ID -> template-ID -> declaration
// map. Template IDs are NOT required to name live scene props.
func arrangementShape(v *yaml.Node, p string, add errSink) {
	v = resolveNode(v)
	if v == nil || isNull(v) {
		add(p, errNotNull)
		return
	}
	if v.Kind != yaml.MappingNode {
		add(p, errNotAMapping)
		return
	}
	for i := 0; i+1 < len(v.Content); i += 2 {
		declarationShape(v.Content[i+1], p+"."+v.Content[i].Value, add)
	}
}

// # Decoded-value validation
//
// The shape walk guarantees every GAMEPLAY field was authored with the right
// kind. This walk asks whether the authored values are legal: approved
// enums, finite bounded footprints, declaration owners that exist, and the
// handful of presentation values play reads (single_room_lowering.go).

// acceptedRootVersions are the ROOT document versions this decoder speaks.
//
// A version is a statement about what a file MAY CONTAIN. 4 was the seam the
// authored doors, the site scope and the walls landed inside; 5 is the shape
// in which the floor is the union of authored regions (rpg-project#725).
//
// Only the ROOT version describes the site document. The embedded room draft
// is its own separately-versioned artifact, so its version stays 3.
var acceptedRootVersions = [...]int{5}

// VERSION 5: REGIONS ARE THE FLOOR (rpg-project#725, design R6). The walkable
// list and the workspace are gone and `room.room.regions` carries the floor,
// so a 3 or a 4 is a file of the retired shape. It is refused by name rather
// than read, and there is no dual-dialect period: the shipped content
// was converted once.
const retiredRootVersions = "versions 3 and 4 are retired; regions are the floor (rpg-project#725)"

// rootVersionDefect is the refusal for a root version this decoder does not
// speak, or "" for the one it does.
func rootVersionDefect(v int) string {
	switch {
	case slices.Contains(acceptedRootVersions[:], v):
		return ""
	case v == 3 || v == 4:
		return retiredRootVersions
	default:
		return fmt.Sprintf("unsupported version %d (want 5)", v)
	}
}

// validateSingleRoom judges one decoded document, and hands back the
// lowering of its presentation beside the defects — one walk, so the values
// the compile carries out are exactly the ones validation looked at.
func validateSingleRoom(s *SingleRoomSpec) (roomRead, []FieldError) {
	var e []FieldError
	add := func(p, m string) { e = append(e, FieldError{Path: p, Message: m}) }
	if defect := rootVersionDefect(s.Version); defect != "" {
		add("version", defect)
	}
	if s.Key == "" {
		add("key", errRequired)
	}
	playValues(s.Play, add)
	if s.Room.Version != 3 {
		add("room.version", fmt.Sprintf("unsupported version %d (want 3)", s.Room.Version))
	}
	if s.Room.ID == "" {
		add("room.id", errRequired)
	}
	if s.Room.Name == "" {
		add("room.name", errRequired)
	}
	// THE LOWERING (single_room_lowering.go): the values play reads out of the
	// authored presentation, and every one it needed and could not read,
	// named at its own source path. Nothing else about the scene is judged.
	read, defects := readRoom(&s.Room)
	e = append(e, defects...)
	gameplayValues(&s.Room.Gameplay, read, add)
	// THE STAT BLOCKS, judged for shape only (rpg-project#555, design law
	// C1) — beside the monsters whose refs may name them, and asking nothing
	// of the room: a template is a root declaration that stands nowhere.
	templateValues(s.Templates, add)
	// THE WALLS LAST, and judged against the scene item universe the lowering
	// read: a wall or opening id that is also a scene item id is a collision
	// the web refuses too, and the root version is asked before the geometry
	// so one wrong version is one sentence (single_room_walls.go).
	wallValues(&s.Room.Gameplay, s.Version, read, add)
	// THE SITE SCOPE AND THE ORDERS LAST, and judged by the one gameplay
	// grammar (grammar.go, see single_room_site.go for this dialect's half of
	// the call): every refusal about a faction, a disposition, a membership or
	// an orders block is the one an author already gets from the other
	// dialect, at this dialect's paths.
	// THE BUNDLES BEFORE THE GRAMMAR (rpg-project#670): every `use:` row is
	// resolved into its group's rows here, so the grammar below judges the
	// rows a creature will roll, and the compile that follows reads them.
	// THE CONVERSATIONS BEFORE THE BUNDLES (rpg-project#1025): every `use:`
	// entry in an `options:` list is replaced by its conversation's lines,
	// and every refusal after it is said at the line's own path, once
	// ([lineRewrite.say]).
	// Every refusal from here on is held and said through the rewrite.
	rw := resolveConversations(s, add)
	var held []FieldError
	hold := func(p, m string) { held = append(held, FieldError{Path: p, Message: m}) }
	// EVERY STATUS THE SITE NAMES, gathered as the judges read it and said
	// at the author's path as a refusal is (statuses.go).
	var naming [][2]string
	s.named = func(at, id string) { naming = append(naming, [2]string{at, id}) }
	resolveBundles(s, hold)
	siteGrammar(s, hold)
	s.named = nil
	rw.say(add, held)
	named := statusNamer{}
	for _, n := range naming {
		named.name(rw.authored(n[0]), n[1])
	}
	read.Statuses = named.named()

	return read, e
}

func playValues(play SingleRoomPlay, add errSink) {
	if play.Void != transparentVoid {
		add("play.void", "must be transparent")
	}
	if play.Lighting != brightLighting {
		add("play.lighting", "must be bright")
	}
	if play.Standing != centreCoverStanding {
		add("play.standing", "must be centre-covered")
	}
}

func gameplayValues(gp *RoomGameplaySource, read roomRead, add errSink) {
	if gp.ImplicitRegionID == "" {
		add("room.room.implicitRegionId", errRequired)
	}
	regionValues(gp.Regions, add)
	groundValues(gp.Regions, add)
	propDeclarationValues(gp.PropDeclarations, read.ItemIDs, add)
	arrangementDeclarationValues(gp.ArrangementDeclarations, add)
	monsterValues(gp.MonsterDeclarations, add)
}

func propDeclarationValues(decls map[string]RoomPropDeclaration, itemIDs map[string]bool, add errSink) {
	for id, d := range decls {
		p := "room.room.propDeclarations." + id
		if !itemIDs[id] {
			add(p, errLiveSceneProp)
		}
		footprintValue(d.Footprint, p+".footprint", add)
	}
}

// arrangementDeclarationValues validates template declarations with the same
// footprint rules, without requiring any live owner: template IDs are
// copies, not requirements that unused templates become live actors.
func arrangementDeclarationValues(decls map[string]map[string]RoomPropDeclaration, add errSink) {
	for arr, templates := range decls {
		for tpl, d := range templates {
			footprintValue(d.Footprint,
				"room.room.arrangementDeclarations."+arr+"."+tpl+".footprint", add)
		}
	}
}

// footprintValue bounds a declaration's local rectangle: the editor allows
// sides from 0.1 to 12 scene units and offsets within ±12 of the owner, so
// free negative/fractional poses stay free while nonsense stays refused.
func footprintValue(f RoomFootprint, p string, add errSink) {
	boundFootprint(f.Width, 0.1, 12, p+".width", add)
	boundFootprint(f.Depth, 0.1, 12, p+".depth", add)
	boundFootprint(f.OffsetX, -12, 12, p+".offsetX", add)
	boundFootprint(f.OffsetZ, -12, 12, p+".offsetZ", add)
}

// boundFootprint is footprintValue's one bound check — the decoded-value
// half the scene validator owns for the scene, kept local for the gameplay
// declarations that are not scene content.
func boundFootprint(v, lo, hi float64, p string, add errSink) {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		add(p, "must be finite")
		return
	}
	if v < lo || v > hi {
		add(p, fmt.Sprintf("must be between %g and %g", lo, hi))
	}
}

func monsterValues(monsters []RoomMonsterSource, add errSink) {
	seen := make(map[string]bool, len(monsters))
	for i, m := range monsters {
		p := fmt.Sprintf("room.room.monsterDeclarations[%d]", i)
		if m.ID == "" {
			add(p+".id", errRequired)
		}
		if m.ID != "" && seen[m.ID] {
			add(p+".id", errDuplicateID)
		}
		seen[m.ID] = true
		parsed, err := core.ParseString(m.Ref)
		if err != nil {
			add(p+".ref", "invalid ref: "+err.Error())
		} else if parsed.Type != monstersRefType {
			add(p+".ref", "must reference monsters")
		}
		if m.AppearanceRef != "" {
			if _, err := core.ParseString(m.AppearanceRef); err != nil {
				add(p+".appearanceRef", "invalid ref: "+err.Error())
			}
		}
		if m.DefaultActivityRef != "" {
			if _, err := core.ParseString(m.DefaultActivityRef); err != nil {
				add(p+".defaultActivityRef", "invalid ref: "+err.Error())
			}
		}
		materialChannelValues(m.MaterialChannels, p+".materialChannels", add)
		// The facing word, when authored, is one of the eight true-compass
		// names — the same [facings] set the prop path speaks — refused here,
		// by the author's path, before the compile lowers it to a bearing
		// (facing.go).
		if m.StartingCell.Facing != "" && !facings[m.StartingCell.Facing] {
			add(p+".startingCell.facing", fmt.Sprintf("%q is not a compass direction: a facing is one of n|ne|e|se|s|sw|w|nw", m.StartingCell.Facing))
		}
	}
}

// # Templates (rpg-project#555)
//
// A template is a stat block an author wrote at the root, named by a
// placement as `dnd5e:monsters:<id>`. Everything below is SHAPE: whether a
// string is a ref of the right type, whether a number is one a block can
// hold. Nothing here asks what a ref resolves to — not the base, not the
// armor, not a weapon, and not whether a template id also names a rulebook
// monster (design law C1). Those refusals are the rulebook's, one layer up.

// templatesShape walks the authored nodes of every template for the things
// the typed decode would lose without a word: an authored null, a score
// written `12.5` that yaml.v3 truncates to 12, a hit-dice string written as
// a bare number, a list written as a scalar.
func templatesShape(doc *yaml.Node, add errSink) {
	templates := optionalNode(doc, "templates", "", add)
	if templates == nil {
		return
	}
	if templates.Kind != yaml.MappingNode {
		add("templates", errNotAMapping)
		return
	}
	for i := 0; i+1 < len(templates.Content); i += 2 {
		p := "templates." + templates.Content[i].Value
		t := resolveNode(templates.Content[i+1])
		if t == nil || isNull(t) {
			add(p, errNotNull)
			continue
		}
		if t.Kind != yaml.MappingNode {
			add(p, errNotAMapping)
			continue
		}
		// AN EMPTY BASE IS NO BASE. [requiredNode] refuses an absent or null
		// key; `base: ""` is a text scalar that names nothing, and it is the
		// same defect, so it gets the same sentence at the same path.
		if base := requireString(t, "base", p, add); base != nil && base.Value == "" {
			add(fieldPath(p, "base"), errRequired)
		}
		for _, key := range [...]string{"name", "hitDice", "armor"} {
			if n := optionalNode(t, key, p, add); n != nil && n.Tag != "!!str" {
				add(fieldPath(p, key), errNotAString)
			}
		}
		for _, key := range [...]string{"proficiency", "experience"} {
			if n := optionalNode(t, key, p, add); n != nil && n.Tag != "!!int" {
				add(fieldPath(p, key), errNotAnInteger)
			}
		}
		if abilities := optionalNode(t, "abilities", p, add); abilities != nil {
			abilitiesShape(abilities, p+".abilities", add)
		}
		for _, key := range [...]string{"skills", "weapons", "addWeapons", "removeWeapons"} {
			if list := optionalNode(t, key, p, add); list != nil {
				stringListShape(list, fieldPath(p, key), add)
			}
		}
		if lets := optionalNode(t, "lets", p, add); lets != nil {
			templateLetsShape(lets, fieldPath(p, "lets"), add)
		}
	}
}

// templateLetsShape judges the SHAPE of a stat block's `lets` and nothing
// inside the words (rpg-project#1131): a non-empty list of mappings, each with
// `use` as non-empty text. Whether the use names an ability, what `with` takes
// and what `uses` means are the rules' to judge, as a custom item's are.
func templateLetsShape(n *yaml.Node, p string, add errSink) {
	n = resolveNode(n)
	if n == nil || n.Kind != yaml.SequenceNode {
		add(p, errNotAList+": what the creature can use, one entry each")
		return
	}
	if len(n.Content) == 0 {
		add(p, "lets is empty: leave `lets` out for a creature that has none")
		return
	}
	for j, entry := range n.Content {
		at := fmt.Sprintf("%s[%d]", p, j)
		entry = resolveNode(entry)
		if entry == nil || entry.Kind != yaml.MappingNode {
			add(at, errNotAMapping+": an entry is written with use, and optionally with and uses")
			continue
		}
		use := childNode(entry, "use")
		if use == nil || isNull(use) || use.Tag != "!!str" || strings.TrimSpace(use.Value) == "" {
			add(at+".use", "a lets entry needs use as non-empty text: the word of what the creature can use")
		}
	}
}

// abilitiesShape requires a mapping of integer scalars. Which keys are
// abilities, and which values are scores, is [templateValues]' to judge.
func abilitiesShape(n *yaml.Node, p string, add errSink) {
	if n.Kind != yaml.MappingNode {
		add(p, errNotAMapping)
		return
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		at := p + "." + n.Content[i].Value
		v := resolveNode(n.Content[i+1])
		switch {
		case v == nil || isNull(v):
			add(at, errNotNull)
		case v.Tag != "!!int":
			add(at, errNotAnInteger)
		}
	}
}

// stringListShape requires a list of text scalars.
func stringListShape(n *yaml.Node, p string, add errSink) {
	if n.Kind != yaml.SequenceNode {
		add(p, errNotAList)
		return
	}
	for j, item := range n.Content {
		at := fmt.Sprintf("%s[%d]", p, j)
		item = resolveNode(item)
		switch {
		case item == nil || isNull(item):
			add(at, errNotNull)
		case item.Tag != "!!str":
			add(at, errNotAString)
		}
	}
}

// The template vocabulary this package can check without the rulebook.
const (
	minAbilityScore = 1
	maxAbilityScore = 30

	errTemplateFromTemplate = "templates derive from the rulebook, not from each other"
	errNegative             = "must not be negative"
)

// abilityKeys are the six short names a template's `abilities` is keyed by.
// Written out rather than imported: the rulebook's abilities package is
// content, and this package does not import content for a string check.
var abilityKeys = map[string]bool{"str": true, "dex": true, "con": true, "int": true, "wis": true, "cha": true}

var (
	// hitDicePattern is NdM. Both counts are checked to be at least 1 after
	// the match, because `0d8` is the right shape and no dice at all.
	hitDicePattern = regexp.MustCompile(`^([0-9]+)d([0-9]+)$`)
	// skillIDPattern is a lowercase id, words joined by dashes — the
	// spelling the rulebook's skills are written in (`sleight-of-hand`).
	skillIDPattern = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)
)

// templateValues judges every declared template's shape, in sorted id
// order so the same file always reports the same list.
func templateValues(templates map[string]TemplateSpec, add errSink) {
	ids := make([]string, 0, len(templates))
	for id := range templates {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		t := templates[id]
		p := "templates." + id
		templateIDValue(id, p, add)
		templateBaseValue(t.Base, templates, p+".base", add)
		for _, k := range slices.Sorted(maps.Keys(t.Abilities)) {
			at := p + ".abilities." + k
			if !abilityKeys[k] {
				add(at, fmt.Sprintf("%q is not an ability: an ability is one of str|dex|con|int|wis|cha", k))
				continue
			}
			if v := t.Abilities[k]; v < minAbilityScore || v > maxAbilityScore {
				add(at, fmt.Sprintf("must be between %d and %d", minAbilityScore, maxAbilityScore))
			}
		}
		if t.HitDice != "" && !validHitDice(t.HitDice) {
			add(p+".hitDice", fmt.Sprintf("%q is not hit dice: hit dice are written NdM with N and M at least 1, like 2d8", t.HitDice))
		}
		if t.Armor != "" {
			templateArmorValue(t.Armor, p+".armor", add)
		}
		// A BONUS AND AN AWARD ARE NEVER NEGATIVE, for the reason a score of
		// 0 is refused: no block has one. Refused here, at the author's path,
		// rather than at assembly where the path is gone.
		if t.Proficiency < 0 {
			add(p+".proficiency", errNegative)
		}
		if t.Experience < 0 {
			add(p+".experience", errNegative)
		}
		for j, skill := range t.Skills {
			if !skillIDPattern.MatchString(skill) {
				add(fmt.Sprintf("%s.skills[%d]", p, j),
					fmt.Sprintf("%q is not a skill id: a skill is named in lowercase, like perception or sleight-of-hand", skill))
			}
		}
		// NOTHING IN A `lets` ENTRY IS A VALUE THAT CANNOT BE WRITTEN, the rule a
		// custom item has; the words themselves are the rules' to judge.
		for j, entry := range t.Lets {
			if where, value, bad := unwritable(entry, ""); bad {
				add(fmt.Sprintf("%s.lets[%d]", p, j), fmt.Sprintf("the value %s at %s cannot be written: "+
					"a lets entry holds only text, whole numbers, yes/no, and lists and maps of those", value, where))
			}
		}
		// THE WEAPONS ARE A BINDING'S WEAPONS, judged by the one function that
		// judges those, so an author reads the same sentence at either path.
		g := &grammar{add: add}
		g.placeWeapons(p, t.Weapons)
		g.placeWeaponList(p, "addWeapons", t.AddWeapons)
		g.placeWeaponList(p, "removeWeapons", t.RemoveWeapons)
	}
}

// templateIDValue refuses an id a placement could not name: a template is
// placed as `dnd5e:monsters:<id>`, so its id must be one well-formed ref
// segment.
func templateIDValue(id, p string, add errSink) {
	if id == "" {
		add("templates", "a template has no id")
		return
	}
	if _, err := core.ParseString(moduleDND5e + ":" + typeMonsters + ":" + id); err != nil || strings.Contains(id, ":") {
		add(p, fmt.Sprintf("%q is not a template id: a template is placed as %s:%s:<id>, so its id is one ref segment",
			id, moduleDND5e, typeMonsters))
	}
}

// templateBaseValue requires the base to be a monster ref, and refuses one
// that names a template this file declares: a chain of templates would be a
// second inheritance system, and the rulebook's block is the only base.
// Whether the named monster EXISTS is not asked here (design law C1).
func templateBaseValue(base string, templates map[string]TemplateSpec, p string, add errSink) {
	if base == "" {
		// The shape walk already said `is required` at this path, for an
		// absent, null or empty base alike ([templatesShape]).
		return
	}
	parsed, err := core.ParseString(base)
	if err != nil {
		add(p, "invalid ref: "+err.Error())
		return
	}
	if parsed.Module != moduleDND5e || parsed.Type != typeMonsters {
		add(p, fmt.Sprintf("must reference monsters: a template's base is %s:%s:<id>", moduleDND5e, typeMonsters))
		return
	}
	if _, declared := templates[parsed.ID]; declared {
		add(p, fmt.Sprintf("%q is a template this file declares: %s", base, errTemplateFromTemplate))
	}
}

// templateArmorValue requires a well-formed `dnd5e:armor:<id>`.
func templateArmorValue(armor, p string, add errSink) {
	parsed, err := core.ParseString(armor)
	if err != nil {
		add(p, fmt.Sprintf("%q is not a ref: %v", armor, err))
		return
	}
	if parsed.Module != moduleDND5e || parsed.Type != typeArmor {
		add(p, fmt.Sprintf("%q is not armor: a template's armor is named as %s:%s:<id>", armor, moduleDND5e, typeArmor))
	}
}

// validHitDice reports whether s is NdM with N and M at least 1. A count
// too large for an int is refused rather than wrapped.
func validHitDice(s string) bool {
	m := hitDicePattern.FindStringSubmatch(s)
	if m == nil {
		return false
	}
	n, errN := strconv.Atoi(m[1])
	d, errD := strconv.Atoi(m[2])
	return errN == nil && errD == nil && n >= 1 && d >= 1
}
