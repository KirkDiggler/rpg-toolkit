// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// voice.go is WHO WOULD HEAR A VOICE, read and not landed (rpg-project#1949):
// the question a rule asks of the encounter when it says "a creature that can
// hear you" — the cleric's Turn Undead ("each undead that can see or hear
// you"), the bard's Song of Rest (who hears her song), Vicious Mockery and
// Cutting Words. The sight twin is [Encounter.SeesWithin].
//
// NO NEW RULE. The answer is the one a line spoken now at [LoudnessSpeak]
// from the speaker's cell would deliver ([Encounter.perceive], the
// computation [Encounter.utter] runs for every `say`): a member hears when
// it would catch the words or notice the voice ([facet.heardVoice]), which
// is exactly who the voice lands on when it is said. It lands nothing, writes
// no beat and wakes nobody.

// HearsVoiceOf reports whether listener would hear speaker's voice, spoken
// now at [LoudnessSpeak] from where the speaker stands, with nobody addressed
// — the answer [Encounter.VoiceHearers] gives, for one listener.
//
//   - In the speaker's room the words are caught flat, with no roll: a
//     passive Perception of zero catches them there, as it catches any line
//     said in its room.
//   - Through an OPEN doorway the words carry into the next room within
//     [SpeechCarryFeet]; a closed door stops them.
//   - Beyond the words, a listener hears when its passive Perception (above
//     zero) beats the voice's DC, 5, plus 5 a room and 5 more a closed door.
//   - A down listener, or one whose sheet says it cannot notice, hears
//     nothing.
//
// THE SPEAKER HEARS HER OWN VOICE (true, known): the speaker always perceives
// its own line. So Song of Rest, which counts the bard among those who hear
// her song, asks the set and finds her in it; Turn Undead asks about the
// undead the turning catches, which never include the cleric, so neither
// caller needs a case for her.
//
// known is false when listener or speaker is not a member (a member is on
// the map until it leaves, and leaves the roster with it), or when the encounter cannot work the answer out (its partitions, sheets,
// participation or sight could not be read): no rule can be answered then,
// as [Encounter.SeesWithin] answers an unknown pair.
func (e *Encounter) HearsVoiceOf(listener, speaker MemberID) (hears, known bool) {
	if _, member := e.members[listener]; !member {
		return false, false
	}
	hearers, known := e.VoiceHearers(speaker)
	if !known {
		return false, false
	}
	for _, id := range hearers {
		if id == listener {
			return true, true
		}
	}
	return false, true
}

// VoiceHearers is every member who would hear speaker's voice, spoken now
// at [LoudnessSpeak] from where the speaker stands, in member order, the
// speaker included ([Encounter.HearsVoiceOf] says who and why).
//
// known is false when speaker is not a member (the voice has no cell to
// start from), or when the encounter cannot work the answer out: its
// partitions, sheets, participation or sight could not be read. The list
// is nil then.
func (e *Encounter) VoiceHearers(speaker MemberID) ([]MemberID, bool) {
	all, err := e.perceive(utterance{speaker: speaker, loudness: LoudnessSpeak})
	if err != nil {
		return nil, false
	}
	out := make([]MemberID, 0, len(all))
	for _, p := range all {
		if p.heardVoice() {
			out = append(out, p.member)
		}
	}
	return out, true
}
