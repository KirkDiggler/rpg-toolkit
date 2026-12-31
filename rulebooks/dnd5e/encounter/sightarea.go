package encounter

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"sort"

	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// SightArea is a runtime place on the map: a stretch a cast opens (Fog
// Cloud's cloud) or an author places (smoke in the chapel) that may bear on
// sight and that its occupants are told of. Its footprint is a set of cells:
// a cast's radius is turned into its cells when it opens, and an author's
// place names its cells outright, so there is one shape to ask membership
// and crossing of. SourceKind and SourceID name the area's owner — a member
// (a caster) or an authored place — and let that owner remove the area when
// the effect ends; SourceID is opaque to encounter. A place and a member of
// one id are two owners, so the areas of one are never the other's to
// remove. The area's own ID is still one namespace: the host's veil answer
// and the occupant events name an area by it. Whether it veils sight, and how far each
// observer sees through it, is not stored here: it is asked each refresh
// ([Veils]).
type SightArea struct {
	ID string
	// SourceKind is what kind of thing owns the area; never empty here.
	SourceKind AreaSourceKind
	SourceID   string
	Name       string
	Ref        string
	// Cells is the area's footprint, sorted and without repeats: the cells a
	// member stands in to be inside it and a sight lane crosses to cross it.
	Cells []spatial.Position
	// Told is the words an occupant is told on entering and leaving the
	// area ("In Fog"), told under the area's Ref; empty tells nobody.
	Told string
}

// SightAreaData is a [SightArea] as the encounter's blob saves it.
type SightAreaData struct {
	ID string
	// SourceKind is [SightArea.SourceKind]. Empty loads as a member.
	SourceKind AreaSourceKind `json:",omitempty"`
	SourceID   string
	Name       string
	Ref        string
	// Cells is the footprint, in the order [SightArea.Cells] keeps it.
	Cells []PositionData
	Told  string
}

// SightAreaInput opens a [SightArea] ([Encounter.AddSightArea]). Its
// footprint is written one of two ways, exactly one: Cells, the cells
// themselves, or Center and RadiusFeet, a circle turned into the cells whose
// distance from Center is within RadiusFeet (by [FeetPerCell], the reach
// sight uses) when the area opens. Only the cells are kept.
type SightAreaInput struct {
	ID string
	// SourceKind is what kind of thing owns the area; empty is a member.
	SourceKind AreaSourceKind
	SourceID   string
	Name       string
	Ref        string
	// Cells is the footprint written as cells. Repeats are kept once.
	Cells []spatial.Position
	// Center and RadiusFeet are the footprint written as a circle.
	Center     spatial.Position
	RadiusFeet int
	// Told is the words an occupant is told on entering and leaving;
	// it needs a Ref to be told under.
	Told string
}

func (in *SightAreaInput) area(grid spatial.Grid) (SightArea, error) {
	if in == nil {
		return SightArea{}, fmt.Errorf("sight area: %w", ErrNilInput)
	}
	kind, ok := in.SourceKind.normal()
	if in.ID == "" || in.SourceID == "" || !ok {
		return SightArea{}, fmt.Errorf("sight area: invalid identity: %w", ErrInvalidData)
	}
	if in.Told != "" && in.Ref == "" {
		return SightArea{}, fmt.Errorf("sight area: told %q under no ref: %w", in.Told, ErrInvalidData)
	}
	var cells []spatial.Position
	switch {
	case len(in.Cells) > 0 && in.RadiusFeet != 0:
		return SightArea{}, fmt.Errorf("sight area %q: cells and a radius both written: %w", in.ID, ErrInvalidData)
	case len(in.Cells) > 0:
		for _, c := range in.Cells {
			if !finite(c.X) || !finite(c.Y) {
				return SightArea{}, fmt.Errorf("sight area %q: a cell is not a position: %w", in.ID, ErrInvalidData)
			}
		}
		cells = canonicalCells(in.Cells)
	case in.RadiusFeet > 0 && finite(in.Center.X) && finite(in.Center.Y):
		cells = cellsWithin(grid, in.Center, in.RadiusFeet)
	default:
		return SightArea{}, fmt.Errorf("sight area %q: no cells and no radius: %w", in.ID, ErrInvalidData)
	}
	if len(cells) == 0 {
		return SightArea{}, fmt.Errorf("sight area %q: no cells: %w", in.ID, ErrInvalidData)
	}
	return SightArea{ID: in.ID, SourceKind: kind, SourceID: in.SourceID, Name: in.Name, Ref: in.Ref, Cells: cells, Told: in.Told}, nil
}

// AreaSourceKind is what kind of thing owns a [SightArea].
type AreaSourceKind string

const (
	// AreaSourceMember is an area a member owns: a caster's cloud. The empty
	// kind on an input is this one.
	AreaSourceMember AreaSourceKind = "member"
	// AreaSourcePlace is an area an authored place owns (places.go).
	AreaSourcePlace AreaSourceKind = "place"
)

// normal is the kind, the empty one read as a member, and whether it is one
// of the kinds.
func (k AreaSourceKind) normal() (AreaSourceKind, bool) {
	switch k {
	case "", AreaSourceMember:
		return AreaSourceMember, true
	case AreaSourcePlace:
		return AreaSourcePlace, true
	}
	return k, false
}

// cellsWithin is the cells a circle of radiusFeet around center holds: every
// cell whose grid distance from center is within radiusFeet in cells, the
// test the circle itself answered before footprints were cells. It walks the
// box of whole cells around center, which holds every cell within the radius
// on a hex or a square grid alike, as each grid's distance is at least the
// larger of the two offsets.
func cellsWithin(grid spatial.Grid, center spatial.Position, radiusFeet int) []spatial.Position {
	reach := float64(radiusFeet) / float64(FeetPerCell)
	span := int(math.Floor(reach)) + 1
	cx, cy := math.Round(center.X), math.Round(center.Y)
	var out []spatial.Position
	for dy := -span; dy <= span; dy++ {
		for dx := -span; dx <= span; dx++ {
			cell := spatial.Position{X: cx + float64(dx), Y: cy + float64(dy)}
			if grid.Distance(center, cell) <= reach {
				out = append(out, cell)
			}
		}
	}
	return canonicalCells(out)
}

// canonicalCells is cells sorted (by Y, then X) with repeats dropped, the
// order membership searches. cells is left alone.
func canonicalCells(cells []spatial.Position) []spatial.Position {
	out := slices.Clone(cells)
	slices.SortFunc(out, compareCells)
	return slices.Compact(out)
}

// compareCells orders two cells by Y, then X.
func compareCells(a, b spatial.Position) int {
	if c := cmp.Compare(a.Y, b.Y); c != 0 {
		return c
	}
	return cmp.Compare(a.X, b.X)
}

// holdsCell is whether cell is one of the area's cells.
func (a SightArea) holdsCell(cell spatial.Position) bool {
	_, found := slices.BinarySearchFunc(a.Cells, cell, compareCells)
	return found
}

// sameSightArea is whether two areas are the same in every field, cells
// included.
func sameSightArea(a, b SightArea) bool {
	return a.ID == b.ID && a.SourceKind == b.SourceKind && a.SourceID == b.SourceID && a.Name == b.Name && a.Ref == b.Ref && a.Told == b.Told &&
		slices.Equal(a.Cells, b.Cells)
}

// AddSightArea opens one runtime area and tells its story at once: every
// member whose placement the area holds is told it entered, with the area's
// Told words. An area that tells nothing tells nobody anything.
//
// TELLING IS IMMEDIATE, SO ORDER IS THE CALLER'S. The beats append when the
// area is applied, never held for later, so a save or a step cannot lose or
// reorder them. A host applies an area change after it records the outcome
// that caused it (the cast, the broken concentration), and the story then
// reads cause before membership.
//
// Errors: ErrNilInput; ErrInvalidData for an invalid identity, a footprint
// written both ways, neither way or with no cells, Told words under no Ref,
// or an id already open; any error reading the
// roster's placement or the sight answer the audience is told by, with the
// area set and the story untouched.
func (e *Encounter) AddSightArea(in *SightAreaInput) error {
	a, err := in.area(e.canvas.GetGrid())
	if err != nil {
		return err
	}
	if _, ok := e.sightAreas[a.ID]; ok {
		return fmt.Errorf("sight area %q exists: %w", a.ID, ErrInvalidData)
	}
	before := e.copySightAreas()
	after := e.copySightAreas()
	after[a.ID] = a
	transitions, err := e.areaChangeTransitions(before, after, areaEnding{})
	if err != nil {
		return err
	}
	e.sightAreas = after
	return e.appendSightAreaTransitions(transitions)
}

// RemoveSightAreaInput names the source whose areas end and why.
type RemoveSightAreaInput struct {
	// SourceKind is what kind of thing the source is; empty is a member. Only
	// that kind's areas end: a member's removal never ends a place's area of
	// the same id, nor the reverse.
	SourceKind AreaSourceKind
	// SourceID is the source whose every runtime area ends.
	SourceID string
	// Reason is the word every member the ended area held is told it ended
	// for: the ending's reason ("expired", "rested", "departed",
	// "concentration_broken"), as the statuses it ended were told. Empty is
	// told "area ended", in this module's own words for an area that went
	// away for no stated reason ([areaWentAway]).
	Reason string
	// Description is Reason in the rules' words, a clause that reads after
	// "<Told> ended: " ("its time ran out"), carried as given onto every
	// ended membership beat and never read here (C1): the cause is the
	// remover's, so the words are too. Optional while hosts adopt it;
	// refused without a Reason, since words stand beside an id.
	Description string
}

// RemoveSightArea ends every runtime area the source opened and tells its
// story at once: every member the ended area held is told it ended, with
// in.Reason ("area ended" when empty), to the audience the area's leaving
// is told to. As with [Encounter.AddSightArea], a host removes the area
// after it records the outcome that ended it. removed is false when the
// source opened no area, which is an answer rather than an error.
//
// Errors: [ErrNilInput]; [ErrInvalidData] for a Description with no
// Reason; any error reading the roster's placement or the sight answer the
// audience is told by, with the area set and the story untouched.
func (e *Encounter) RemoveSightArea(in *RemoveSightAreaInput) (removed bool, err error) {
	if in == nil {
		return false, fmt.Errorf("remove sight area: %w", ErrNilInput)
	}
	if in.Description != "" && in.Reason == "" {
		return false, fmt.Errorf("remove sight area: description with no reason: %w", ErrInvalidData)
	}
	kind, ok := in.SourceKind.normal()
	if !ok {
		return false, fmt.Errorf("remove sight area: source kind %q: %w", in.SourceKind, ErrInvalidData)
	}
	before := e.copySightAreas()
	after := e.copySightAreas()
	for id, a := range after {
		if a.SourceKind == kind && a.SourceID == in.SourceID {
			delete(after, id)
			removed = true
		}
	}
	if !removed {
		return false, nil
	}
	transitions, err := e.areaChangeTransitions(before, after, areaEnding{reason: in.Reason, words: in.Description})
	if err != nil {
		return false, err
	}
	e.sightAreas = after
	if err := e.appendSightAreaTransitions(transitions); err != nil {
		return false, err
	}
	return true, nil
}

func (e *Encounter) copySightAreas() map[string]SightArea {
	out := make(map[string]SightArea, len(e.sightAreas)+1)
	for id, a := range e.sightAreas {
		out[id] = a
	}
	return out
}

// SightAreasFor returns areas whose visible footprint can be shown to member.
func (e *Encounter) SightAreasFor(member MemberID) []SightArea {
	_, ok := e.members[member]
	if !ok {
		return nil
	}
	pos, ok := e.canvas.GetEntityPosition(string(member))
	if !ok {
		return nil
	}
	reach, err := e.sight.Sight([]MemberID{member})
	if err != nil {
		return nil
	}
	maxDistance, ok := reach[member]
	if !ok || maxDistance < 0 {
		return nil
	}
	out := make([]SightArea, 0)
	grid := e.canvas.GetGrid()
	for _, a := range e.sightAreas {
		// A member standing inside the area can always see its own footprint;
		// otherwise it sees the footprint when it sees any cell of it, within
		// the supplied sight range and with no wall on the ray.
		if e.inSightArea(a, pos) || slices.ContainsFunc(a.Cells, func(c spatial.Position) bool {
			return grid.Distance(pos, c) <= float64(maxDistance) && !e.canvas.IsLineOfSightBlocked(pos, c)
		}) {
			out = append(out, a)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
func sightAreasDataFrom(in map[string]SightArea) []SightAreaData {
	if len(in) == 0 {
		return nil
	}
	ids := make([]string, 0, len(in))
	for id := range in {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	out := make([]SightAreaData, 0, len(ids))
	for _, id := range ids {
		a := in[id]
		cells := make([]PositionData, len(a.Cells))
		for i, c := range a.Cells {
			cells[i] = PositionData{X: c.X, Y: c.Y}
		}
		out = append(out, SightAreaData{ID: a.ID, SourceKind: a.SourceKind, SourceID: a.SourceID, Name: a.Name, Ref: a.Ref, Told: a.Told, Cells: cells})
	}
	return out
}
func sightAreasFromData(in []SightAreaData) map[string]SightArea {
	out := make(map[string]SightArea, len(in))
	for _, d := range in {
		cells := make([]spatial.Position, len(d.Cells))
		for i, c := range d.Cells {
			cells[i] = spatial.Position{X: c.X, Y: c.Y}
		}
		kind, _ := d.SourceKind.normal()
		a := SightArea{ID: d.ID, SourceKind: kind, SourceID: d.SourceID, Name: d.Name, Ref: d.Ref, Told: d.Told, Cells: canonicalCells(cells)}
		out[a.ID] = a
	}
	return out
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// areaCrosses is whether the sight lane from from to to crosses area: whether
// any cell on the lane's ray is one of the area's cells. The ray is the one
// wall sight and doors walk ([spatial.CanonicalBoundaryRay]), so a place and a
// wall are judged over the same cells; both ends are on it.
func areaCrosses(a SightArea, from, to spatial.Position, grid spatial.Grid) bool {
	if areaHolds(a, from, grid) || areaHolds(a, to, grid) {
		return true
	}
	for _, cell := range spatial.CanonicalBoundaryRay(grid, from, to) {
		if areaHolds(a, cell, grid) {
			return true
		}
	}
	return false
}

func validateSightAreasData(in []SightAreaData) error {
	seen := make(map[string]bool, len(in))
	for _, d := range in {
		if _, ok := d.SourceKind.normal(); d.ID == "" || d.SourceID == "" || len(d.Cells) == 0 || !ok {
			return fmt.Errorf("invalid sight area %q: %w", d.ID, ErrInvalidData)
		}
		for _, c := range d.Cells {
			if !finite(c.X) || !finite(c.Y) {
				return fmt.Errorf("invalid sight area %q: a cell is not a position: %w", d.ID, ErrInvalidData)
			}
		}
		if seen[d.ID] {
			return fmt.Errorf("duplicate sight area %q: %w", d.ID, ErrInvalidData)
		}
		seen[d.ID] = true
		if d.Told != "" && d.Ref == "" {
			return fmt.Errorf("invalid sight area %q: told under no ref: %w", d.ID, ErrInvalidData)
		}
	}
	return nil
}
