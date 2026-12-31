// Package languages provides D&D 5e language constants and utilities
package languages

import (
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
)

// Language represents a D&D 5e language
type Language = shared.SelectionID

// Standard languages that most characters can learn
const (
	Invalid  Language = "invalid" // Invalid or unknown language
	Common   Language = "common"
	Dwarvish Language = "dwarvish"
	Elvish   Language = "elvish"
	Giant    Language = "giant"
	Gnomish  Language = "gnomish"
	Goblin   Language = "goblin"
	Halfling Language = "halfling"
	Orc      Language = "orc"
)

// Exotic languages that typically require special circumstances to learn
const (
	Abyssal     Language = "abyssal"
	Celestial   Language = "celestial"
	Draconic    Language = "draconic"
	DeepSpeech  Language = "deep-speech"
	Infernal    Language = "infernal"
	Primordial  Language = "primordial"
	Sylvan      Language = "sylvan"
	Undercommon Language = "undercommon"
)

// Secret languages known only to specific classes or groups. Only a grant
// gives one (a class row); no language pick may choose it (see Pickable).
const (
	ThievesCant Language = "thieves-cant" // Secret rogue language of signs, symbols, and slang
	Druidic     Language = "druidic"      // Secret druid language, known from the druid's level 1 row
)

// All contains all languages mapped by ID for O(1) lookup
var All = map[string]Language{
	"common":       Common,
	"dwarvish":     Dwarvish,
	"elvish":       Elvish,
	"giant":        Giant,
	"gnomish":      Gnomish,
	"goblin":       Goblin,
	"halfling":     Halfling,
	"orc":          Orc,
	"abyssal":      Abyssal,
	"celestial":    Celestial,
	"draconic":     Draconic,
	"deep-speech":  DeepSpeech,
	"infernal":     Infernal,
	"primordial":   Primordial,
	"sylvan":       Sylvan,
	"undercommon":  Undercommon,
	"thieves-cant": ThievesCant,
	"druidic":      Druidic,
}

// StandardLanguages returns all standard languages
func StandardLanguages() []Language {
	return []Language{
		Common,
		Dwarvish,
		Elvish,
		Giant,
		Gnomish,
		Goblin,
		Halfling,
		Orc,
	}
}

// ExoticLanguages returns all exotic languages
func ExoticLanguages() []Language {
	return []Language{
		Abyssal,
		Celestial,
		Draconic,
		DeepSpeech,
		Infernal,
		Primordial,
		Sylvan,
		Undercommon,
	}
}

// Pickable returns every language a language pick may choose: the standard
// languages, then the exotic ones. A secret language (Thieves' Cant,
// Druidic) is not among them: only a grant gives it, never a pick.
func Pickable() []Language {
	return append(StandardLanguages(), ExoticLanguages()...)
}

// IsPickable reports whether a language pick may choose lang: true for a
// standard or exotic language, false for a secret one or an unknown id.
func IsPickable(lang Language) bool {
	return IsStandard(lang) || IsExotic(lang)
}

// GetByID returns a language by its ID
func GetByID(id string) (Language, error) {
	lang, ok := All[id]
	if !ok {
		validLanguages := make([]string, 0, len(All))
		for k := range All {
			validLanguages = append(validLanguages, k)
		}
		return "", rpgerr.New(rpgerr.CodeInvalidArgument, "invalid language",
			rpgerr.WithMeta("provided", id),
			rpgerr.WithMeta("valid_options", validLanguages))
	}
	return lang, nil
}

// IsStandard returns true if the language is a standard language
func IsStandard(lang Language) bool {
	switch lang {
	case Common, Dwarvish, Elvish, Giant, Gnomish, Goblin, Halfling, Orc:
		return true
	default:
		return false
	}
}

// IsExotic returns true if the language is an exotic language
func IsExotic(lang Language) bool {
	switch lang {
	case Abyssal, Celestial, Draconic, DeepSpeech, Infernal, Primordial, Sylvan, Undercommon:
		return true
	default:
		return false
	}
}

// Display returns the human-readable name of the language
func Display(l Language) string {
	switch l {
	case Common:
		return "Common"
	case Dwarvish:
		return "Dwarvish"
	case Elvish:
		return "Elvish"
	case Giant:
		return "Giant"
	case Gnomish:
		return "Gnomish"
	case Goblin:
		return "Goblin"
	case Halfling:
		return "Halfling"
	case Orc:
		return "Orc"
	case Abyssal:
		return "Abyssal"
	case Celestial:
		return "Celestial"
	case Draconic:
		return "Draconic"
	case DeepSpeech:
		return "Deep Speech"
	case Infernal:
		return "Infernal"
	case Primordial:
		return "Primordial"
	case Sylvan:
		return "Sylvan"
	case Undercommon:
		return "Undercommon"
	case ThievesCant:
		return "Thieves' Cant"
	case Druidic:
		return "Druidic"
	default:
		return l
	}
}
