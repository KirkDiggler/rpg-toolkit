// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/play/record"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// PersonalDelivery is one complete authorized delivery, not a cursor.
// EvidenceID and ActionEvidence are for the host's scoped transport index.
// Exactly one of Walk, Cue, DirectFloor, RelayedFloor, Look or Tick is set.
type PersonalDelivery struct {
	EvidenceID, ActionEvidence string
	At                         uint64
	Walk                       *PersonalWalkDelivery
	Cue                        *DoorAct
	DirectFloor                *PersonalFloorResult
	RelayedFloor               *Perception
	Look                       *PersonalLookResult
	Tick                       *uint64
	Perceived                  *Perceived
}

// PersonalWalkDelivery is a witnessed standalone voluntary movement. Own
// identifies the additional owner-position result. A witness's Sight is the
// complete captured result. Visible replaces only this seat's swept cells.
type PersonalWalkDelivery struct {
	Mover    string
	From, To spatial.Position
	Own      bool
	Visible  []spatial.Position
	Sight    *Sighting
}

// PersonalFloorResult is the complete same-recipient atlas and the learned
// geometry that led to it; a relayed floor never contains this replacement.
type PersonalFloorResult struct {
	Atlas     Atlas
	Discovery Perception
}

// PersonalLookResult is the observer's own keyed cut. Door and Visible are
// optional independently; an absent result does not replace that holding.
type PersonalLookResult struct {
	Visible []spatial.Position
	Door    *DoorSighting
}

type reviewedKeyedEvidence struct {
	floor     map[uint64]Atlas
	concealed map[uint64]bool
	markers   map[uint64]*encounter.UnlockReplaySight
}

func readKeyedDeliveries(in keyedOpeningInput, dungeon string) ([]PersonalDelivery, error) {
	opened, err := checkedKeyedReplayEvidence(in)
	if err != nil {
		return nil, err
	}
	source, _, err := keyedSource(in.record, in.act)
	if err != nil {
		return nil, err
	}
	bySeq := make(map[uint64]record.Entry, len(in.record))
	for _, row := range in.record {
		bySeq[row.Seq] = row
	}
	checked, err := reviewKeyedRows(in, bySeq, source.Seq, dungeon)
	if err != nil {
		return nil, err
	}
	out := make([]PersonalDelivery, 0, len(opened.steps))
	var directDoor, tick bool
	for _, step := range opened.steps {
		row := bySeq[step.seq]
		delivery := PersonalDelivery{EvidenceID: row.ID, ActionEvidence: in.act, At: step.at, Perceived: step.perceived}
		switch body := step.body.(type) {
		case DoorAct:
			if step.seq != source.Seq || body.By.ID == "" || body.Door == "" || body.State != "open" || body.Roll != nil {
				return nil, fmt.Errorf("keyed replay: unsupported action cue")
			}
			body.Key = "" // observed state/attribution does not disclose which key was used
			delivery.Cue = &body
		case Perception:
			if checked.concealed[step.seq] {
				return nil, fmt.Errorf("keyed replay: unsupported concealment result")
			}
			if step.perceived != nil && len(step.perceived.Via) > 0 {
				delivery.RelayedFloor = &body
			} else {
				full, ok := checked.floor[step.seq]
				if !ok || body.Cells == nil {
					return nil, fmt.Errorf("keyed replay: missing supported direct floor result")
				}
				delivery.DirectFloor = &PersonalFloorResult{Atlas: full, Discovery: body}
			}
		case ClockEntry:
			if body.Mark != ClockTick || tick || step.perceived != nil {
				return nil, fmt.Errorf("keyed replay: unsupported clock result")
			}
			tick = true
			delivery.Tick = &body.Tick
		case nil:
			look := step.look
			if look == nil {
				return nil, fmt.Errorf("keyed replay: missing direct look")
			}
			result := &PersonalLookResult{}
			if look.swept {
				result.Visible = look.visible
			}
			if door := look.door; door != nil {
				channels := make([]string, 0, len(door.currentVia))
				for _, channel := range door.currentVia {
					channels = append(channels, string(channel))
				}
				status := "held"
				if len(channels) > 0 {
					status = "current"
				}
				directDoor = directDoor || (door.state == encounter.DoorOpen && len(channels) > 0)
				result.Door = &DoorSighting{Door: Door{ID: string(door.id), State: string(door.state)}, CurrentVia: channels, Status: status, At: door.at}
			}
			delivery.Look = result
		default:
			return nil, fmt.Errorf("keyed replay: unsupported projection result")
		}
		if delivery.EvidenceID == "" {
			return nil, fmt.Errorf("keyed replay: unidentifiable delivery")
		}
		out = append(out, delivery)
	}
	if err := verifyCoveredKeyedStory(in, bySeq, checked, source.Seq, directDoor); err != nil {
		return nil, err
	}
	if len(out) == 0 || out[len(out)-1].Tick == nil {
		return nil, fmt.Errorf("keyed replay: missing closing world tick")
	}
	return out, nil
}

func reviewKeyedRows(in keyedOpeningInput, bySeq map[uint64]record.Entry, source uint64, dungeon string) (*reviewedKeyedEvidence, error) {
	out := &reviewedKeyedEvidence{floor: make(map[uint64]Atlas), concealed: make(map[uint64]bool), markers: make(map[uint64]*encounter.UnlockReplaySight)}
	floorLinks := make(map[uint64]bool)
	for _, row := range in.record {
		if row.Tags[encounter.ActTag] != in.act {
			continue
		}
		switch row.Tags["tag"] {
		case encounter.UnlockReplayCutTag:
			cut, err := encounter.ReadUnlockReplayCut(row)
			if err != nil || cut.SourceSeq != source || floorLinks[cut.FloorSeq] {
				return nil, fmt.Errorf("keyed replay: invalid floor link")
			}
			floorLinks[cut.FloorSeq] = true
			linked := bySeq[cut.FloorSeq]
			if linked.At != row.At || linked.Tags[encounter.ActTag] != in.act || !slices.Equal(linked.Audience, []encounter.MemberID{cut.Recipient}) {
				return nil, fmt.Errorf("keyed replay: invalid floor source")
			}
			switch peekBeat(linked.Payload) {
			case encounter.BeatConcealmentRevealed:
				// The provider can retain this atlas, but it cannot stand in for
				// the additional door, prop, and secret-knowledge results.
				out.concealed[cut.FloorSeq] = true
			case encounter.BeatCellsRevealed:
				if cut.Recipient == in.recipient {
					if len(cut.Atlas.Cells) == 0 {
						return nil, fmt.Errorf("keyed replay: missing atlas cells")
					}
					atlas := projectAtlas(cut.Atlas)
					atlas.DungeonKey = dungeon
					out.floor[cut.FloorSeq] = atlas
				}
			default:
				return nil, fmt.Errorf("keyed replay: invalid floor source")
			}
		case encounter.UnlockReplaySightTag:
			cut, err := encounter.ReadUnlockReplaySight(row)
			if err != nil || cut.SourceSeq != source {
				return nil, fmt.Errorf("keyed replay: missing sight coverage")
			}
			if cut.Recipient == in.recipient && cut.Unsupported {
				return nil, fmt.Errorf("keyed replay: unsupported direct sight changes")
			}
			if marker := cut.MarkerSeq; marker != 0 {
				if out.markers[marker] != nil || marker <= source || marker+1 != row.Seq || bySeq[marker].At != row.At ||
					!slices.Equal(bySeq[marker].Audience, []encounter.MemberID{cut.Recipient}) || bySeq[marker].Tags[encounter.ActTag] != in.act {
					return nil, fmt.Errorf("keyed replay: invalid sight marker link")
				}
				out.markers[marker] = cut
			}
		}
	}
	return out, nil
}

func verifyCoveredKeyedStory(in keyedOpeningInput, originals map[uint64]record.Entry, checked *reviewedKeyedEvidence, source uint64, hasDirect bool) error {
	for _, story := range in.story {
		if story.Tags[encounter.ActTag] != in.act {
			continue
		}
		switch peekBeat(story.Payload) {
		case encounter.BeatDoor:
			if story.Seq == source {
				continue
			}
		case encounter.BeatCellsRevealed, encounter.BeatTick:
			continue
		case encounter.BeatSighted:
			cut, ok := checked.markers[story.Seq]
			var marker struct {
				Beat      string             `json:"beat"`
				Observer  encounter.MemberID `json:"observer"`
				Knowledge bool               `json:"knowledge_changed"`
			}
			if ok && hasDirect && cut.Target && !cut.Unsupported &&
				decodeWalkObject(originals[story.Seq].Payload, &marker) && marker.Knowledge && marker.Observer == cut.Recipient &&
				((cut.Recipient == in.recipient && len(story.via) == 0) ||
					(cut.Recipient == story.observer && slices.Contains(story.via, cut.Recipient) && !slices.Contains(story.via, in.recipient))) {
				continue // covered refetch hint, not a separate authored occurrence
			}
		}
		return fmt.Errorf("keyed replay: authorized Story includes an unsupported effect")
	}
	return nil
}
