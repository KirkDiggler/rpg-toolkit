# Run — 2026-12-11 — A keeper keeps one giving of a named group

Slice: step 3 of 4 of [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670), slice issue [rpg-project#1711](https://github.com/KirkDiggler/rpg-project/issues/1711). Rules level only.

## Shipped

- "One at a time" is a named group a keeper keeps one giving of. A part kind's capability carries a `Group` beside the concentration boolean; `concentration` claims the group `concentration` and still sets the boolean; the new kind `one_at_a_time` (parameter `group`) only claims a group and has no behaviour.
- The places in `conditions` that enforced one concentration per keeper key on the keeper and the group: the replacement in `prepareApplication`, the refusal in `validateCoordinator`, the load check in `BindApplications`, the definition check, and the record's own check. A record's group is worked out from its parts and never saved. For concentration every sentence is what it was; for another group the same sentences name the group.
- A giving claims at most one group; naming `concentration` by the new part is refused.
- An author's held-back word `one_at_a_time: <name>`; four stories.

## Decided

- A group is only a name, per keeper; a new giving of a group replaces the older one.

## Found

- `MaintenanceDescription`, `PartInfo` and `MaintenanceInfo` are passed whole by readers outside, so the group is not added to them; `conditions` reads it from `BindPart`'s capabilities.
- The bench's closing line about a replacement said "concentration"; a replacement of another group has its own line, so no existing story changed.

## Mistaken

- None.
