package character

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/backgrounds"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
)

// newLevel1Bard finalizes a level-1 bard with Charisma 16, so the inspiration
// pool is three.
func newLevel1Bard(t *testing.T) *Character {
	t.Helper()

	draft, err := NewDraft(&DraftConfig{ID: "bard-draft", PlayerID: "player-1"})
	require.NoError(t, err)
	require.NoError(t, draft.SetName(&SetNameInput{Name: "Scanlan"}))
	require.NoError(t, draft.SetRace(&SetRaceInput{
		RaceID:  races.Human,
		Choices: RaceChoices{Languages: []languages.Language{languages.Dwarvish}},
	}))
	require.NoError(t, draft.SetClass(&SetClassInput{
		ClassID: classes.Bard,
		Choices: ClassChoices{
			Skills:   []skills.Skill{skills.Performance, skills.Persuasion, skills.Deception},
			Tools:    []shared.SelectionID{"lute", "flute", "drum"},
			Cantrips: []shared.SelectionID{spells.TrueStrike, spells.ViciousMockery},
			Spells: []spells.Spell{
				spells.Bane, spells.Thunderwave, spells.DissonantWhispers, spells.Command,
			},
			Equipment: []EquipmentChoiceSelection{
				{ChoiceID: choices.BardWeaponsPrimary, OptionID: choices.BardWeaponRapier},
				{ChoiceID: choices.BardPack, OptionID: choices.BardPackDiplomat},
				{ChoiceID: choices.BardInstrument, OptionID: choices.BardInstrumentLute},
			},
		},
	}))
	require.NoError(t, draft.SetBackground(&SetBackgroundInput{BackgroundID: backgrounds.Hermit}))
	require.NoError(t, draft.SetAbilityScores(&SetAbilityScoresInput{
		Scores: shared.AbilityScores{
			abilities.STR: 8, abilities.DEX: 14, abilities.CON: 13,
			abilities.INT: 10, abilities.WIS: 12, abilities.CHA: 16,
		},
		Method: "standard-array",
	}))

	char, err := draft.ToCharacter(context.Background(), "bard-1", events.NewEventBus())
	require.NoError(t, err)
	return char
}

// TestABardProjectsAStatusView is the walk finding, at its source: the bard's
// status was unavailable in the dungeon and their equipment did not render.
//
// THE WHOLE VIEW IS REFUSED OR NONE OF IT IS. This projection validates every
// feature's reported resource against a closed catalog and returns an error
// when one is outside it, so a single missing arm does not hide one pool — it
// removes the panel. Bardic Inspiration reported the pool it owns, the catalog
// had never heard of it, and every player looking at that bard saw nothing.
func TestABardProjectsAStatusView(t *testing.T) {
	char := newLevel1Bard(t)

	out, err := char.StatusView(&StatusViewInput{})

	require.NoError(t, err, "a bard's status must project like anybody else's")
	require.NotNil(t, out.View)
	require.Equal(t, 1, out.View.Level)
}

// TestTheBardsStatusCarriesTheInspirationPool — the pool the panel shows, with
// the name the rulebook authors.
func TestTheBardsStatusCarriesTheInspirationPool(t *testing.T) {
	out, err := newLevel1Bard(t).StatusView(&StatusViewInput{})
	require.NoError(t, err)

	byKey := map[coreResources.ResourceKey]ResourceView{}
	for _, resource := range out.View.Resources {
		byKey[resource.Key] = resource
	}

	inspiration, ok := byKey[resources.Inspiration]
	require.True(t, ok, "the bard's own pool is in the view")
	require.Equal(t, "Bardic Inspiration", inspiration.Name)
	require.Equal(t, 3, inspiration.Current, "Charisma 16 is a +3 modifier")
	require.Equal(t, 3, inspiration.Maximum)

	spellSlots, ok := byKey[resources.SpellSlotLevel1]
	require.True(t, ok, "the canonical spell-slot pool is in the generic resource view")
	require.Equal(t, "1st-level Spell Slots", spellSlots.Name)
	require.Equal(t, 2, spellSlots.Current)
	require.Equal(t, 2, spellSlots.Maximum)

	hitDice, ok := byKey[resources.HitDice]
	require.True(t, ok, "and the hit dice every character carries")
	require.Equal(t, 1, hitDice.Maximum)
}

// TestTheBardsFeatureNamesItsOwnPool — the feature reports the resource it
// spends, which is what the two catalogs have to agree about.
func TestTheBardsFeatureNamesItsOwnPool(t *testing.T) {
	out, err := newLevel1Bard(t).StatusView(&StatusViewInput{})
	require.NoError(t, err)

	var found bool
	for _, feature := range out.View.Features {
		if feature.Ref.String() != refs.Features.BardicInspiration().String() {
			continue
		}
		found = true
		require.Equal(t, "Bardic Inspiration", feature.Name)
		require.NotNil(t, feature.ResourceKey)
		require.Equal(t, resources.Inspiration, *feature.ResourceKey)
	}
	require.True(t, found, "the bard's one feature is in the view")
}

// TestTheBardsEquipmentProjectsToo. The walk reported the status panel
// unavailable AND no equipment; equipment has no per-class catalog of its own,
// so the second symptom was the first one's shadow. Pinned here so the pair is
// checked together rather than assumed.
func TestTheBardsEquipmentProjectsToo(t *testing.T) {
	view := newLevel1Bard(t).EquipmentView()

	require.NotNil(t, view)
	require.NotEmpty(t, view.Items, "a bard finalizes carrying what they chose")
}

// TestEveryFeatureWithAPoolNamesAPoolItsClassesRowsBring is the pin
// that would have caught this before the walk did.
//
// featureResourceCatalog answers "which class does this feature's pool belong
// to". The status view allows a held pool when the rulebook gives it to the
// character ([Character.poolsTheRulebookGives], read from the rows through
// buildClassResources). No feature owns a resource inside the feature object:
// Rage, Second Wind, Action Surge, Ki, Inspiration and the cleric's Warding
// Flare and Wrath of the Storm uses all live on the Character. So each pool a
// feature reports must be one its class's rows, or its subclass's, bring, or
// the feature would report a pool the sheet is never given.
func TestEveryFeatureWithAPoolNamesAPoolItsClassesRowsBring(t *testing.T) {
	for _, feature := range []struct {
		ref *core.Ref
		sub classes.Subclass
	}{
		{refs.Features.Rage(), ""},
		{refs.Features.SecondWind(), ""},
		{refs.Features.FlurryOfBlows(), ""},
		{refs.Features.PatientDefense(), ""},
		{refs.Features.StepOfTheWind(), ""},
		{refs.Features.BardicInspiration(), ""},
		{refs.Features.ActionSurge(), ""},
		{refs.Features.WardingFlare(), classes.LightDomain},
		{refs.Features.WrathOfTheStorm(), classes.TempestDomain},
	} {
		class, key, known := featureResourceCatalog(*feature.ref)
		require.True(t, known, "%s has no class/pool row", feature.ref)

		name, named := resources.DisplayName(key)
		require.True(t, named, "%s has no display name", key)
		require.NotEmpty(t, name)

		brought := false
		for _, pool := range classes.GetPoolsForClassAndSubclass(class, feature.sub, 2) {
			if pool.Key == key {
				brought = true
			}
		}
		require.True(t, brought, "%s spends %s, which a level 2 %s %s's rows bring", feature.ref, key, feature.sub, class)
	}
}
