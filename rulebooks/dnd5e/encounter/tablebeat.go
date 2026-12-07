// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/play/record"
)

// tablebeat.go is THE RECORD CARRIES ITS OWN SYMBOLS (rpg-project#674).
//
// An [BeatAnswered] beat names its rows by index: the entry that fired and a
// verdict for every row of the key. An index means nothing without the table
// it indexes, and the operator's ruling is that the record should read like a
// binary with its debug symbols loaded — no trip to the file to see what
// "entry 2" was. So the table itself rides in the record, as a [BeatTable]
// beat, ONCE: written immediately before the first `answered` a creature
// makes on a key, and again only when the table it would describe differs
// from the one it last described.
//
// THE MEMBER REMEMBERS WHAT IT LAST DESCRIBED as a hash per scope
// ([memberRecord.TableHash], persisted as [MemberData.TableHash]), so a
// reloaded encounter does not describe a table the record already holds, and
// a table edited in the studio and played again is described exactly once
// more.
//
// RECORD ONLY. A table is debug, not an act: the session's act-family table
// lists it record-only, so it never folds into what a player is shown.
//
// Rejected (#674): row text copied into every `answered` (duplication, and it
// cannot show the rows that did not fire), and a debug RPC that returns the
// tables (a second owner for a fact the record can carry; a replayed record
// file would lose its symbols).

// BeatTable is the "beat" value of the story beat that describes a
// creature's table for one key: every row as authored, and the temperament
// that loads it. Read beside [BeatAnswered], which names those rows by index.
//
// EXPORTED BECAUSE A DECODER READS IT, [BeatAnswered]'s reason.
const BeatTable = "table"

// tableScope is the name a creature's described table goes by in
// [memberRecord.TableHash]: the key alone for the creature's own table, and
// the option and key for a spoken option's rows — two options on one
// creature carry different rows under the same verdict key, and one hash for
// both would describe each afresh every time the other was answered.
func tableScope(option string, key AnswerKey) string {
	if option == "" {
		return string(key)
	}

	return option + "/" + string(key)
}

// describeTable appends the [BeatTable] for this creature's rows under this
// scope when the table it would describe differs from the one it last
// described, and remembers the new one. A table already described is
// silence.
//
// NO AUDIENCE, the behaviour records' (rpg-project#933): the table is the
// creature's own debug symbols — the line it answers, the verdict key and
// every row's fact — which no member perceives by looking at it. Replay and
// the record's readers of the whole log still have it; no member's story
// does, and the session folds no act from it.
func (e *Encounter) describeTable(
	creature MemberID, option string, key AnswerKey, rows []Answer, temper Temper, at uint64,
) error {
	return e.describeTableFrom(creature, option, key, rows, temper, at, nil)
}

// describeTableFrom is [Encounter.describeTable] for rows joined from several
// runs, each by a routine's state: the beat also says which run is which, but
// only when a state named a list, so a creature whose states name none writes
// the beat it always wrote. A change in the joined rows (the state moved to
// another list) is a new hash and so a new beat, which the answers after it
// index.
func (e *Encounter) describeTableFrom(
	creature MemberID, option string, key AnswerKey, rows []Answer, temper Temper, at uint64, sources []answerSource,
) error {
	m, ok := e.members[creature]
	if !ok {
		return fmt.Errorf("table beat: creature %q: %w", creature, ErrNotMember)
	}

	body := tableBeatBody(creature, option, key, rows, temper)
	if lists := listsOf(sources); lists != nil {
		body["lists"] = lists
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("table beat: marshal: %w", err)
	}
	sum := sha256.Sum256(payload)
	hash := hex.EncodeToString(sum[:])
	scope := tableScope(option, key)
	if m.TableHash[scope] == hash {
		return nil
	}

	if _, err := e.appendBeat(&record.AppendInput{
		At:       at,
		Audience: nil,
		Tags:     map[string]string{"tag": BeatTable},
		Payload:  payload,
	}); err != nil {
		return fmt.Errorf("table beat: %w", err)
	}
	if m.TableHash == nil {
		m.TableHash = map[string]string{}
	}
	m.TableHash[scope] = hash

	return nil
}

// tableBeatBody is the [BeatTable] payload: the creature, the option (empty
// for its own table), the key, the temperament word and the percent it loads
// each word with, and every row as authored.
//
// EVERY FIELD IS WRITTEN UNCONDITIONALLY, the `answered` beat's rule, so a
// reader never gets a third state out of an absent key.
func tableBeatBody(
	creature MemberID, option string, key AnswerKey, rows []Answer, temper Temper,
) map[string]interface{} {
	return map[string]interface{}{
		"beat":     BeatTable,
		"creature": string(creature),
		"option":   option,
		"key":      string(key),
		"temper":   temper.Word,
		"percents": temperPercents(temper),
		"rows":     tableRows(rows),
	}
}

// tableRows is every row of one level as authored, a group's rows nested in
// its own `rows` (rpg-project#670): the tree the pick walks, so `answered`'s
// path indexes it level by level.
//
// A GROUP ROW CARRIES `from`, `params`, `as` AND `rows`; A WORD ROW DOES NOT.
// A word row's body is byte-identical to the one before groups existed, so a
// table with no group in it describes itself exactly as it did and the
// member's remembered hash still matches.
func tableRows(rows []Answer) []map[string]interface{} {
	out := make([]map[string]interface{}, 0, len(rows))
	for i, row := range rows {
		when := make([]string, 0, len(row.When))
		for j := range row.When {
			when = append(when, whenShorthand(&row.When[j]))
		}
		var search interface{}
		if row.Search != nil {
			search = map[string]interface{}{
				"distance": row.Search.Distance, "heading": string(row.Search.Heading),
			}
		}
		body := map[string]interface{}{
			"entry":    i,
			"when":     when,
			"word":     answerWord(row),
			"selector": selectorWord(row),
			"weight":   row.Weight,
			// A ROW SAYS THAT IT SPEAKS, AND HOW LOUDLY, NEVER WHAT
			// (rpg-project#933, R1): this beat reaches every member, and a
			// row's words read beside an `answered` entry would tell a
			// reader what a creature said whether or not it reached them.
			// The words travel only in the [BeatSpeech] versions.
			"say":      "",
			"speaks":   row.Say != "",
			"loudness": string(loudnessWord(row.Loudness)),
			"fact":     string(row.Fact),
			"search":   search,
		}
		// A PLAY ROW NAMES ITS WAY (rpg-project#1560), so a reader of the
		// record matches the way an `answered` beat picked to the row; any
		// other row's body is byte-identical to the one before the word.
		if row.Play != "" {
			body["play"] = row.Play
		}
		// A SENDER'S ANSWER rides in the record as it was authored, so the row
		// an `answered` entry indexes can be read; absent for a typed row.
		if len(row.Host) > 0 {
			body["host"] = row.Host
		}
		if len(row.Rows) > 0 {
			params := map[string]string{}
			for k, v := range row.Params {
				params[k] = v
			}
			body["from"], body["params"], body["as"] = row.From, params, row.As
			body["rows"] = tableRows(row.Rows)
		}
		out = append(out, body)
	}

	return out
}

// temperPercents is the percent the temperament loads each acting word with
// — 100 across the board for a soldier, the zero profile, exactly as
// [behavior.Pick] reads it. A search walks toward, and a fact or a bare line
// is never loaded (100), so those five numbers are the whole temperament.
func temperPercents(temper Temper) map[string]int {
	p := temper.Profile
	if p == (behavior.TemperProfile{}) {
		return map[string]int{"attack": 100, "toward": 100, "away": 100, "flee": 100, "hold": 100}
	}

	return map[string]int{"attack": p.Attack, "toward": p.Toward, "away": p.Away, "flee": p.Flee, "hold": p.Hold}
}

// whenShorthand is one condition in the file's own keys — the compact
// readout the studio shows beside a row ("enemy reach", "heard clang within
// 2", "fact alarm-raised", "not enemy seen", "an ally attacked within 3"), so
// a reader matches a row in the record to the row in the file.
//
// THE SAME ORDER [behavior.When]'s evaluator reads a condition in, so a When
// that set two things (refused at every door) reads here as it is judged.
func whenShorthand(w *When) string {
	switch {
	case w.Not != nil:
		return "not " + whenShorthand(w.Not)
	case w.Heard != nil:
		// A PATTERN PRINTS AS WRITTEN (rpg-project#670): `heard /clang|bell/
		// within 3`, so the panel shows the author's own words.
		return "heard " + w.Heard.Kind.String() + " within " + strconv.Itoa(w.Heard.Within)
	case !w.Fact.IsZero():
		return "fact " + w.Fact.String()
	case w.Enemy != "":
		return "enemy " + string(w.Enemy)
	case w.Threat != "":
		return "threat " + string(w.Threat)
	case w.Status != "":
		return "status " + w.Status
	case !w.Noted.IsZero():
		return "noted " + w.Noted.String()
	case w.Number != nil:
		return numberShorthand(w.Number)
	case w.HitPoints != nil:
		if w.HitPoints.Percent {
			return "hit points at most " + strconv.Itoa(w.HitPoints.AtMost) + "%"
		}

		return "hit points at most " + strconv.Itoa(w.HitPoints.AtMost)
	}

	deed := w.Deed + " within " + strconv.Itoa(w.Within)
	switch w.Scope {
	case behavior.ScopeAlly:
		return "an ally " + deed
	case behavior.ScopeActor:
		return "I " + deed
	default:
		return deed
	}
}

// rowVerdicts is the `rows` of an [BeatAnswered] payload: one verdict per row
// of the key, in authored order — whether its conditions held, whether it was
// affordable, and for a candidate its weight, percent and load.
//
// A GROUP'S VERDICT NESTS (rpg-project#670): it carries `rows`, the verdict of
// every row inside it, and when the pick descended into it, `roll` and `of`,
// the inner die. A word row's verdict is the six keys it always was.
func rowVerdicts(chosen *Pick) []map[string]interface{} {
	return verdictsOf(chosen.Rows)
}

// verdictsOf is [rowVerdicts] for one level.
func verdictsOf(rows []behavior.RowVerdict) []map[string]interface{} {
	out := make([]map[string]interface{}, 0, len(rows))
	for _, r := range rows {
		verdict := map[string]interface{}{
			"entry": r.Entry, "held": r.Held, "affordable": r.Affordable,
			"weight": r.Weight, "percent": r.Percent, "loaded": r.Loaded,
		}
		// THE JUDGED THREAT (rpg-project#671, R18), only on a row whose
		// `when` asked and the host answered: why a careful row stood still.
		// Absent otherwise, so a verdict for a row that never asked is the
		// six keys it always was.
		if r.Threat != "" {
			verdict["threat"] = string(r.Threat)
		}
		if r.Rows != nil {
			verdict["rows"] = verdictsOf(r.Rows)
			verdict["roll"], verdict["of"] = r.Roll, r.Of
		}
		out = append(out, verdict)
	}

	return out
}

// numberShorthand is a `number` condition in the studio's compact words:
// "pot at least 200", "pot at most 50", "pot at least 10 and at most 50".
func numberShorthand(n *behavior.NumberWhen) string {
	out := n.Name
	if n.AtLeast != nil {
		out += " at least " + strconv.Itoa(*n.AtLeast)
	}
	if n.AtMost != nil {
		if n.AtLeast != nil {
			out += " and"
		}
		out += " at most " + strconv.Itoa(*n.AtMost)
	}

	return out
}

// listsOf says which run of the joined rows came from which routine's state and
// list, or nil when no state named a list.
func listsOf(sources []answerSource) []map[string]interface{} {
	named := false
	for _, s := range sources {
		named = named || s.Named
	}
	if !named {
		return nil
	}
	out := make([]map[string]interface{}, 0, len(sources))
	for _, s := range sources {
		out = append(out, map[string]interface{}{
			"routine": s.Routine, "state": s.State, "list": string(s.List), "from": s.From, "count": s.Count,
		})
	}

	return out
}
