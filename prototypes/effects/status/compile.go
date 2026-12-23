package status

import (
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
)

// hole finds the "$name" holes in a status as it is written.
var hole = regexp.MustCompile(`"\$(\w+)"`)

// written is a status as it sits in a book, holes and all: just enough of
// it to check what it says about the other statuses in the book.
type written struct {
	Resources map[string]any `json:"resources"`
	Ends      []struct {
		On   []string         `json:"on"`
		When []map[string]any `json:"when"`
	} `json:"ends"`
	Effects []struct {
		On    []string         `json:"on"`
		From  string           `json:"from"`
		When  []map[string]any `json:"when"`
		Drain map[string]any   `json:"drain"`
		Fill  map[string]any   `json:"fill"`
		Do    []map[string]any `json:"do"`
	} `json:"effects"`
}

// Compile checks b as a whole: everything one status says about another,
// which no status can be checked for alone. It returns every problem it
// finds, in order of status name, and nothing when the book is sound.
//
// It finds: a "from", an "apply" or an "end" that names a status not in the
// book; a drain, fill or when under "from" that names a resource the other
// status does not have; an "apply" whose "with" leaves one of the given
// status's holes empty, or fills one it does not have; an "offer" or a
// "save" whose answer no effect of the same status listens for; and an
// "offer" whose cost names a status or a resource that is not there.
func (b Book) Compile() []error {
	all := map[string]written{}
	var problems []error
	for _, name := range slices.Sorted(maps.Keys(b)) {
		var w written
		if err := json.Unmarshal(b[name], &w); err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", name, err))
		}
		all[name] = w
	}
	for _, name := range slices.Sorted(maps.Keys(b)) {
		bad := func(format string, args ...any) {
			problems = append(problems, fmt.Errorf("%s: "+format, append([]any{name}, args...)...))
		}
		w := all[name]
		for i, effect := range w.Effects {
			pool := w.Resources
			if effect.From != "" {
				other, ok := all[effect.From]
				if !ok {
					bad("effect %d works from %q, which is not in the book", i, effect.From)
					continue
				}
				pool = other.Resources
				for _, when := range effect.When {
					for _, fact := range slices.Sorted(maps.Keys(when)) {
						_, own := w.Resources[fact]
						if _, theirs := pool[fact]; !facets[mechanics.Facet(fact)] && !own && !theirs {
							bad("effect %d: unknown fact %q", i, fact)
						}
					}
				}
				for _, change := range []map[string]any{effect.Drain, effect.Fill} {
					for _, resource := range slices.Sorted(maps.Keys(change)) {
						if _, ok := pool[resource]; !ok {
							bad("effect %d uses %q, which %q does not have", i, resource, effect.From)
						}
					}
				}
			}
			for _, do := range effect.Do {
				target, _ := do["status"].(string)
				switch do["kind"] {
				case "apply":
					if _, ok := b[target]; !ok {
						bad("effect %d applies %q, which is not in the book", i, target)
						continue
					}
					with, _ := do["with"].(map[string]any)
					wants := map[string]bool{}
					for _, m := range hole.FindAllSubmatch(b[target], -1) {
						wants[string(m[1])] = true
					}
					delete(wants, "giver") // filled by whoever carries the apply out
					for _, h := range slices.Sorted(maps.Keys(wants)) {
						if _, ok := with[h]; !ok {
							bad("effect %d applies %q and leaves its $%s empty", i, target, h)
						}
					}
					for _, h := range slices.Sorted(maps.Keys(with)) {
						if !wants[h] {
							bad("effect %d applies %q with %q, which it has no hole for", i, target, h)
						}
					}
				case "end":
					if _, ok := b[target]; !ok && target != "" && !strings.HasPrefix(target, "$") {
						bad("effect %d ends %q, which is not in the book", i, target)
					}
				case "save":
					if w.answers("save_result", do["for"], "", "") < 0 {
						bad("effect %d asks for a save for %q, and nothing here listens for the result", i, do["for"])
					}
				case "roll":
					if w.answers("roll_result", do["for"], "", "") < 0 {
						bad("effect %d asks for a roll for %q, and nothing here listens for the result", i, do["for"])
					}
				case "offer":
					if w.answers("choice", do["for"], "choice", "yes") < 0 {
						bad("effect %d offers %q, and nothing here listens for a yes", i, do["for"])
						continue
					}
					costs, _ := do["costs"].(map[string]any)
					for _, from := range slices.Sorted(maps.Keys(costs)) {
						other, ok := all[from]
						if !ok {
							bad("effect %d offers %q at a cost from %q, which is not in the book", i, do["for"], from)
							continue
						}
						amounts, _ := costs[from].(map[string]any)
						for _, resource := range slices.Sorted(maps.Keys(amounts)) {
							if _, ok := other.Resources[resource]; !ok {
								bad("effect %d offers %q for %q, which %q does not have", i, do["for"], resource, from)
							}
						}
					}
				}
			}
		}
	}
	return problems
}

// answers is the index of the first effect of w (or, past the last effect,
// an ending) on the event on, with a
// when whose "for" allows what and, if fact is given, whose fact allows
// value. It is -1 when there is none.
func (w written) answers(on string, what any, fact, value string) int {
	allows := func(when map[string]any, key string, want any) bool {
		values, _ := when[key].([]any)
		return slices.Contains(values, want)
	}
	for _, ending := range w.Ends {
		if !slices.Contains(ending.On, on) {
			continue
		}
		for _, when := range ending.When {
			if allows(when, "for", what) && (fact == "" || allows(when, fact, value)) {
				return len(w.Effects) // an ending answers it
			}
		}
	}
	for i, effect := range w.Effects {
		if !slices.Contains(effect.On, on) {
			continue
		}
		for _, when := range effect.When {
			if allows(when, "for", what) && (fact == "" || allows(when, fact, value)) {
				return i
			}
		}
	}
	return -1
}
