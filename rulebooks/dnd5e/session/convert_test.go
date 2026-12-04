// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mind/perception"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// ConvertTestSuite guards the converter layer against the one failure it is
// actually prone to.
//
// Encapsulation costs a translation layer: every value the composition returns
// is rewritten into a type this package owns, so hosts never recompile when an
// inner module changes. That trade is worth making, but a hand-written
// converter does not fail loudly. It fails by silently dropping a field when an
// inner type grows a new one — the projection still compiles, still returns
// something shaped correctly, and quietly omits data the host needed. Nothing
// downstream notices, because nothing downstream knows the field ever existed.
//
// So the completeness check is structural rather than per-field: for each
// projected pair, every field on the inner type must have a counterpart on the
// outer one, or be listed below with a reason. When the composition adds a
// field, this test fails and forces the decision — carry it, or justify
// dropping it — at the moment it is cheap.
type ConvertTestSuite struct {
	suite.Suite
}

// projectedPairs is every inner type this package translates, paired with the
// type it becomes.
var projectedPairs = []struct {
	name  string
	inner any
	outer any
}{
	{"Atlas", encounter.Atlas{}, session.Atlas{}},
	// A region crosses as a region (rpg-project#256). It used to be folded
	// into the flat map, because a room was a frame — an anchor and a span
	// — and the one-map seam exists to hide frames. A region is a NAMED SET
	// OF CELLS in the map's own frame, plus the facts true of that area;
	// there is nothing in it to hide and a lighting level a client must not
	// have to re-derive by experiment.
	{"AtlasRegion", encounter.AtlasRegion{}, session.AtlasRegion{}},
	{"AtlasProp", encounter.AtlasProp{}, session.AtlasProp{}},
	// A placed footprint crosses as a placed footprint (rpg-api-protos#351).
	// It used to be listed as an omission — "engine-only placement geometry"
	// — which was true only while movement and sight were the only questions
	// anyone asked of a rectangle. A client now draws one, and has to know
	// whether the thing is on the floor at all and whether it can be picked
	// up, so the list crosses and this pair audits it.
	//
	// Placement matches BY NAME and not by type: the inner geometry is
	// spatial's nested footprint-with-a-box-pointer and the outer is this
	// package's flat four numbers, which is exactly the S2 translation this
	// audit assumes everywhere. convert_internal_test.go is the value half.
	{"AtlasPlacedProp", encounter.AtlasPlacedProp{}, session.AtlasPlacedProp{}},
	{"AtlasBoundary", encounter.AtlasBoundary{}, session.AtlasBoundary{}},
	{"AtlasDoorway", encounter.AtlasDoorway{}, session.AtlasDoorway{}},
	// THE STRUCTURAL LAYOUT (rpg-project#169). Wall, opening and door are
	// audited as their own pairs, not only as fields of Atlas, because the
	// completeness check does not descend into element types: a field carried
	// on the outer list proves nothing about the row inside it. The framing
	// types differ only in how a point is spelled (spatial.Point vs the local
	// FootprintPoint), which is the S2 rewrite this audit assumes everywhere;
	// convert_internal_test.go is the value half.
	{"AtlasStructuralWall", encounter.AtlasStructuralWall{}, session.AtlasStructuralWall{}},
	{"AtlasStructuralOpening", encounter.AtlasStructuralOpening{}, session.AtlasStructuralOpening{}},
	{"AtlasStructuralDoor", encounter.AtlasStructuralDoor{}, session.AtlasStructuralDoor{}},
	{"Status", encounter.Status{}, session.Status{}},
	{"Outcome", encounter.Outcome{}, session.Outcome{}},
	{"Member", encounter.Member{}, session.Member{}},
	{"MemberOutcome", encounter.MemberOutcome{}, session.MemberOutcome{}},
	{"Sighting", perception.Holding{}, session.Sighting{}},
	// THE DRIVER-FACING TWINS, audited for the same reason the client-facing
	// ones are, and added the moment the composition grew four fields for a
	// mind to read (rpg-toolkit#1725): a hand-written projection drops a new
	// field silently, and the one consumer that would notice — a monster
	// deciding its own turn — reports it by standing still rather than by
	// failing. session.Holding is a SECOND twin of perception.Holding beside
	// Sighting, answering a driver's question rather than a client's; see its
	// own doc for why the two are not folded.
	{"MonsterView", encounter.MonsterView{}, session.MonsterView{}},
	{"SeenMember", encounter.SeenMember{}, session.SeenMember{}},
	{"RememberedMember", encounter.RememberedMember{}, session.RememberedMember{}},
	{"ActionView", encounter.ActionView{}, session.ActionView{}},
	{"TurnBudget", encounter.TurnBudget{}, session.TurnBudget{}},
	{"Holding", perception.Holding{}, session.Holding{}},
}

// renamed lists inner fields carried across under a DIFFERENT name, each with
// the reason the name had to change. The audit below matches fields by name,
// so without this a rename is indistinguishable from a drop — and a rename
// that is recorded as an omission is a decision hiding behind the wrong label.
//
// The frame crosses as a render word (rpg-toolkit#1140). The composition
// keeps Orientation as the frame an author typed offset cells in; this seam
// sends the CELLS, already converted, so a client never needs that frame. What
// a client DOES need — and found out by drawing the reference tomb as a
// diagonal staircase — is which way to lay the hexes out, because the same
// axial set draws as two different pictures. Same two values, different
// question, and the staircase happened precisely because the two questions
// shared a word. So the field is named for what a client does with it.
var renamed = map[string]struct{ outer, reason string }{
	"encounter.Atlas.Orientation": {outer: "Layout",
		reason: "the frame an author typed in becomes the layout a client draws in — same " +
			"two values, a different question, and a different name so they cannot be confused"},
	// Confirmed is "when this payload was last landed, whether or not it
	// changed" (mind/perception's own doc) — exactly what Sighting.At has
	// always meant ("the clock reading when this knowledge was last
	// refreshed"), carried through under the name this seam already owed a
	// client before intel split one stamp into two (play/intel#1683).
	"perception.Holding.Confirmed": {outer: "At",
		reason: "same value, \"last refreshed\" — this seam's own name for what Confirmed means"},
}

// omitted lists inner fields deliberately not carried across, each with the
// reason. Anything absent from a projection and absent from here is a bug, not
// a decision.
var omitted = map[string]string{
	// Placement answers a cell, not a chamber (rpg-toolkit#1046). The region
	// is derivable: the Atlas now lists every region's cells
	// (rpg-project#256), so a client that wants the name of where somebody
	// stands looks the cell up once in construction data rather than being
	// told on every placement read.
	"encounter.Member.Region": "a region id; the seam reports the cell instead",
	// The side a member fights on (rpg-project#375) is carried on the
	// ROSTER row — PublicMember.Faction — the only per-member row on the
	// wire (rpg-api-protos PublicMemberInfo.faction), where a client groups
	// and colours by it. A placement answers a cell; who is on whose side is
	// the roster's question, asked once, not a fact every Join, Spawn and
	// Where has to repeat. The data is carried; this is a choice about WHICH
	// projection carries it.
	"encounter.Member.Faction":       "carried on the roster row, PublicMember.Faction; a placement answers a cell",
	"encounter.MemberOutcome.Region": "a region id; the composition's own bookkeeping — Position already names the cell on the map",

	// Table and Temper (rpg-project#465) are the placement's authored facts.
	// A roster listing answers "who is here, and where"; what a creature will
	// do is not part of that question.
	//
	// THE TABLE IS THE AUTHOR'S, NOT THE CLIENT'S. What the creature will do
	// and say is the setup, and projecting it onto a roster row would hand
	// every player the goblin's script before anybody spoke to it. What they
	// get is the `answered` beat after an entry fires.
	"encounter.Member.Table": "the author's script for what the creature does and says; a client " +
		"reads it as the `answered` beat AFTER an entry fires, never as a roster row it could read ahead",
	// Facing is testimony, never a roster read (rpg-project#582, sneaking
	// R13: forbids a live read of facing). A watcher learns which way a
	// member faces from its own sighting, as Seen.Facing; a roster row that
	// carried the live bearing would tell every reader the truth a sighting
	// is allowed to have wrong.
	"encounter.Member.Facing": "facing reaches a client only as testimony on Seen.Facing (sneaking R13 " +
		"forbids a live read); the roster row would disclose the live bearing no observer witnessed",
	"encounter.Member.Temper": "the loading on that script's die, omitted for Table's reason; which " +
		"temperament a faction's mix dealt reaches a client as the `tempered` beat",

	// The table's own three fields on the driver's view, omitted for the
	// reason [tableDriver] exists (rpg-project#465): the ONE driver that reads
	// them takes the composition's own view directly, because a pick's
	// arithmetic has nowhere to ride back on this package's TurnIntent. A host
	// driver is handed what it can act on, and a table is not one of those
	// things. TestTheTableDoesNotCrossToAHostsDriver pins it from the other
	// side.
	"encounter.MonsterView.Table":     "read by encounter.TableDriver on the composition's own view, never through this twin",
	"encounter.MonsterView.AllyDeeds": "encounter.TableDriver reads the ally-scoped testimony directly on the composition view; host drivers receive Holdings",
	"encounter.MonsterView.OwnDeeds":  "encounter.TableDriver reads self-scoped testimony directly on the composition view; host drivers receive Holdings",
	"encounter.MonsterView.Temper":    "Table's companion, omitted for Table's reason",
	"encounter.MonsterView.Statuses":  "read by encounter.TableDriver on the composition's own view (Facts.Statuses); a host driver's view does not carry it yet (rpg-project#1561)",
	// The table key a machine's state picks (rpg-project#766 S4) chooses
	// which of the Table's rows a turn rolls, so it is omitted for Table's
	// reason: encounter.TableDriver reads it on the composition view.
	"encounter.MonsterView.Key": "the table key this turn rolls, picked by the creature's machine; " +
		"encounter.TableDriver reads it on the composition view, never through this twin",
	// Dwelling (rpg-project#624) is read by the table driver's patrol row and
	// nothing else, so it is omitted for Table's reason too.
	"encounter.MonsterView.Dwelling": "the patrol-waypoint wait the table driver's patrol row reads; " +
		"encounter.TableDriver reads it on the composition view, never through this twin",
	// Fields encounter added after session's last pin. Each is recorded, not
	// projected: projecting one is the session slice of the story that added
	// it. The four run inputs feed the table driver's `dash`, `threat` and
	// `enemy: walk | dash | far` words; the ending's Result is already told on
	// the `ended` beat as `outcome`.
	"encounter.MonsterView.SpeedFeet": "not projected here; owned by rpg-project#671 " +
		"(rpg-toolkit#2134, what a `dash` adds to a turn's movement)",
	"encounter.MonsterView.Clock": "not projected here; owned by rpg-project#671 " +
		"(rpg-toolkit#2134, whether a run still has its action to spend)",
	"encounter.MonsterView.Threats": "not projected here; owned by rpg-project#671 " +
		"(rpg-toolkit#2134, the strike zones a `threat` condition reads)",
	"encounter.RememberedMember.ReachTail": "not projected here; owned by rpg-project#671 " +
		"(rpg-toolkit#2134, the reach allowance `enemy: walk | dash | far` measure with)",
	"encounter.Outcome.Result": "not projected here; owned by rpg-project#716 " +
		"(rpg-toolkit#2155, the declared ending's success or failure, told on the `ended` beat as `outcome`)",
	"encounter.MonsterView.Deeds": "the deeds a `when` condition reads, decoded from Holdings — which " +
		"IS carried, so a host driver that wants them reads the same testimony the table does",
	// Hearing's two reads (rpg-project#569 R4–R6), omitted for Table's reason:
	// `heard`, `fact` and the `sound` selector are table words, and the one
	// driver that speaks them reads the composition's own view.
	"encounter.MonsterView.Sounds": "the sounds a `heard` condition and the `sound` selector read; " +
		"encounter.TableDriver reads them on the composition view, never through this twin",
	"encounter.MonsterView.Known": "the fact ids a `when: { fact }` condition reads; encounter.TableDriver " +
		"reads them on the composition view, never through this twin",

	// What a creature can use (rpg-project#1131, rpg-toolkit ADR-0051),
	// omitted for Table's reason: `activate` is a table word, and the one
	// driver that speaks it reads the composition's own view. A host's own
	// driver has no intent to activate with (this package's TurnIntent has
	// no fifth case); the day it does, this is projected with it.
	"encounter.MonsterView.Abilities": "the abilities an `activate` row reads; encounter.TableDriver " +
		"reads them on the composition view, never through this twin",

	// A creature's own hit points (rpg-project#1131), omitted for Table's
	// reason: `hit_points` is a `when` word, and the one driver that reads it
	// reads the composition's own view.
	"encounter.MonsterView.HitPoints": "the hit points a `hit_points` condition reads; encounter.TableDriver " +
		"reads them on the composition view, never through this twin",
	"encounter.MonsterView.MaxHitPoints": "the maximum a `hit_points` condition reads; encounter.TableDriver " +
		"reads it on the composition view, never through this twin",

	// BlocksMovement (rpg-toolkit#1434) is consulted by the canvas's own
	// occupancy check at Join/Step time — it decides whether an arrival is
	// refused, not something a roster listing reports back afterward. The
	// one caller who sets it (PlaceNPC, from npc.Data.MovementPolicy)
	// already knows the value it gave; nothing yet reads it back off a
	// placed member the way MonsterView reads SpeedFeet/Actions for a
	// TurnDriver. Add a projection when a real reader needs one, rather
	// than widening this wire type on spec.
	"encounter.Member.BlocksMovement": "an occupancy fact consulted at placement time; no roster-listing consumer reads it back yet",

	// Observed is when a holding's payload was FIRST perceived — the other
	// half of intel's Observed/Confirmed split (play/intel#1683). Nothing at
	// this seam has asked "how long has this been true" yet; At already
	// carries the one timestamp a client needs to know a sighting is fresh
	// (Confirmed, above). Surfacing Observed too is exactly the "last seen
	// N ago" feature rpg-toolkit#1702 named out of scope: add it when a
	// caller actually asks, not on spec.

	"perception.Holding.Observed": "first-observed timestamp; no caller asks how old a memory is yet (rpg-toolkit#1702's own out-of-scope note)",

	// The doorway frame's two fields (encounter v0.211.0, rpg-toolkit#2412),
	// listed here only because this session moved to a later encounter
	// before their projection landed. NOT A DECISION TO DROP THEM: they are
	// carried by rpg-toolkit#2413, which removes these two lines when it
	// lands.
	"encounter.AtlasStructuralOpening.FrameSpan":      "not projected yet; carried by rpg-toolkit#2413",
	"encounter.AtlasStructuralDoor.FramePresentation": "not projected yet; carried by rpg-toolkit#2413",

	// CurrentVia is every channel delivering the subject right now. It is
	// not carried verbatim — sightingStatus (convert.go) fans it out into
	// Sighting's own Status/CurrentVia pair, kept for wire compatibility
	// with hosts that already compare against intel's "current"/"held"
	// words. Until mind/perception v0.2.0 this was a Current bool and
	// sightingStatus had to RECONSTRUCT the channel list from it; now the
	// list is copied, which is why the seam can no longer emit a channel
	// that is not actually sustaining anything.
	// A holding's topic (mind/perception v0.4.0, rpg-project#928). Every
	// holding a projection is built from comes from a sight read, and sight
	// reads only the default topic, so the field is always empty here: a
	// recognition (a named topic) never reaches a sighting or a holding row.
	"perception.Holding.Topic": "always the default topic: sight reads only the default topic, so a named " +
		"topic such as a recognition never reaches this projection",
	"perception.Holding.CurrentVia": "fans out into Status and CurrentVia (sightingStatus, convert.go), not a same-shaped passthrough",
}

// TestEveryInnerFieldIsCarriedOrJustified is the completeness check.
func (s *ConvertTestSuite) TestEveryInnerFieldIsCarriedOrJustified() {
	for _, pair := range projectedPairs {
		s.Run(pair.name, func() {
			innerType := reflect.TypeOf(pair.inner)
			outerFields := fieldNames(pair.outer)

			for i := 0; i < innerType.NumField(); i++ {
				field := innerType.Field(i)
				if !field.IsExported() {
					continue
				}
				if _, ok := outerFields[field.Name]; ok {
					continue
				}
				key := innerType.String() + "." + field.Name
				if as, ok := renamed[key]; ok {
					_, exists := outerFields[as.outer]
					s.True(exists, "%s is recorded as carried into %T as %q, but no such field exists", key, pair.outer, as.outer)
					s.NotEmpty(as.reason, "%s must record WHY it was renamed", key)
					continue
				}
				reason, justified := omitted[key]
				s.True(justified,
					"%s is not carried into %T and is not listed as a deliberate omission — "+
						"either project it or record why it is dropped",
					key, pair.outer)
				s.NotEmpty(reason, "%s must record WHY it is omitted", key)
			}
		})
	}
}

// TestSeenIsProjectedFromPayloadOnBothSightingAndReport pins ADR-0041's shape
// outside the generic inner-field audit above, because Seen is not a
// same-named passthrough of a perception field the way every other projected
// field is: it is a SECOND projection of Payload, decoded by the
// composition's own encounter.DecodeSightTestimony rather than renamed from
// or dropped in favour of it. The generic audit above already requires
// Payload itself to survive unchanged (matched by name on perception.Holding
// — see the "Sighting" pair); this states the derived half explicitly, so a
// future reviewer does not mistake Seen's absence from the renamed/omitted
// maps above for an oversight.
func (s *ConvertTestSuite) TestSeenIsProjectedFromPayloadOnBothSightingAndReport() {
	s.Contains(fieldNames(session.Sighting{}), "Seen",
		"Sighting must carry the sight channel's typed knowledge (ADR-0041)")
	s.Contains(fieldNames(session.Report{}), "Seen",
		"Report must carry it too — first contact and a held sighting are the same fact")
	s.Contains(fieldNames(session.Sighting{}), "Payload",
		"retained for channels the SDK has not typed")
	s.Contains(fieldNames(session.Report{}), "Payload",
		"retained for channels the SDK has not typed")
}

// TestOmissionsStillApply keeps the exception list from outliving its reasons.
//
// A justified omission for a field that no longer exists is a stale comment
// pretending to be a decision, and it makes the list less trustworthy every
// time someone reads it.
func (s *ConvertTestSuite) TestOmissionsStillApply() {
	known := map[string]bool{}
	for _, pair := range projectedPairs {
		t := reflect.TypeOf(pair.inner)
		for i := 0; i < t.NumField(); i++ {
			known[t.String()+"."+t.Field(i).Name] = true
		}
	}

	for key := range omitted {
		s.True(known[key],
			"%s is listed as a deliberate omission but no longer exists on any projected "+
				"type — remove the entry rather than leaving a reason for a field that is gone",
			key)
	}
	for key := range renamed {
		s.True(known[key],
			"%s is listed as a rename but no longer exists on any projected type — "+
				"remove the entry rather than leaving a reason for a field that is gone",
			key)
	}
}

// TestCompletenessCheckCanActuallyFail is the meta-pin, for the same reason the
// boundary test has one: a completeness check that cannot fail is a green light
// nobody should trust.
func (s *ConvertTestSuite) TestCompletenessCheckCanActuallyFail() {
	type innerWithNewField struct {
		Seq     uint64
		Payload []byte
		Added   string // the composition grew a field and nobody projected it
	}
	type outerMissingIt struct {
		Seq     uint64
		Payload []byte
	}

	outerFields := fieldNames(outerMissingIt{})
	innerType := reflect.TypeOf(innerWithNewField{})

	var missing []string
	for i := 0; i < innerType.NumField(); i++ {
		if _, ok := outerFields[innerType.Field(i).Name]; !ok {
			missing = append(missing, innerType.Field(i).Name)
		}
	}

	s.Equal([]string{"Added"}, missing,
		"the detector must notice a field the projection forgot")
}

func fieldNames(v any) map[string]struct{} {
	t := reflect.TypeOf(v)
	out := make(map[string]struct{}, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		out[t.Field(i).Name] = struct{}{}
	}
	return out
}

func TestConvertSuite(t *testing.T) {
	suite.Run(t, new(ConvertTestSuite))
}
