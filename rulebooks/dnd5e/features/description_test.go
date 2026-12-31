package features

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// notInPlay opens the words of a feature that can be held, and even
// activated, but does not deliver what it is for yet: the rulebook's one
// convention for it (Blessing of the Trickster's "Not yet implemented. Will
// grant …"). The sentence after it says what the feature will do and what
// activating it does today; the whole of it is deleted with the repair.
const notInPlay = "Not yet implemented. "

// notInPlayFeatures are features that spend a resource without delivering
// their benefit. Each entry names the defect that lifts it.
var notInPlayFeatures = map[string]string{
	refs.Features.DeflectMissiles().ID: "toolkit#1992: the reduction and throw events have no consumer",
	refs.Features.FlurryOfBlows().ID:   "rpg-project#2060: no action spends the flurry strikes it banks",
	// Its activation is refused; mechanics wait for the player-facing
	// Stealth workflow, and no issue is filed for it.
	refs.Features.BlessingOfTheTrickster().ID: "the Stealth workflow: activation is refused",
}

// loadableFeatureRefs reflects over the refs namespace and keeps every ref the
// feature factory can build, so a feature added to refs and the factory without
// prose is caught by the loop below.
func loadableFeatureRefs(t *testing.T) []*core.Ref {
	t.Helper()
	var loadable []*core.Ref
	namespace := reflect.ValueOf(refs.Features)
	for i := 0; i < namespace.NumMethod(); i++ {
		ref, ok := namespace.Method(i).Call(nil)[0].Interface().(*core.Ref)
		if !ok || ref == nil {
			continue
		}
		if _, err := CreateFromRef(&CreateFromRefInput{Ref: ref.String(), Config: json.RawMessage(`{}`), CharacterID: "owner"}); err == nil {
			loadable = append(loadable, ref)
		}
	}
	require.NotEmpty(t, loadable)
	return loadable
}

func TestEveryLoadableFeatureDescribesItself(t *testing.T) {
	for _, ref := range loadableFeatureRefs(t) {
		t.Run(ref.ID, func(t *testing.T) {
			out, err := CreateFromRef(&CreateFromRefInput{Ref: ref.String(), Config: json.RawMessage(`{}`), CharacterID: "owner"})
			require.NoError(t, err)
			encoded, err := out.Feature.ToJSON()
			require.NoError(t, err)
			loaded, err := LoadJSON(encoded)
			require.NoError(t, err)
			require.NotEmpty(t, loaded.Description())
			require.Equal(t, out.Feature.Description(), loaded.Description())
			_, listed := notInPlayFeatures[ref.ID]
			require.Equal(t, listed, strings.HasPrefix(loaded.Description(), notInPlay),
				"a feature says it is not in play exactly when it is listed in notInPlayFeatures: %q", loaded.Description())
		})
	}
}

// A feature not in play says so and then says what it will do: the card is
// never empty and never reads as a working feature. Remove an entry with its
// repair.
func TestNotInPlayFeaturesSaySo(t *testing.T) {
	for id, issue := range notInPlayFeatures {
		out, err := CreateFromRef(&CreateFromRefInput{Ref: "dnd5e:features:" + id, Config: json.RawMessage(`{}`), CharacterID: "owner"})
		require.NoError(t, err, issue)
		words := out.Feature.Description()
		require.True(t, strings.HasPrefix(words, notInPlay), "%s (%s) reads as working: %q", id, issue, words)
		require.Greater(t, len(words), len(notInPlay), "%s says what it will do", id)
	}
}
