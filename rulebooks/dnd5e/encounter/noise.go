// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"encoding/json"
	"fmt"
	"sort"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/mind/behavior/sound"
	"github.com/KirkDiggler/rpg-toolkit/play/record"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// noise.go is HEARING (rpg-project#569, rulings R4 and R5): what a deed sounds
// like, how far that carries through the castle's doors, and who is listening
// hard enough to catch it.
//
// # A sound names no maker
//
// A heard report is a KIND and a PLACE, stamped with when (R4). It lands on
// the hearers' sounds channel through [sound.Land], which carries no actor by
// construction, and the [BeatHeard] a player receives carries none either. A
// guard who hears a clang walks to the clang ([SelectorSound]) and finds out
// who by looking.
//
// # Nobody rolls
//
// Hearing is passive (R5). A sound's DC is the rulebook's content for its kind
// ([soundDCs]); every partition hop between the sound and the listener adds
// [dcPerHop], and a closed door on the crossing counts as one hop more. The
// listener's passive Perception ([SheetFacts.PassivePerception]) answers it
// and nothing else does: no die, no check, no beat for a near miss.
//
// # Hops are wall partitions, door to door
//
// The graph is the field's WALL PARTITIONS joined by its doors — an edge
// door's edges, a footprint door's crossings — derived once per encounter from
// the construction-time doors ([Encounter.partitionLinks]). Never the
// authored regions (rpg-project#725, R4): an authored boundary is
// presentation, so two regions painted on one open floor are one partition
// and a sound crosses between them with no hop at all.
// Only a door's STATE is read live, because it is the one thing about the
// graph a verb changes.

// The sound kinds this rulebook's composition makes, sealed (R4: "one per use
// case"). A `heard: { kind }` naming any other word is refused at every door
// a table comes in through, because no deed here would ever make it.
const (
	// SoundBoom is a damaging spell delivered.
	SoundBoom = "boom"

	// SoundCrash is a door forced open by strength.
	SoundCrash = "crash"

	// SoundClang is an attack made, struck OR MISSED: steel on steel, or
	// steel on a shield. A missed roll is still a swing somebody heard, which
	// is the deed's own rule (a miss is still an attack, [DeedAttack]) and was
	// observed and accepted on the castle walk.
	SoundClang = "clang"

	// SoundVoice is a creature speaking a line on any answer row.
	SoundVoice = "voice"
)

// SoundKinds is every kind, in the order a refusal lists them.
var SoundKinds = []string{SoundBoom, SoundCrash, SoundClang, SoundVoice}

// soundDCs is each kind's loudness as a DC in the room it was made in.
// CONTENT, tuned on the walk (rpg-project#569, ruled 2026-10-13): lower is
// louder. The first numbers (boom 5, crash 8, clang 10, voice 10) left a
// passive-10 guard deaf beyond its own room, which made hearing decorative.
// At these, a fight through an open door (DC 10) reaches a passive-10 guard,
// a closed door or a second room (DC 15) stops it, and a boom carries two
// rooms.
var soundDCs = map[string]int{
	SoundBoom:  0,
	SoundCrash: 5,
	SoundClang: 5,
	SoundVoice: 5,
}

// dcPerHop is what each region crossed adds to a sound's DC. A closed door on
// a crossing is one hop more, so it adds this again.
const dcPerHop = 5

// BeatHeard is the "beat" value of the story beat a PLAYER receives when a
// sound reaches them: `{listener, kind, position, hops}`, audience that one
// listener (H5).
//
// NEVER THE MAKER, for R4: the beat says what kind of sound and where, which
// is all the listener's ears told them. A client turns position and hops into
// "metal clanging, two rooms north"; this module does not compose that line.
//
// EXPORTED BECAUSE A DECODER READS IT, [BeatAnswered]'s reason.
const BeatHeard = "heard"

// The causes [soundOf] maps. Each is the deed or act that makes the sound,
// named once so the four sites cannot spell them two ways.
const (
	noiseAttack       = DeedAttack
	noiseForcedDoor   = "forced-door"
	noiseDamagingCast = "damaging-cast"
	noiseSay          = "say"
)

// soundOf is what one act sounds like: its kind and its DC at the source.
// ok is false for an act that makes no sound this build hears.
//
// THE CONTENT MAP, in one place: an attack made clangs, a door forced crashes,
// a damaging cast booms, and every line said is a voice.
func soundOf(cause string) (kind string, dc int, ok bool) {
	switch cause {
	case noiseAttack:
		kind = SoundClang
	case noiseForcedDoor:
		kind = SoundCrash
	case noiseDamagingCast:
		kind = SoundBoom
	case noiseSay:
		kind = SoundVoice
	default:
		return "", 0, false
	}

	return kind, soundDCs[kind], true
}

// soundKindNamed reports whether a `heard` kind names a sound this build
// makes: a literal that is one of [SoundKinds], or a pattern that matches at
// least one of them. A pattern matching nothing this build makes is a
// condition that can never hold, refused rather than accepted as "never
// fires" (rpg-project#684 L3).
func soundKindNamed(kind behavior.Name) bool {
	for _, known := range SoundKinds {
		if kind.Matches(known) {
			return true
		}
	}

	return false
}

// forcedBy reports whether a beaten lock's applied route FORCED the door
// rather than picking it: the Strength route, spelled the one way every lock
// this repository's content authors spells it — `str`, the lowercase ability
// ref ([CheckApproach.Ability]). No dialect produces `strength`, and no lock
// is authored with `athletics`, so neither is read.
//
// [deedForSkill]'s rule for [deedForSkill]'s reason: the approach's ability
// word is carried, never interpreted, except here, to choose whether the
// door made a sound — the third of the three places that compare it.
func forcedBy(ability string) bool {
	return ability == "str"
}

// partitionLink is one way out of a wall partition: the partition on the far
// side and the door the crossing goes through.
type partitionLink struct {
	to   PartitionID
	door *doorRecord
}

// links is the partition graph: every wall partition's ways out, derived on
// first use from the doors' construction-time geometry and cached for the
// encounter's life.
//
// ONCE, because nothing it is made of changes: a door's edges, a footprint
// door's rectangle and the field's partitions are construction truth. The
// door POINTER is kept rather than its state, so [Encounter.hopsFrom] reads
// whether it is closed at the moment a sound is made.
//
// TWO DOOR GEOMETRIES, ONE GRAPH (rpg-toolkit#2066). An edge door joins the
// partitions either side of each of its edges. A FOOTPRINT door — the studio's
// wall door, or a standalone door prop — joins the partitions either side of
// each crossing its rectangle lies across ([field.doorCrossings]): the same
// trace a step through it asks, so hearing and movement cannot disagree
// about which partitions a door stands between.
//
// A DOOR WHOSE TWO SIDES ARE ONE PARTITION'S joins nothing: it is a door
// inside a room, and crossing it changes no partition. Each pair of
// partitions is linked once per door, however many crossings the door spans.
func (e *Encounter) links() (map[PartitionID][]partitionLink, error) {
	if e.partitionLinks != nil {
		return e.partitionLinks, nil
	}
	parts, err := e.field.partitionsNow()
	if err != nil {
		return nil, fmt.Errorf("partition links: %w", err)
	}
	out := map[PartitionID][]partitionLink{}
	for _, d := range e.doors {
		joined := map[[2]PartitionID]bool{}
		join := func(a, b spatial.Position) {
			from, okFrom := parts.of[a]
			to, okTo := parts.of[b]
			if !okFrom || !okTo || from == to {
				return
			}
			pair := [2]PartitionID{from, to}
			if to < from {
				pair = [2]PartitionID{to, from}
			}
			if joined[pair] {
				return
			}
			joined[pair] = true
			out[from] = append(out[from], partitionLink{to: to, door: d})
			out[to] = append(out[to], partitionLink{to: from, door: d})
		}
		// Its edges and its crossings, from the per-door cache the atlas and
		// the hold read too ([Encounter.openingOf]).
		for _, edge := range e.openingOf(d) {
			join(edge.From, edge.To)
		}
	}
	e.partitionLinks = out

	return out, nil
}

// hopsFrom is every wall partition a sound made in origin reaches, and how
// many hops away it is: one per partition crossed, one more for each closed
// door crossed. The cheapest way through wins, so an open door beside a
// closed one is the way the sound goes. origin itself is zero hops.
//
// A partition no door leads to is absent: no sound reaches it. An error only
// when the partitions cannot be derived ([field.partitionsNow]).
func (e *Encounter) hopsFrom(origin PartitionID) (map[PartitionID]int, error) {
	links, err := e.links()
	if err != nil {
		return nil, err
	}
	dist := map[PartitionID]int{origin: 0}
	done := map[PartitionID]bool{}
	for {
		var at PartitionID
		best := -1
		for region, d := range dist {
			if done[region] {
				continue
			}
			if best < 0 || d < best || (d == best && region < at) {
				at, best = region, d
			}
		}
		if best < 0 {
			return dist, nil
		}
		done[at] = true
		for _, l := range links[at] {
			cost := 1
			if l.door.blocks() {
				cost++
			}
			if d, seen := dist[l.to]; !seen || best+cost < d {
				dist[l.to] = best + cost
			}
		}
	}
}

// hearing is one member who heard a sound, and from how many hops away.
type hearing struct {
	member MemberID
	hops   int
}

// hearersOf is every standing member, other than the maker, whose passive
// Perception beats a sound of this DC made at this cell, sorted by member
// (C8): a member hears when PassivePerception >= dc + dcPerHop × hops, and a
// passive of zero hears nothing at all.
//
// THE MAKER IS NOT A HEARER of its own sound. It knows what it did — that is
// its deed, held on the deeds channel — and a guard who swung would otherwise
// turn toward its own clang.
//
// A BODY HEARS NOTHING: a down member is skipped, the same down set every
// other sense here reads. A cell no partition holds — no region owns — is
// heard by nobody, which no standing member can be on.
//
// WHO IS DOWN IS ASKED ONLY WHEN SOMEBODY'S EARS COULD CATCH IT. Participation
// is a capability with a price per question, and most sounds in most scenes
// reach nobody — a roster whose sheets answer no passive Perception hears
// nothing at all — so the question is put only once a listener has qualified
// on the arithmetic.
func (e *Encounter) hearersOf(cell spatial.Position, dc int, maker MemberID) ([]hearing, error) {
	parts, err := e.field.partitionsNow()
	if err != nil {
		return nil, fmt.Errorf("hearers: %w", err)
	}
	origin, ok := parts.of[cell]
	if !ok {
		return nil, nil
	}
	sheets, err := e.sheetsNow()
	if err != nil {
		return nil, fmt.Errorf("hearers: %w", err)
	}
	hops, err := e.hopsFrom(origin)
	if err != nil {
		return nil, fmt.Errorf("hearers: %w", err)
	}

	ids := make([]MemberID, 0, len(e.members))
	for id := range e.members {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })

	var near []hearing
	for _, id := range ids {
		if id == maker {
			continue
		}
		pos, err := e.cellOf(e.members[id])
		if err != nil {
			continue
		}
		partition, ok := parts.of[pos]
		if !ok {
			continue
		}
		h, reached := hops[partition]
		if !reached {
			continue
		}
		// ZERO IS DEAF, whatever the DC ([SheetFacts.PassivePerception]): a
		// boom is DC 0 where it goes off, and a sheet that answered nothing
		// must not hear it — no passive Perception the rules produce is 0.
		passive := sheets[id].PassivePerception
		if passive > 0 && passive >= dc+dcPerHop*h {
			near = append(near, hearing{member: id, hops: h})
		}
	}
	if len(near) == 0 {
		return nil, nil
	}

	down, err := e.downNow()
	if err != nil {
		return nil, fmt.Errorf("hearers: %w", err)
	}
	out := near[:0]
	for _, h := range near {
		if !down[h.member] {
			out = append(out, h)
		}
	}

	return out, nil
}

// makeSound lands the sound one act makes, at the maker's cell, on everyone
// who hears it, and tells each listening player with a [BeatHeard].
//
// AFTER THE DEED, at every site: the witnesses' testimony of what was done
// lands first, then the noise of it reaches the ones who did not see. A
// witness who also hears holds both, which is the truth.
//
// STAMPED WITH THE CAUSE'S CLOCK READING, the [Encounter.landDeedAt] rule: a
// verb reads the clock once and everything it produces carries that reading.
func (e *Encounter) makeSound(cause string, maker MemberID, at uint64) error {
	if _, _, ok := soundOf(cause); !ok {
		return nil
	}
	record, known := e.members[maker]
	if !known {
		return fmt.Errorf("sound: maker %q: %w", maker, ErrNotMember)
	}
	where, err := e.cellOf(record)
	if err != nil {
		return fmt.Errorf("sound: maker %q: %w", maker, err)
	}

	return e.makeSoundAt(cause, maker, where, at)
}

// makeSoundAt is [Encounter.makeSound] from a named cell: a verdict landed in
// a roll window's scene makes its noise where the attempt was made
// (rollscene.go).
func (e *Encounter) makeSoundAt(cause string, maker MemberID, where spatial.Position, at uint64) error {
	kind, dc, ok := soundOf(cause)
	if !ok {
		return nil
	}
	heard, err := e.hearersOf(where, dc, maker)
	if err != nil {
		return fmt.Errorf("sound %s: %w", kind, err)
	}
	if len(heard) == 0 {
		return nil
	}

	hearers := make([]core.EntityID, 0, len(heard))
	for _, h := range heard {
		hearers = append(hearers, h.member)
	}
	if err := sound.Land(&sound.LandInput{
		Store:   memberReportStore{e},
		Sound:   sound.Sound{Kind: kind, Where: where, At: at},
		Hearers: hearers,
	}); err != nil {
		return fmt.Errorf("sound %s: %w", kind, err)
	}
	// AND ON EVERY HEARER WHOSE STATE LISTENS (rpg-project#766 S4): the
	// sound wakes it in the raise it landed in (wakebeats.go).
	e.landHeard(heard, kind, "", where, maker, at)

	for _, h := range heard {
		if e.members[h.member].Kind != KindPlayer {
			continue
		}
		if err := e.appendHeardBeat(h, kind, where, at); err != nil {
			return err
		}
	}

	return nil
}

// appendHeardBeat tells one player what they heard: the kind, where it was
// made, and how many hops away — audience that player alone, the per-observer
// shape [BeatSighted] keeps.
func (e *Encounter) appendHeardBeat(h hearing, kind string, where spatial.Position, at uint64) error {
	payload, err := json.Marshal(map[string]interface{}{
		"beat":     BeatHeard,
		"listener": string(h.member),
		"kind":     kind,
		"position": where,
		"hops":     h.hops,
	})
	if err != nil {
		return fmt.Errorf("heard beat: %w", err)
	}
	if _, err := e.appendBeat(&record.AppendInput{
		At:       at,
		Audience: []MemberID{h.member},
		Tags:     map[string]string{"tag": BeatHeard},
		Payload:  payload,
	}); err != nil {
		return fmt.Errorf("heard beat: %w", err)
	}

	return nil
}
