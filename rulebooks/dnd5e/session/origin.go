// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"fmt"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// WHERE A HELD STATUS'S FACT CAME FROM (rpg-project#1932). The courier hands
// a status's origin typed ([status.Origin], kind and id apart); the
// encounter's record carries it as text ("ref:dnd5e:spells:bless"); the
// host is handed it as two strings, kind and id, so nothing past the session
// parses it.

// originText is o in the encounter record's text form ([status.Origin]'s
// String, "ref:dnd5e:spells:bless"), or "" when none was recorded.
func originText(o status.Origin) string {
	if o == (status.Origin{}) {
		return ""
	}
	return o.String()
}

// originParts is a record's origin text as its kind and id, the text form
// [originText] writes: a kind never holds ":", so the first one ends it.
// Empty text is no origin. A beat read back is checked where it is decoded
// ([decodeOrigin]); this reads only text the session itself wrote.
func originParts(text string) (kind, id string) {
	if text == "" {
		return "", ""
	}
	kind, id, _ = strings.Cut(text, ":")
	return kind, id
}

// originTextOf is kind and id back in the record's text form, "" when
// there is none.
func originTextOf(kind, id string) string {
	if kind == "" && id == "" {
		return ""
	}
	return kind + ":" + id
}

// recordedOrigin is a persisted beat's origin text as its kind and id,
// read strictly ([decodeOrigin]). Empty text is no origin; text that is not
// an origin is a corrupted record, an error, never words passed on.
func recordedOrigin(text string) (kind, id string, err error) {
	if text == "" {
		return "", "", nil
	}
	kind, id, ok := decodeOrigin(text)
	if !ok {
		return "", "", fmt.Errorf("origin %q is not an origin", text)
	}
	return kind, id, nil
}

// decodeOrigin reads a recorded origin's text strictly
// ([status.ParseOrigin]): false for text that is not an origin.
func decodeOrigin(text string) (kind, id string, ok bool) {
	o, err := status.ParseOrigin(text)
	if err != nil {
		return "", "", false
	}
	return string(o.Kind), o.ID, true
}

// reactionRefOf is an offer's identity as a reaction row and a window name
// it: the offering status, and what it came from as kind and id.
func reactionRefOf(offer resolution.Offer) ReactionRef {
	return ReactionRef{Ref: offer.Ref.String(), Name: offer.Name,
		OriginKind: string(offer.Origin.Kind), OriginID: offer.Origin.ID}
}
