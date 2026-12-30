// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/customization"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/equipment"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
)

// effectPolicy decides what a load does with a persisted blob it cannot make
// sense of. It is a property of how a sheet was loaded, and it travels with the
// sheet: a sheet loaded leniently attaches leniently, because the two halves of
// one loader must not disagree about what a failure means.
type effectPolicy int

const (
	// strictEffects refuses the whole load and names what failed. This is the
	// zero value, so anything not loaded from persisted data — a finalized
	// draft, for instance — is strict without having to say so.
	strictEffects effectPolicy = iota

	// lenientEffects drops what it cannot read and carries on, which is what
	// [LoadFromData] has always done.
	lenientEffects
)

// Load turns persisted data into a character sheet, and does nothing else.
//
// No event bus, no subscriptions, no effect applied — a loaded sheet is inert
// until [Attach] puts it on a bus. Load(d).ToData() is the data it was handed,
// save for a pool a class row brings.
//
// A pool a class row brings ([classes.Grant.Pools], the monk's ki) is sized
// from the row, never from the save: its maximum is the row's rule at the
// character's class level, its current is the saved current lowered to that
// maximum when above it, and a row's pool the save does not hold is added
// full. The saved shape does not change. [LoadFromData] sizes it the same way.
//
// A character holds statuses, never conditions: a sheet saved with a
// "conditions" key ([Data.UnmarshalJSON]) fails a strict load, naming the first blob's
// ref ([ErrHoldsCondition]), and a lenient one drops each with a warning.
//
// Load is strict where [LoadFromData] is forgiving: a persisted blob it cannot
// make sense of — a condition, a feature, an unknown inventory item, or an
// inventory row with a nonpositive quantity — fails the load, and the error
// names the blob. Invalid character-owned resource bounds
// (negative current/maximum or current above maximum) fail before a resource is
// constructed. LoadFromData drops that blob or malformed resource and carries on,
// which is the behaviour its callers have today and keep, for effects and for
// an inventory row that owns nothing. A row that owns something it cannot read
// (an authored copy that is invalid, unstamped or in a format this build does
// not read, a both-shape row, a rulebook thing the catalogue does not know) is
// passed over with a warning so the rest can be read, and the character
// remembers it: [Character.ToData] then refuses, so the sheet is never written
// back without the row. The divergence is
// deliberate. A loader that continues past what it cannot read hands back a
// sheet that is quietly missing something, and the next save persists the
// loss; that is the shape of rpg-toolkit#948, and refusing is the only way the
// round trip can be an actual guarantee.
//
// ctx is unused: a pure load has nothing to cancel and reads no clock. It is
// part of the signature so that the pure and legacy loaders read the same at a
// call site, and so that adding cancellable work here is never a breaking
// change.
func Load(_ context.Context, d *Data) (*Character, error) {
	if d == nil {
		return nil, rpgerr.New(rpgerr.CodeInvalidArgument, "character data is required")
	}

	return loadSheet(d, strictEffects)
}

// Attach puts a loaded sheet on an event bus: the sheet's own keeper
// ([SheetKeeper]), which also parks the bus on the sheet for the verb
// methods that still read it (the rests). A character built by
// Draft.Finalize gets there without passing through here; see
// SheetKeeper.subscribeSelf. A failed Attach puts itself back.
//
// Errors: a nil character or bus, or the keeper's own refusal.
func Attach(ctx context.Context, c *Character, bus events.EventBus) error {
	if c == nil {
		return rpgerr.New(rpgerr.CodeInvalidArgument, "character is required")
	}
	if bus == nil {
		return rpgerr.New(rpgerr.CodeInvalidArgument, "event bus is required")
	}
	return c.SheetKeeper().Apply(ctx, bus)
}

// loadSheet builds the sheet both loaders hand back. Everything that reads
// [Data] and writes the character lives here; everything that touches a bus
// lives in [Attach] and [SheetKeeper]. The split is the point of this file:
// what a character *is* no longer depends on there being a bus to load it onto.
func loadSheet(d *Data, policy effectPolicy) (*Character, error) {
	if err := customization.ValidateAppearance(d.Appearance); err != nil {
		return nil, err
	}

	// Refused rather than defaulted: a sheet naming a race this build does not
	// hold has no base speed to state, and a made-up one would be a fact nobody
	// authored.
	if races.GetData(d.RaceID) == nil {
		return nil, rpgerr.Newf(rpgerr.CodeInvalidArgument, "unknown race %q: the catalogue does not hold it", d.RaceID)
	}

	levels, err := loadLevelRecord(d)
	if err != nil {
		return nil, err
	}

	char := &Character{
		id:                  d.ID,
		playerID:            d.PlayerID,
		name:                d.Name,
		levels:              levels,
		experience:          d.Experience,
		raceID:              d.RaceID,
		subraceID:           d.SubraceID,
		classID:             d.ClassID,
		subclassID:          d.SubclassID,
		backgroundID:        d.BackgroundID,
		appearance:          customization.CloneAppearance(d.Appearance),
		statuses:            cloneStatuses(d.Statuses),
		createdAt:           d.CreatedAt,
		abilityScores:       d.AbilityScores,
		hitPoints:           d.HitPoints,
		maxHitPoints:        d.MaxHitPoints,
		wallet:              d.Wallet,
		deathSaveState:      cloneDeathSaveState(d.DeathSaveState),
		skills:              d.Skills,
		savingThrows:        d.SavingThrows,
		languages:           d.Languages,
		armorProficiencies:  d.ArmorProficiencies,
		weaponProficiencies: d.WeaponProficiencies,
		toolProficiencies:   d.ToolProficiencies,
		equipmentSlots:      d.EquipmentSlots,
		subscriptionIDs:     make([]string, 0),
		policy:              policy,
	}

	// The known-spell lists, parsed back into identities. Refused rather than
	// dropped: a sheet naming a spell this build cannot read is a corrupted
	// record, and a character who quietly forgot one would be a bug nobody
	// could see. Nothing writes these but our own compiler, so a bad one means
	// the bytes are wrong rather than the content.
	knownCantrips, err := parseSpellRefs(d.KnownCantrips, "known cantrip")
	if err != nil {
		return nil, err
	}
	knownSpells, err := parseSpellRefs(d.KnownSpells, "known spell")
	if err != nil {
		return nil, err
	}
	char.knownCantrips = knownCantrips
	char.knownSpells = knownSpells

	// Deep-copy action economy state to avoid aliasing mutable Granted map.
	// Granted is tagged json:"granted,omitempty", so a freshly-StartTurn-seeded
	// EMPTY map is omitted from the serialized JSON and comes back nil after a
	// round-trip. fromToolkitActionEconomy writes into Granted unconditionally,
	// so a nil map there panics ("assignment to entry in nil map") on the next
	// ability activation. Always re-init: clone when non-nil, else make a fresh
	// empty map so the loaded economy is immediately writable (#706).
	if d.ActionEconomy != nil {
		aeCopy := *d.ActionEconomy
		if d.ActionEconomy.Granted != nil {
			aeCopy.Granted = maps.Clone(d.ActionEconomy.Granted)
		} else {
			aeCopy.Granted = make(map[GrantedActionKey]int)
		}
		char.actionEconomy = &aeCopy
	}

	// Get hit dice from class data
	if classData := classes.GetData(d.ClassID); classData != nil {
		char.hitDice = classData.HitDice
	}

	rulebookRows, authoredRows, passed, err := splitInventory(d.Inventory, char.id, policy)
	if err != nil {
		return nil, err
	}
	char.passedOver = passed
	inventory, err := loadInventory(rulebookRows, char.id, policy)
	if err != nil {
		return nil, err
	}
	char.inventory = inventory
	char.items = authoredRows
	if len(passed) > 0 {
		// A slot that named an authored row passed over names nothing, so the
		// passed-over thing is never worn. The caller's map is copied first.
		gone := make(map[string]struct{}, len(passed))
		for _, row := range passed {
			if row.authoredID != "" {
				gone[row.authoredID] = struct{}{}
			}
		}
		for _, item := range authoredRows {
			delete(gone, item.ID)
		}
		slots := maps.Clone(char.equipmentSlots)
		for slot, id := range slots {
			if _, ok := gone[id]; !ok {
				continue
			}
			if row, _ := char.ownedEquipment(id); row != nil {
				continue
			}
			delete(slots, slot)
		}
		char.equipmentSlots = slots
	}

	loadedFeatures, err := loadFeatures(d.Features, char.id, policy)
	if err != nil {
		return nil, err
	}
	char.features = loadedFeatures

	if err := refuseConditions(d.savedConditions, char.id, policy); err != nil {
		return nil, err
	}

	loadedResources, err := loadResources(d.Resources, char.id, policy)
	if err != nil {
		return nil, err
	}
	char.resources = loadedResources

	sizeRowPools(char)

	// Re-register standard combat abilities (not persisted, always available)
	initStandardCombatAbilities(char)

	return char, nil
}

// loadLevelRecord returns the level record this sheet loads with, refusing a
// sheet whose two representations of its level disagree.
//
// The record is the truth and Data.Level is a projection of it (R2.2), so a
// sheet carrying both must carry them in agreement; a load that silently
// preferred one would let the disagreement survive a round trip and grow.
//
// A sheet with no record at all is one written before the record existed.
// There is exactly one such character — a level-1 one — and its level-1 entry
// is synthesized here from what the sheet does say (R2.6). A recordless sheet
// claiming any other level is refused rather than guessed at: inventing the
// history of levels 2..N would be inventing what they granted (R2.7).
func loadLevelRecord(d *Data) ([]LevelEntry, error) {
	if d.Levels == nil {
		return synthesizeLevelOneEntry(d)
	}

	if len(d.Levels) != d.Level {
		return nil, rpgerr.NewfWithOpts(rpgerr.CodeInvalidArgument, []rpgerr.Option{
			rpgerr.WithMeta("character_id", d.ID),
			rpgerr.WithMeta("level", d.Level),
			rpgerr.WithMeta("entries", len(d.Levels)),
		}, "character %q claims level %d but its record holds %d entries",
			d.ID, d.Level, len(d.Levels))
	}

	for i, entry := range d.Levels {
		if entry.Level != i+1 {
			return nil, rpgerr.NewfWithOpts(rpgerr.CodeInvalidArgument, []rpgerr.Option{
				rpgerr.WithMeta("character_id", d.ID),
				rpgerr.WithMeta("index", i),
				rpgerr.WithMeta("entry_level", entry.Level),
			}, "character %q level record entry %d claims level %d, expected %d (R2.5)",
				d.ID, i, entry.Level, i+1)
		}

		if entry.ClassID != d.ClassID {
			return nil, rpgerr.NewfWithOpts(rpgerr.CodeInvalidArgument, []rpgerr.Option{
				rpgerr.WithMeta("character_id", d.ID),
				rpgerr.WithMeta("index", i),
				rpgerr.WithMeta("entry_class", string(entry.ClassID)),
				rpgerr.WithMeta("character_class", string(d.ClassID)),
			}, "character %q level record entry %d was taken in class %q but the character is a %q; "+
				"multiclassing is the seam this refusal holds shut (R2.4)",
				d.ID, i, entry.ClassID, d.ClassID)
		}
	}

	return cloneLevelEntries(d.Levels), nil
}

// synthesizeLevelOneEntry writes the level-1 entry a pre-record character
// never had, from the only inputs a level-1 sheet can still tell us: its
// class, and the maximum hit die every level-1 character takes.
func synthesizeLevelOneEntry(d *Data) ([]LevelEntry, error) {
	if d.Level != 1 {
		return nil, rpgerr.NewfWithOpts(rpgerr.CodeInvalidArgument, []rpgerr.Option{
			rpgerr.WithMeta("character_id", d.ID),
			rpgerr.WithMeta("level", d.Level),
		}, "character %q claims level %d with no level record; only a level-1 character "+
			"predates the record, and the history of a higher level cannot be guessed (R2.7)",
			d.ID, d.Level)
	}

	hitPointGain := 0
	if classData := classes.GetData(d.ClassID); classData != nil {
		hitPointGain = classData.HitDice + d.AbilityScores.Modifier(abilities.CON)
	}

	return []LevelEntry{{
		Level:          1,
		ClassID:        d.ClassID,
		HitPointGain:   hitPointGain,
		HitPointMethod: HitPointMethodMax,
	}}, nil
}

// passedOverRow is an inventory row that owns something this build cannot read
// and that a lenient load passed over: where it was, what it was, and why.
type passedOverRow struct {
	index      int
	id         string
	authoredID string
	reason     error
}

func (p passedOverRow) String() string {
	return fmt.Sprintf("inventory row %d (%q): %v", p.index, p.id, p.reason)
}

// splitInventory sorts the one saved list into its two shapes.
//
// A row that owns something this build cannot read (an authored copy that is
// invalid, unstamped or in a format this build does not read; a repeated
// authored id; a row that is both shapes; a rulebook row of one or more whose
// id the catalogue does not know) is refused by the strict policy, naming the
// row. The lenient policy is a load made for reading: it passes the row over
// with a warning naming it, keeps reading the rest, and returns the row so the
// character can remember it and refuse to be saved ([Character.ToData]):
// passing over is for reading, and what was passed over can never be written
// back (rpg-project#1453).
//
// A row that owns nothing (a count of nought or less, a row that is neither
// shape) is not a thing: strict refuses the sheet for it, and lenient drops it
// with a warning, which does not make the character unsaveable.
func splitInventory(
	rows []InventoryItemData, characterID string, policy effectPolicy,
) ([]InventoryItemData, []magicitems.Data, []passedOverRow, error) {
	var rulebook []InventoryItemData
	var authored []magicitems.Data
	var passed []passedOverRow
	seen := make(map[string]struct{})

	// pass refuses under the strict policy and remembers under the lenient one.
	pass := func(row passedOverRow, kind string, strictErr error) error {
		if policy == strictEffects {
			return strictErr
		}
		warnDropped(characterID, kind, core.Ref{}, row.reason,
			slog.Int("index", row.index), slog.String("item", row.id),
			slog.String("kept", "passed over: this character can never be saved"))
		passed = append(passed, row)
		return nil
	}

	for i, row := range rows {
		if err := validateRow(row); err != nil {
			if row.Authored == nil {
				if policy == lenientEffects {
					warnDropped(characterID, "inventory row", core.Ref{}, err, slog.Int("index", i))
					continue
				}
				return nil, nil, nil, rpgerr.Wrapf(err, "inventory row %d cannot be loaded", i)
			}
			id := row.ID
			if row.Authored != nil {
				id = row.Authored.ID
			}
			if perr := pass(passedOverRow{index: i, id: id, authoredID: "", reason: err}, "inventory row",
				rpgerr.Wrapf(err, "inventory row %d cannot be loaded", i)); perr != nil {
				return nil, nil, nil, perr
			}
			continue
		}
		if row.Authored != nil {
			item := *row.Authored
			err := acceptItem(item)
			if err == nil {
				if _, dup := seen[item.ID]; dup {
					err = rpgerr.Newf(rpgerr.CodeInvalidArgument,
						"an item id names one item, and this one is owned twice")
				}
			}
			if err != nil {
				if perr := pass(passedOverRow{index: i, id: item.ID, authoredID: item.ID, reason: err}, "item",
					rpgerr.Wrapf(err, "inventory row %d (%q) cannot be loaded", i, item.ID)); perr != nil {
					return nil, nil, nil, perr
				}
				continue
			}
			seen[item.ID] = struct{}{}
			authored = append(authored, item.Clone())
			continue
		}
		if row.Quantity > 0 {
			if _, err := equipment.GetByID(row.ID); err != nil {
				if perr := pass(passedOverRow{index: i, id: row.ID, reason: rpgerr.Wrapf(err, "%q is not in the equipment catalog", row.ID)}, "inventory row",
					rpgerr.Wrapf(err, "inventory row %d (%q) is not in the equipment catalog", i, row.ID)); perr != nil {
					return nil, nil, nil, perr
				}
				continue
			}
		}
		rulebook = append(rulebook, row)
	}
	return rulebook, authored, passed, nil
}

// loadInventory validates persisted quantities and resolves item IDs against
// the equipment catalog. A nonpositive quantity or an ID the catalog does not
// know is a lost item: ToData writes back only what resolved, so the lenient
// path's skip is how an item disappears from a character between two saves.
func loadInventory(items []InventoryItemData, characterID string, policy effectPolicy) ([]InventoryItem, error) {
	inventory := make([]InventoryItem, 0, len(items))

	for i, itemData := range items {
		if itemData.Quantity <= 0 {
			err := rpgerr.NewfWithOpts(rpgerr.CodeInvalidArgument, []rpgerr.Option{
				rpgerr.WithMeta("item_id", itemData.ID),
				rpgerr.WithMeta("index", i),
				rpgerr.WithMeta("quantity", itemData.Quantity),
			}, "inventory item %d (%q) has nonpositive persisted quantity %d", i, itemData.ID, itemData.Quantity)
			if policy == strictEffects {
				return nil, err
			}

			warnDropped(characterID, "inventory item", core.Ref{}, err,
				slog.Int("index", i),
				slog.String("item", itemData.ID),
				slog.Int("quantity", itemData.Quantity))

			continue
		}

		equip, err := equipment.GetByID(itemData.ID)
		if err != nil {
			if policy == strictEffects {
				return nil, rpgerr.Wrapf(err, "inventory item %d (%q) is not in the equipment catalog", i, itemData.ID)
			}

			warnDropped(characterID, "inventory item", core.Ref{}, err,
				slog.Int("index", i), slog.String("item", itemData.ID))

			continue
		}

		inventory = append(inventory, InventoryItem{
			Equipment: equip,
			Quantity:  itemData.Quantity,
		})
	}

	return inventory, nil
}

// loadFeatures reconstitutes persisted features by routing each blob's ref to
// its loader. A blob from another module has no loader here; the lenient path
// skips it silently, and skipping it is what drops it from the next ToData.
func loadFeatures(raw []json.RawMessage, characterID string, policy effectPolicy) ([]features.Feature, error) {
	loaded := make([]features.Feature, 0, len(raw))

	for i, rawFeature := range raw {
		// Peek at the ref to check module
		var peek struct {
			Ref core.Ref `json:"ref"`
		}
		if err := json.Unmarshal(rawFeature, &peek); err != nil {
			if policy == strictEffects {
				return nil, rpgerr.Wrapf(err, "failed to read the ref of feature %d: %s", i, rawFeature)
			}

			// No ref to report: the blob would not parse far enough to have one.
			warnDropped(characterID, "feature", core.Ref{}, err, slog.Int("index", i))

			continue
		}

		// Only dnd5e features have a loader here; another module's feature
		// would need a module registry that does not exist yet.
		if peek.Ref.Module != refs.Module {
			if policy == strictEffects {
				return nil, rpgerr.Newf(rpgerr.CodeInvalidArgument,
					"feature %d has no loader here: module %q, blob %s", i, peek.Ref.Module, rawFeature)
			}

			// Not silently, any more. This build owns no loader for another
			// module's content; the day a module registry exists it routes here.
			warnDropped(characterID, "feature", peek.Ref, errNoModuleLoader,
				slog.Int("index", i), slog.String("module", string(peek.Ref.Module)))

			continue
		}

		feature, err := features.LoadJSON(rawFeature)
		if err != nil {
			if policy == strictEffects {
				return nil, rpgerr.Wrapf(err, "failed to load feature %d: %s", i, rawFeature)
			}

			warnDropped(characterID, "feature", peek.Ref, err, slog.Int("index", i))

			continue
		}

		loaded = append(loaded, feature)
	}

	return loaded, nil
}

// sizeRowPools sizes every pool the character's class rows bring at its
// class level from the row's rule: the saved current is kept, lowered to the
// row's maximum when above it, and a row's pool the save does not hold is
// added full. A saved maximum is never trusted for a row's pool.
func sizeRowPools(char *Character) {
	seen := make(map[classes.Class]bool)
	for _, entry := range char.levels {
		if seen[entry.ClassID] {
			continue
		}
		seen[entry.ClassID] = true

		classLevel := char.ClassLevel(entry.ClassID)
		for _, pool := range classRowPools(entry.ClassID, classLevel) {
			sized := newRowPool(char.id, pool, classLevel)
			if saved, ok := char.resources[pool.Key]; ok {
				if spent := sized.Maximum() - saved.Current(); spent > 0 {
					_ = sized.Use(spent)
				}
			}
			char.resources[pool.Key] = sized
		}
	}
}

// loadResources rebuilds the character's recoverable resources at their
// persisted values. Strict loads reject malformed bounds before construction;
// lenient loads drop those entries rather than allowing a constructor or failed
// Use call to normalize them into valid-looking counts. A rebuilt pool keeps
// no listener on the bus: Character.LongRest and Character.ShortRest tell it
// the rest happened, and it refills by its own data. The save holds no
// refill, so the hit dice pool is built by resources.NewHitDiceResource to
// carry its half-back refill; every other saved pool refills all the way.
func loadResources(
	persisted map[coreResources.ResourceKey]RecoverableResourceData,
	characterID string,
	policy effectPolicy,
) (map[coreResources.ResourceKey]*combat.RecoverableResource, error) {
	loaded := make(map[coreResources.ResourceKey]*combat.RecoverableResource, len(persisted))

	for key, resData := range persisted {
		if err := validatePersistedResource(key, resData); err != nil {
			if policy == strictEffects {
				return nil, err
			}
			// The lenient loader keeps its forgiving policy by dropping the
			// malformed entry. It must not feed bad bounds to constructors whose
			// clamping/failed Use path would turn them into valid-looking counts.
			warnDropped(characterID, "resource", core.Ref{}, err, slog.String("resource", string(key)))

			continue
		}

		// The one pool named by key where pools are built: the save holds no
		// refill, and hit dice come back half, at least one. This case goes
		// when hit dice come from a class row (rpg-project#1947, the next
		// slice), as the monk's ki does.
		var resource *combat.RecoverableResource
		if key == resources.HitDice {
			resource = resources.NewHitDiceResource(resources.HitDiceResourceConfig{
				CharacterID: characterID,
				Level:       resData.Maximum,
			})
		} else {
			resource = combat.NewRecoverableResource(combat.RecoverableResourceConfig{
				ID:          string(key),
				Maximum:     resData.Maximum,
				CharacterID: characterID,
				ResetType:   resData.ResetType,
			})
		}

		if resData.Current != resData.Maximum {
			deficit := resData.Maximum - resData.Current
			if err := resource.Use(deficit); err != nil {
				// Bounds were validated above, so reaching this is an internal
				// disagreement between validation and the resource primitive.
				return nil, rpgerr.Wrapf(err, "failed to restore resource %s", key)
			}
		}

		loaded[key] = resource
	}

	return loaded, nil
}

func validatePersistedResource(
	key coreResources.ResourceKey, data RecoverableResourceData,
) error {
	if data.Current < 0 || data.Maximum < 0 {
		return rpgerr.Newf(rpgerr.CodeInvalidArgument,
			"resource %s has negative persisted bounds: current=%d maximum=%d",
			key, data.Current, data.Maximum)
	}
	if data.Current > data.Maximum {
		return rpgerr.Newf(rpgerr.CodeInvalidArgument,
			"resource %s persisted current %d exceeds maximum %d",
			key, data.Current, data.Maximum)
	}
	return nil
}

// ErrHoldsCondition is wrapped by a strict load of a sheet saved with a
// "conditions" key ([Data.UnmarshalJSON]): a character holds statuses, and nothing
// reads a condition blob any more. The error names the first blob's ref.
var ErrHoldsCondition = errors.New("a character holds statuses, not conditions")

// refuseConditions fails a strict load of a sheet holding any condition
// blob, naming the first one's ref, and has a lenient load drop each with a
// warning.
func refuseConditions(raw []json.RawMessage, characterID string, policy effectPolicy) error {
	for i, blob := range raw {
		ref := peekEffectRef(blob)
		if policy == strictEffects {
			if ref.ID == "" {
				return rpgerr.Wrapf(ErrHoldsCondition, "character %s holds an unreadable condition %d", characterID, i)
			}
			return rpgerr.Wrapf(ErrHoldsCondition, "character %s holds condition %d (%s)", characterID, i, ref.String())
		}
		warnDropped(characterID, "condition", ref, ErrHoldsCondition, slog.Int("index", i))
	}
	return nil
}

// peekEffectRef reads the ref a blob that did not load names, for the warning
// that says what was dropped. It returns the zero Ref for a blob that has none
// rather than an error: the only thing a missing ref costs is the warning's
// attribution.
func peekEffectRef(raw json.RawMessage) core.Ref {
	var peek struct {
		Ref core.Ref `json:"ref"`
	}
	if err := json.Unmarshal(raw, &peek); err != nil {
		return core.Ref{}
	}

	return peek.Ref
}

// errNoModuleLoader names the one lenient drop that is not a failure to read
// anything — the blob parsed, and this build simply owns no loader for the
// module it names.
var errNoModuleLoader = errors.New("no loader here for another module's content")

// warnDropped is the one place a lenient load says out loud what it threw away.
//
// A lenient load exists so a character carrying a blob this build cannot read
// still enters play: refusing would put one unreadable condition between a
// player and the game. But dropping in SILENCE is how a monk fought at base AC
// for the life of a character with nobody able to see why, so the drop is loud.
// Lenient must not mean invisible.
//
// A warning log is the whole of it, deliberately. Getting this data out
// cleanly — a report on the loader, riding an entry's output, reaching the
// combat log, carrying an error code when this is a real game — is a NAMED
// SHELF in the game-context design, carved when the structure exists rather
// than guessed at now. Until then these lines mark every site that shelf will
// serve, which is worth more than a shape invented early.
//
// THE REF IS OMITTED when the blob would not parse far enough to have one, and
// its absence is the fact: a blob too broken to name itself is a different and
// worse thing than one naming something unknown. A placeholder would read like
// a ref that exists.
//
// This is the toolkit's first deliberate log line. slog to the default logger
// is the standard library's own convention and adds no API, no config field and
// no seam to unpick later; a host that wants these somewhere else calls
// slog.SetDefault. If a different norm is wanted, this is the place it changes.
func warnDropped(characterID, kind string, ref core.Ref, reason error, extra ...slog.Attr) {
	attrs := []any{
		slog.String("character", characterID),
		slog.String("dropped", kind),
		slog.Any("reason", reason),
	}
	if ref != (core.Ref{}) {
		attrs = append(attrs, slog.String("ref", ref.String()))
	}
	for _, attr := range extra {
		attrs = append(attrs, attr)
	}

	slog.Warn("dnd5e/character: lenient load dropped a persisted entry", attrs...)
}

// parseSpellRefs turns persisted known-spell strings back into content refs.
//
// It refuses anything that is not a spell ref of this module: a malformed
// string, or a ref pointing at some other kind of content. Both mean the sheet
// says something this build cannot act on, and the honest answer is to say so
// rather than to hand back a shorter list nobody asked for.
func parseSpellRefs(stored []string, role string) ([]*core.Ref, error) {
	if len(stored) == 0 {
		return nil, nil
	}
	out := make([]*core.Ref, 0, len(stored))
	seen := make(map[core.ID]struct{}, len(stored))
	for _, raw := range stored {
		ref, err := core.ParseString(raw)
		if err != nil {
			return nil, rpgerr.Wrapf(err, "unreadable %s %q", role, raw)
		}
		if ref.Module != refs.Module || ref.Type != refs.TypeSpells {
			return nil, rpgerr.Newf(rpgerr.CodeInvalidArgument,
				"%s %q is not a spell ref", role, raw)
		}
		// A duplicate is a corrupted record, and is refused rather than
		// repaired — the same discipline the two checks above already apply.
		//
		// Nothing can legally write one: creation takes each spell once and
		// [Character.Advance] refuses a spell the character already knows. So a
		// list holding one is evidence that a level was taken wrongly, and
		// silently collapsing it to a set would erase that evidence while
		// leaving the record that produced it in place — a sheet that reads
		// correct and a history that is not. The record is append-only and
		// cannot be corrected anyway, so there is nothing to repair it TO.
		if _, had := seen[ref.ID]; had {
			return nil, rpgerr.NewfWithOpts(rpgerr.CodeInvalidArgument, []rpgerr.Option{
				rpgerr.WithMeta("role", role),
				rpgerr.WithMeta("spell", string(ref.ID)),
			}, "%s %q appears twice; a character knows a spell once", role, ref.ID)
		}
		seen[ref.ID] = struct{}{}

		out = append(out, ref)
	}
	return out, nil
}
