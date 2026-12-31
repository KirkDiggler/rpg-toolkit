// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package languages_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
)

// SecretLanguagesSuite holds that the secret languages a class row gives are
// known languages that no "choose a language" list offers.
type SecretLanguagesSuite struct {
	suite.Suite
}

func TestSecretLanguagesSuite(t *testing.T) {
	suite.Run(t, new(SecretLanguagesSuite))
}

func (s *SecretLanguagesSuite) TestSecretLanguagesAreKnownAndNamedButNeverOffered() {
	for _, tc := range []struct {
		lang languages.Language
		name string
	}{
		{languages.ThievesCant, "Thieves' Cant"},
		{languages.Druidic, "Druidic"},
	} {
		s.Run(string(tc.lang), func() {
			got, err := languages.GetByID(string(tc.lang))
			s.Require().NoError(err, "it is in All")
			s.Equal(tc.lang, got)
			s.Equal(tc.name, languages.Display(tc.lang))
			s.NotContains(languages.StandardLanguages(), tc.lang)
			s.NotContains(languages.ExoticLanguages(), tc.lang)
			s.NotContains(languages.Pickable(), tc.lang)
			s.False(languages.IsPickable(tc.lang), "only a grant gives it")
		})
	}
}

func (s *SecretLanguagesSuite) TestAPickMayChooseEveryStandardAndExoticLanguage() {
	want := append(languages.StandardLanguages(), languages.ExoticLanguages()...)

	s.Equal(want, languages.Pickable())
	for _, lang := range want {
		s.True(languages.IsPickable(lang), lang)
	}
	s.False(languages.IsPickable("not-a-language"))
}
