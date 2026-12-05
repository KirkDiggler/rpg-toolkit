// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// tableDecider is tableplay's Decider over the encounter's door
// (rpg-project#1560): before a guard keeps, the table asks the guard's own
// machine how he plays, by [encounter.Encounter.AnswerNow] under the `table`
// key, rolled with the session's own dice (the verb's, the same stream the
// rolls come from, so a replay of the same save picks the same ways).
//
// A GUARD WITH NO ANSWER PLAYS best-two, as every guard has since the table
// began: no `table` rows, or none eligible, is [encounter.ErrNoAnswer] and
// nothing more. A way the table does not know is NOT replaced: tableplay
// refuses it (ErrUnknownWay) and the player's move ends with its sentence, so
// an authoring mistake is never hidden by a quiet fallback.
//
// Asking tells nobody. The door writes one record-only `answered` beat; no
// seat's, witness's or friend's story or view holds it.
type tableDecider struct {
	enc  *encounter.Encounter
	dice *diceSeam
}

var _ tableplay.Decider = tableDecider{}

// Way asks the guard's machine. Only a way is read from the answer.
func (d tableDecider) Way(_ context.Context, in *tableplay.WayAsk) (tableplay.Way, error) {
	out, err := d.enc.AnswerNow(&encounter.AnswerNowInput{
		Creature: encounter.MemberID(in.Member), Key: encounter.AnswerTable, Die: d.dice,
		// THE NUMBERS IN THE OPEN AT THE TABLE, as the table handed them for THIS ask
		// (pot, stake; tableplay.HandedNumbers), for a row's `number` condition.
		Numbers: in.Numbers,
	})
	if errors.Is(err, encounter.ErrNoAnswer) {
		return tableplay.WayBestTwo, nil
	}
	if err != nil {
		return "", fmt.Errorf("guard %s is asked how he plays: %w", in.Member, err)
	}
	if out.Value == "" {
		return tableplay.WayBestTwo, nil
	}

	return tableplay.Way(out.Value), nil
}
