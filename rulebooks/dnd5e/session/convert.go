// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/mind/perception"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/customization"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// This file is the converter layer, and its isolation is deliberate.
//
// Encapsulation is not free: keeping inner types off the exported surface (S2)
// means every value the composition hands back must be rewritten into a shape
// this package owns. That is the trade — hosts never recompile when an inner
// module changes, and we maintain a translation layer forever. Keeping it in
// one file makes the cost visible rather than smeared through the verbs, and
// gives it a single place to be tested.
//
// The failure mode of a hand-written converter is not a crash. It is silently
// dropping a field when an inner type grows, and shipping a projection that
// looks complete. convert_test.go closes that: every inner field must be
// carried across or explicitly justified as omitted.

// projectLayout maps the composition's authoring frame onto the wire's render
// word (rpg-toolkit#1140).
//
// The default arm is unreachable: encounter.Orientation is SEALED by an
// unexported method, so the only kinds that can exist are the two named
// here, and a hex field must declare one of them. It still refuses to guess
// rather than invent a layout: a guess would turn an impossible state into a
// wrong picture, which is strictly worse than an obviously absent one.
func projectLayout(o encounter.Orientation) HexLayout {
	if o == nil {
		return ""
	}
	switch o.Kind() {
	case encounter.OrientationPointyTop:
		return HexLayoutPointyTop
	case encounter.OrientationFlatTop:
		return HexLayoutFlatTop
	default:
		return ""
	}
}

// projectAtlas copies the composition's map across, field for field.
//
// It used to be a reshape: the composition answered room by room — a
// footprint per room, props and walls grouped under the room that declared
// them, a doorway naming the two rooms it joined — and this was where that
// stopped being anybody else's problem, by enumerating the footprints into
// absolute cells and sorting every list into one coordinate order. As of
// rpg-project#256 the composition's field IS flat: a region is a named set
// of absolute cells, and props, walls and doorways are field-level facts
// sorted in the composition's own order. There is nothing left to flatten,
// and — the symmetric-bug lesson — nothing to convert: every cell arriving
// here is already axial, and the ONE place a cell becomes axial is the
// composition's construction, not this seam.
//
// What remains is the translation S2 exists for: the composition's types
// become this package's, so a host never recompiles when the inner module
// changes shape. convert_test.go holds this honest field by field.
//
// WHAT IT NO LONGER CARRIES IS THE ROOM'S APPEARANCE. This function used to
// validate the World Builder's authored scene with the composition and
// marshal the whole document onto the atlas, because the encounter was the
// one thing a play view already fetched. The encounter has stopped carrying a
// document it never reads (rpg-project#479): what a room looks like is
// content, served by key from the registry that already holds the authored
// file verbatim. So there is no scene here to copy, and no validation of one
// — the codec that owns a scene is the only thing that should be judging it.
//
// AND THE KEY IS NOT THIS FUNCTION'S TO FILL. [Atlas.DungeonKey] names which
// authored file a host should fetch that scene from, and the composition has
// never been told: the key is the session record's fact. The two verbs fill
// it from where each one can honestly get it — [Manager.Atlas] from the
// record it loaded, [Manager.AtlasOf] from what the author passed in.
func projectAtlas(in encounter.Atlas) Atlas {
	out := Atlas{
		// Hex is the field's only family as of rpg-project#256; the
		// composition's Grid() has no other answer to give.
		Grid:            GridHex,
		Layout:          projectLayout(in.Orientation),
		Cells:           append([]spatial.Position(nil), in.Cells...),
		Props:           make([]AtlasProp, 0, len(in.Props)),
		Placed:          make([]AtlasPlacedProp, 0, len(in.Placed)),
		Boundaries:      make([]AtlasBoundary, 0, len(in.Boundaries)),
		Doorways:        make([]AtlasDoorway, 0, len(in.Doorways)),
		Regions:         make([]AtlasRegion, 0, len(in.Regions)),
		Segments:        make([]AtlasSegment, 0, len(in.Segments)),
		StructuralWalls: make([]AtlasStructuralWall, 0, len(in.StructuralWalls)),
		StructuralDoors: make([]AtlasStructuralDoor, 0, len(in.StructuralDoors)),
		Sealed:          append([]spatial.Position(nil), in.Sealed...),
		Exits:           make([]AtlasExit, 0, len(in.Exits)),
	}

	// THE HELD FILTER IS INHERITED, THE FIELDS ARE NOT. A prop somebody
	// picked up is already gone from the composition's answer and a dropped
	// one already stands at its drop cell, so nothing here folds a journal —
	// that is a fold this seam must not re-derive. But this function is a
	// field-for-field copy, so the two facts the composition added BESIDE
	// that filter (an exit list, and whether a prop can be picked up) reach a
	// client only by being carried, and the wire needs both (design §5).
	for _, ex := range in.Exits {
		out.Exits = append(out.Exits, AtlasExit{ID: string(ex.ID), At: ex.At})
	}

	// The way in, copied the same way and for the same reason. A NEW POINTER
	// rather than the composition's: an inner type must not cross this
	// seam's exported surface (S2), and sharing the pointee would hand a
	// host a route back into the world it is not supposed to hold.
	if in.Start != nil {
		out.Start = &AtlasStart{At: in.Start.At, Facing: in.Start.Facing}
	}

	for _, seg := range in.Segments {
		out.Segments = append(out.Segments, AtlasSegment{
			From:   AxialPointF{Q: seg.From.Q, R: seg.From.R},
			To:     AxialPointF{Q: seg.To.Q, R: seg.To.R},
			Height: seg.Height,
		})
	}

	// THE STRUCTURAL LAYOUT, COPIED FIELD FOR FIELD (rpg-project#169). The
	// composition has already done every decision this seam is forbidden to
	// repeat: which walls and doors this recipient may know, which bound
	// openings survive, and what a wall's cut list is. Nothing here filters,
	// converts units, infers state or completes a parent link — the shape
	// crossing is only S2's type rewrite, and a caller's edit to a returned
	// slice must not reach the composition's snapshot.
	for _, p := range in.PropPresentations {
		out.PropPresentations = append(out.PropPresentations, projectPropPresentation(p))
	}
	for _, wall := range in.StructuralWalls {
		out.StructuralWalls = append(out.StructuralWalls, projectStructuralWall(wall))
	}
	for _, door := range in.StructuralDoors {
		out.StructuralDoors = append(out.StructuralDoors, projectStructuralDoor(door))
	}

	for _, prop := range in.Props {
		out.Props = append(out.Props, projectAtlasProp(prop))
	}

	// EVERY FIELD, THE CELLS INCLUDED (rpg-api-protos#351). Where a rectangle
	// stands is derived ONCE, by the composition, and this carries that
	// answer rather than rasterising the box a second time — a seam that
	// re-measured it would be the very second geometry
	// [AtlasPlacedProp.Cells] exists to prevent, one layer earlier than the
	// client that would otherwise do it.
	//
	// THE GEOMETRY IS FLATTENED, not copied as the inner type. The
	// composition's placement nests a footprint holding a POINTER to a box;
	// this seam owns four plain numbers and two points instead, so no inner
	// type crosses the exported surface (S2) and no host holds a pointer into
	// a snapshot.
	for _, p := range in.Placed {
		out.Placed = append(out.Placed, projectAtlasPlaced(p))
	}

	for _, b := range in.Boundaries {
		out.Boundaries = append(out.Boundaries, AtlasBoundary{
			From:              b.From,
			To:                b.To,
			BlocksMovement:    b.BlocksMovement,
			BlocksLineOfSight: b.BlocksLineOfSight,
			Height:            b.Height,
		})
	}

	for _, d := range in.Doorways {
		out.Doorways = append(out.Doorways, AtlasDoorway{
			Door:     string(d.Door),
			From:     d.From,
			To:       d.To,
			Crossing: d.Crossing,
		})
	}

	for _, r := range in.Regions {
		out.Regions = append(out.Regions, AtlasRegion{
			ID:        string(r.ID),
			Name:      r.Name,
			Cells:     append([]spatial.Position(nil), r.Cells...),
			Archetype: r.Archetype,
			Lighting:  Lighting{Intensity: r.Lighting.Intensity},
			Ground:    projectRegionGround(r.Ground),
		})
	}

	return out
}

func projectRegionGround(in *encounter.RegionGround) *RegionGround {
	if in == nil {
		return nil
	}
	out := &RegionGround{BaseRef: in.BaseRef}
	for _, paint := range in.Paint {
		out.Paint = append(out.Paint, GroundPaint{Ref: paint.Ref, Cells: append([]spatial.Position(nil), paint.Cells...)})
	}
	return out
}

func projectAtlasProp(prop encounter.AtlasProp) AtlasProp {
	return AtlasProp{ID: string(prop.ID), Holdable: prop.Holdable, Ref: prop.Ref, At: prop.At,
		BlocksMovement: prop.BlocksMovement, BlocksLineOfSight: prop.BlocksLineOfSight, Facing: prop.Facing, Offset: prop.Offset}
}

func projectAtlasPlaced(p encounter.AtlasPlacedProp) AtlasPlacedProp {
	var width, depth float64
	if box := p.Placement.Footprint.Box; box != nil {
		width, depth = box.W, box.D
	}
	return AtlasPlacedProp{ID: string(p.ID), Placement: FootprintPlacement{
		Width: width, Depth: depth, Origin: FootprintPoint{X: p.Placement.Origin.X, Y: p.Placement.Origin.Y},
		Facing: p.Placement.Facing, LocalOffset: FootprintPoint{X: p.Placement.LocalOffset.X, Y: p.Placement.LocalOffset.Y},
	}, BlocksMovement: p.BlocksMovement, BlocksLineOfSight: p.BlocksLineOfSight, Holdable: p.Holdable, Lootable: p.Lootable,
		Cells: append([]spatial.Position(nil), p.Cells...)}
}

// intelIDs converts the seam's plain record ids to the composition's own type.
//
// A CONVERSION, not a cast at the call site: a []string and a []DoorID differ
// only in a name Go will not bridge for a slice, and doing it here keeps the
// one place this package spells the inner type out where every other
// conversion already lives.
//
// nil in, nil out — a member that knows nothing hands the composition
// nothing, rather than an empty slice that would read as "asked and answered
// none".
func intelIDs(in []string) []encounter.IntelID {
	if len(in) == 0 {
		return nil
	}
	out := make([]encounter.IntelID, 0, len(in))
	for _, id := range in {
		out = append(out, encounter.IntelID(id))
	}
	return out
}

func projectStatus(in *encounter.Status) *Status {
	if in == nil {
		return nil
	}
	out := &Status{Open: in.Open}
	if in.Outcome == nil {
		return out
	}

	outcome := &Outcome{
		Ending:  in.Outcome.Ending,
		At:      in.Outcome.At,
		Members: make([]MemberOutcome, 0, len(in.Outcome.Members)),
	}
	for _, m := range in.Outcome.Members {
		outcome.Members = append(outcome.Members, projectMemberOutcome(m))
	}
	out.Outcome = outcome
	return out
}

func projectSightings(
	in []perception.Holding, names map[string]string, kinds map[string]MemberKind, stances map[string]string,
) []Sighting {
	out := make([]Sighting, 0, len(in))
	for _, h := range in {
		subject := string(h.Subject)
		status, via := sightingStatus(h)
		out = append(out, Sighting{
			Subject:       subject,
			Name:          names[subject],
			Kind:          kinds[subject],
			Stance:        stances[subject],
			Seen:          projectSeen(h.Channel, h.Payload),
			LocationState: projectLocationState(h.Channel, h.Payload),
			Payload:       append([]byte(nil), h.Payload...),
			Channel:       string(h.Channel),
			At:            h.Confirmed,
			CurrentVia:    via,
			Status:        status,
		})
	}
	return out
}

// sightingStatus copies Sighting's Status/CurrentVia pair out of
// perception.Holding.CurrentVia. "current"/"held" are intel's own wire
// words, kept verbatim so an existing host's Status comparison does not have
// to change.
//
// It used to RECONSTRUCT that pair, because mind/perception v0.1.0 carried
// no per-channel breakdown to report — a Current bool paired with
// Holding.Channel. That reconstruction could lie, and v0.2.0 exists partly
// to stop it. Channel is the provenance of the latest landing, and Report
// moves it without sustaining anything ("a rumour is not a sighting"), so a
// deed reported about a currently-sighted subject would have gone out as
// {"current", ["deeds"]}: current via a channel that delivers nothing, on
// the wire, to a host with no way to tell. The store's own answer is copied
// now, never derived.
func sightingStatus(h perception.Holding) (status string, via []string) {
	if len(h.CurrentVia) == 0 {
		return "held", nil
	}

	via = make([]string, 0, len(h.CurrentVia))
	for _, channel := range h.CurrentVia {
		via = append(via, string(channel))
	}
	return "current", via
}

// projectSeen copies the sight channel's typed knowledge into Seen (ADR-0041,
// rpg-toolkit#1137). It is nil for every channel but sight, and nil if a
// sight-channel payload somehow fails to decode — an impossible state today
// (the composition is the only writer of sight payloads) that a wrong
// Position would be worse than admitting to.
//
// The decode itself happens in encounter.DecodeSightTestimony, not here: this
// package never calls encoding/json on a payload. h.Channel is perception's
// own provenance field — a holding's last accepted testimony — so a held
// memory (Current false) still carries the channel and payload that produced
// it. Known testimony gets Seen; explicit unknown testimony gets
// LocationState without a stale coordinate.
//
// # Standing and Equipment both come from the testimony, never from a live read
//
// What a subject was seen holding, and whether it was seen on its feet, are
// read out of the snapshot the observer took, exactly as Position is
// (rpg-toolkit#1697 landed Standing's own snapshot; Equipment already worked
// this way). That is what makes a memory honest — a ghost reports what it
// last saw and cannot disclose a change it never witnessed — and it is also
// what makes a LIE possible at all, since a fact resolved live could only
// ever be true (Kirk, rpg-toolkit#1615).
//
// Facing crosses the same way (rpg-project#582, sneaking R13): the bearing
// the observer saw, unchanged, and nil when the testimony predates facing.
//
// Nil Standing or nil Equipment means the fact was not observed: testimony
// older than the field, or (for Equipment) no sheet behind the subject at
// all. Neither means "seen standing" or "seen empty-handed" — those arrive as
// present values, never inferred from their absence (rpg-toolkit#1702).
func projectSeen(channel perception.Channel, payload []byte) *Seen {
	if channel != perception.Sight {
		return nil
	}
	testimony, ok := encounter.DecodeSightTestimony(payload)
	if !ok || testimony.State != encounter.LocationKnown {
		return nil
	}
	return &Seen{
		Position:  testimony.Position,
		Standing:  projectStanding(testimony.Down),
		Equipment: projectSeenEquipment(testimony.Equipment),
		Facing:    testimony.Facing,
	}
}

// projectStanding maps the testimony's own Down claim onto the wire enum.
// Nil in, nil out — testimony that never observed standing (predating
// rpg-toolkit#1697, or a channel that does not report it) must not be read as
// "seen standing"; that is exactly the live-read defect rpg-toolkit#1702
// closed.
func projectStanding(down *bool) *Standing {
	if down == nil {
		return nil
	}
	standing := StandingUp
	if *down {
		standing = StandingDowned
	}
	return &standing
}

// projectSeenEquipment copies observed hands across the seam, preserving the
// difference between hands that were not observed (nil) and hands that were
// observed empty (present, both strings empty).
func projectSeenEquipment(in *encounter.HeldEquipment) *SeenEquipment {
	if in == nil {
		return nil
	}
	return &SeenEquipment{MainHand: in.MainHand, OffHand: in.OffHand}
}

func projectLocationState(channel perception.Channel, payload []byte) LocationState {
	if channel != perception.Sight {
		return ""
	}
	testimony, ok := encounter.DecodeSightTestimony(payload)
	if !ok {
		return ""
	}
	return LocationState(testimony.State)
}

func projectMember(in encounter.Member) Member {
	return Member{
		ID:       string(in.ID),
		Kind:     MemberKind(in.Kind),
		Name:     in.Name,
		Position: in.Position,
	}
}

func projectRosterCharacter(member encounter.Member, data *character.Data, loaded *character.Character) PublicMember {
	return PublicMember{
		ID:            string(member.ID),
		Kind:          KindPlayer,
		Name:          loaded.GetName(),
		ClassRef:      string(data.ClassID),
		RaceRef:       string(data.RaceID),
		Customization: projectCustomization(loaded.Appearance()),
		// The side, RESOLVED by the composition: `party` for a player who
		// named none (rpg-project#375, R4). Read off the placement rather
		// than the sheet — a faction is a fact about the run, not the
		// character.
		Faction: member.Faction,
	}
}

func indexRosterNPCs(npcs []monster.Data) (map[string]*monster.Data, error) {
	indexed := make(map[string]*monster.Data, len(npcs))
	for i := range npcs {
		stored := &npcs[i]
		if stored.ID == "" || stored.Name == "" || stored.Ref == nil {
			return nil, fmt.Errorf("roster: npc at index %d has corrupt identity: %w", i, ErrBadNPC)
		}
		if _, ok := indexed[stored.ID]; ok {
			return nil, fmt.Errorf("roster: duplicate npc %q: %w", stored.ID, ErrBadNPC)
		}
		if err := stored.Ref.IsValid(); err != nil {
			return nil, fmt.Errorf("roster: npc %q has corrupt ref: %w: %v", stored.ID, ErrBadNPC, err)
		}
		indexed[stored.ID] = stored
	}
	return indexed, nil
}

func projectRosterMonster(member encounter.Member, npcs map[string]*monster.Data) (PublicMember, error) {
	stored, ok := npcs[string(member.ID)]
	if !ok {
		return PublicMember{}, fmt.Errorf("roster: monster %q: %w", member.ID, ErrNoSheet)
	}

	return PublicMember{
		ID:            string(member.ID),
		Kind:          KindMonster,
		Name:          stored.Name,
		MonsterRef:    stored.Ref.String(),
		Customization: Customization{},
		// The side it was spawned with, or `monsters` when none was named
		// — the composition's own default, never re-derived here.
		Faction: member.Faction,
	}, nil
}

func projectCustomization(in *customization.Appearance) Customization {
	if in == nil {
		return Customization{}
	}
	return Customization{
		BodyRef: in.BodyRef,
		Hair:    projectHairCustomization(in.Hair),
		Outfit:  projectOutfitCustomization(in.Outfit),
	}
}

func projectHairCustomization(in *customization.HairCustomization) *HairCustomization {
	if in == nil {
		return nil
	}
	out := &HairCustomization{
		Scalp:      projectStyleSelection(in.Scalp),
		FacialHair: projectStyleSelection(in.FacialHair),
		ColorSRGB:  cloneUint32(in.ColorSRGB),
		Roughness:  cloneFloat32(in.Roughness),
	}
	return out
}

func projectOutfitCustomization(in *customization.OutfitCustomization) *OutfitCustomization {
	if in == nil {
		return nil
	}
	return &OutfitCustomization{
		PrimaryColorSRGB:   cloneUint32(in.PrimaryColorSRGB),
		SecondaryColorSRGB: cloneUint32(in.SecondaryColorSRGB),
	}
}

func projectStyleSelection(in *customization.StyleSelection) *StyleSelection {
	if in == nil {
		return nil
	}
	return &StyleSelection{Kind: StyleSelectionKind(in.Kind), StyleRef: in.StyleRef}
}

func cloneUint32(in *uint32) *uint32 {
	if in == nil {
		return nil
	}
	out := *in
	return &out
}

func cloneFloat32(in *float32) *float32 {
	if in == nil {
		return nil
	}
	out := *in
	return &out
}

// onMap is gone (rpg-toolkit#1059), and its absence is the point.
//
// It projected a composition room-local cell onto the one map this seam
// speaks, and what was left for it to do had been shrinking for three slices:
// placement reads came back absolute at encounter v0.10.0, outcomes at v0.13.0
// (rpg-toolkit#1068), and the last room-local cells anywhere near this package
// were the ones the walk handed down to the composition's Move and read back
// out of it. The step verb takes and reports absolute cells, so there is
// nothing left to project.
//
// Its error path is why deleting it beats keeping it: an unprojectable cell
// returned the cell UNPROJECTED, on the grounds that a wrong answer a test can
// see beats a panic in a host. That fallback measurably masked a real bug —
// after #1068, projectMemberOutcome would have anchored every outcome twice,
// and every fixture hid it because their rooms sit far enough out that an
// absolute cell is never also a legal local one, so the second projection was
// refused and the refusal was swallowed (#1053, PR #1072's evidence). A helper
// with no callers cannot swallow anything.

// projectMemberOutcome carries the outcome's cell across unchanged.
//
// It used to project one: an outcome was the last shape the composition still
// reported room-local, so the seam re-asked for an absolute cell through
// Absolute. Encounter v0.13.0 reports the outcome on the dungeon map itself
// (rpg-toolkit#1068), and the same anchoring applied twice would put every
// member off by their room's origin — in the one report a host reads after
// there is nothing left to check it against.
func projectMemberOutcome(in encounter.MemberOutcome) MemberOutcome {
	return MemberOutcome{
		ID:       string(in.ID),
		Position: in.Position,
	}
}

// projectOutcome converts a bare outcome. projectStatus has its own inline
// copy of this walk because it must also handle the nil-Status case; this one
// serves the verbs that return an outcome directly.
func projectOutcome(in *encounter.Outcome) *Outcome {
	if in == nil {
		return nil
	}
	out := &Outcome{
		Ending:  in.Ending,
		At:      in.At,
		Members: make([]MemberOutcome, 0, len(in.Members)),
	}
	for _, m := range in.Members {
		out.Members = append(out.Members, projectMemberOutcome(m))
	}
	return out
}

// projectDiscoveries converts the per-observer perception deltas a verb
// produced.
//
// Observers with a nil delta are skipped rather than given an empty entry: a
// present key means "something changed for this observer", and manufacturing
// empty entries for everyone who happened to be in the encounter would make
// the map's size meaningless to a caller deciding whom to notify.
func projectDiscoveries(in map[encounter.MemberID]*encounter.IntelDelta) map[string]Discovery {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]Discovery, len(in))
	for id, delta := range in {
		if delta == nil {
			continue
		}
		out[string(id)] = projectDiscovery(delta)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func projectDiscovery(in *encounter.IntelDelta) Discovery {
	out := Discovery{}
	for _, r := range in.FirstContact {
		out.FirstContact = append(out.FirstContact, Report{
			Subject: string(r.ID),
			Seen:    projectReportSeen(r.Payload),
			Payload: append([]byte(nil), r.Payload...),
		})
	}
	for _, s := range in.Refreshed {
		out.Refreshed = append(out.Refreshed, string(s))
	}
	for _, s := range in.Faded {
		out.Faded = append(out.Faded, string(s))
	}
	return out
}

// projectReportSeen decodes first-contact's Seen the same way projectSeen
// does, but cannot gate on channel the way projectSeen does: a first-contact
// presence carries no Channel of its own — a Surveil pass is scoped to the
// one Channel its call used, but that channel is not threaded back onto each
// presence inside it. So this is decode-and-see rather than a channel check.
//
// That is equivalent to projectSeen's guard ONLY as long as sight is the only
// channel any composition surveils with — true today, since rebuildPercepts
// (encounter.go, refreshSight) is the sole Observe call site in this
// codebase and always passes perception.Sight. The day a second channel
// starts calling Observe, an undecodable payload here stops meaning "not
// sight" and starts meaning "channel this SDK has not typed yet OR truly bad
// bytes" — indistinguishable from here.
// TestProjectReportSeenCannotDistinguishSightFromALookalikePayload
// (seen_internal_test.go) documents the risk rather than closing it: closing
// it needs mind/perception's Delta (or the percept it is built from) to
// carry its own channel, which is outside this PR's scope.
func projectReportSeen(payload []byte) *Seen {
	testimony, ok := encounter.DecodeSightTestimony(payload)
	if !ok || testimony.State != encounter.LocationKnown {
		return nil
	}
	return &Seen{
		Position: testimony.Position, Standing: projectStanding(testimony.Down),
		Equipment: projectSeenEquipment(testimony.Equipment),
		Facing:    testimony.Facing,
	}
}
