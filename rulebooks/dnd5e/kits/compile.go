// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package kits

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
)

// CompileInput is the kit's two blocks as an author wrote them.
type CompileInput struct {
	// Holder says who holds the kit in a refusal: `item "cloak"` and "the item".
	Holder Holder
	// Charges is the author's `charges` block; nil when the author wrote none.
	Charges json.RawMessage
	// Lets is the author's `lets` list; nil when the author wrote none.
	Lets json.RawMessage
}

// CompileOutput is the kit the engine runs.
type CompileOutput struct {
	Kit Kit
}

// The author's words.
const (
	wordCharges = "charges"
	wordMax     = "max"
	wordRefills = "refills"
	wordOn      = "on"
	wordUse     = "use"
	wordWith    = "with"
	wordCost    = "cost"
	wordUses    = "uses"
	wordGive    = "give"
	wordAction  = "action"
	wordHeal    = "heal"
	wordStatus  = "status"
	wordUntil   = "until"
	wordDefined = "defined"
	wordRounds  = "rounds"

	chargesPool = "charges"
)

// Compile turns a kit written in an author's words into the kit the engine
// runs. It is strict: an unknown or missing word or value is refused with a
// sentence that starts with the holder and names the word.
//
// Whether `lets` may be absent or empty is the holder's rule, not the kit's:
// an absent `lets` compiles to a kit with no grants, as does an empty list.
// The kit is not validated here; a holder validates it with its own name.
func Compile(in *CompileInput) (*CompileOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("compiling a kit requires input")
	}
	if err := in.Holder.check(); err != nil {
		return nil, err
	}
	c := compiler{holder: in.Holder.Named, noun: in.Holder.Noun}
	var k Kit
	if len(in.Charges) > 0 {
		pool, err := c.charges(in.Charges)
		if err != nil {
			return nil, err
		}
		k.Pools = map[string]Pool{chargesPool: pool}
	}
	if len(in.Lets) > 0 {
		grants, own, err := c.lets(in.Lets, k.Pools[chargesPool].Maximum)
		if err != nil {
			return nil, err
		}
		k.Grants = grants
		if len(own) > 0 {
			if k.Pools == nil {
				k.Pools = map[string]Pool{}
			}
			maps.Copy(k.Pools, own)
		}
	}
	return &CompileOutput{Kit: k}, nil
}

type compiler struct {
	holder string
	noun   string
}

func (c *compiler) refuse(format string, args ...any) error {
	return fmt.Errorf("%s: %s", c.holder, fmt.Sprintf(format, args...))
}

func (c *compiler) object(raw json.RawMessage, where string) (map[string]json.RawMessage, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return nil, c.refuse("%s must be an object of words", where)
	}
	var out map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &out); err != nil {
		return nil, c.refuse("%s must be an object of words: %v", where, err)
	}
	return out, nil
}

func (c *compiler) allowed(obj map[string]json.RawMessage, where string, words ...string) error {
	for _, word := range slices.Sorted(maps.Keys(obj)) {
		if !slices.Contains(words, word) {
			return c.refuse("%s: unknown word `%s`; it is one of %s", where, word, strings.Join(words, ", "))
		}
	}
	return nil
}

// whole reads a whole number written as digits: 1 passes, 1.5 and 1e0 do not.
func (c *compiler) whole(raw json.RawMessage, word string) (int, error) {
	n, err := strconv.Atoi(string(bytes.TrimSpace(raw)))
	if err != nil {
		return 0, c.refuse("`%s` is %s; it must be a whole number", word, string(bytes.TrimSpace(raw)))
	}
	return n, nil
}

func (c *compiler) charges(raw json.RawMessage) (Pool, error) {
	return c.pool(raw, poolBlock{
		place: PlaceCharges, block: "`charges`", max: "`charges.max`",
		refills: "`refills`", on: "`refills.on`",
	})
}

// poolBlock is how one block that declares a count speaks of itself in a
// refusal: the shared `charges` and an entry's own `uses` are read by the same
// code and differ only in these words.
type poolBlock struct {
	place   Place
	block   string
	max     string
	refills string
	on      string
}

func (c *compiler) pool(raw json.RawMessage, b poolBlock) (Pool, error) {
	obj, err := c.object(raw, b.block)
	if err != nil {
		return Pool{}, err
	}
	maxBounds := find(b.place, wordMax).bounds
	if err := c.allowed(obj, b.block, wordsAt(b.place)...); err != nil {
		return Pool{}, err
	}
	maxRaw, ok := obj[wordMax]
	if !ok {
		return Pool{}, c.refuse("%s has no `max`; it is a whole number from %d to %d", b.block, maxBounds.Min, maxBounds.Max)
	}
	limit, err := strconv.Atoi(string(bytes.TrimSpace(maxRaw)))
	if err != nil {
		return Pool{}, c.refuse("%s is %s; it must be a whole number", b.max, string(bytes.TrimSpace(maxRaw)))
	}
	if limit < maxBounds.Min || limit > maxBounds.Max {
		return Pool{}, c.refuse("%s is %d; it is a whole number from %d to %d", b.max, limit, maxBounds.Min, maxBounds.Max)
	}
	pool := Pool{Maximum: limit}
	refillsRaw, ok := obj[wordRefills]
	if !ok {
		return pool, nil
	}
	refills, err := c.object(refillsRaw, b.refills)
	if err != nil {
		return Pool{}, err
	}
	if err := c.allowed(refills, b.refills, wordsAt(PlaceRefills)...); err != nil {
		return Pool{}, err
	}
	var on []string
	if err := json.Unmarshal(refills[wordOn], &on); err != nil || len(on) == 0 {
		return Pool{}, c.refuse("%s must be a non-empty list of rests: %s", b.on, strings.Join(valueWords(PlaceRefills, wordOn), ", "))
	}
	seen := map[string]bool{}
	for _, word := range on {
		rest, ok := valueOf(PlaceRefills, wordOn, word)
		if !ok {
			return Pool{}, c.refuse("%s has %q; it is one of %s", b.on, word, strings.Join(valueWords(PlaceRefills, wordOn), ", "))
		}
		if seen[word] {
			return Pool{}, c.refuse("%s names %q more than once", b.on, word)
		}
		seen[word] = true
		pool.RestoreOn = append(pool.RestoreOn, rest.reset)
	}
	return pool, nil
}

// lets reads every entry. It returns the grants and the pools the entries
// declare for themselves with `uses`, each named by its grant.
func (c *compiler) lets(raw json.RawMessage, held int) (map[string]Grant, map[string]Pool, error) {
	var entries []json.RawMessage
	if err := json.Unmarshal(raw, &entries); err != nil {
		return nil, nil, c.refuse("`lets` must be a list of entries")
	}
	grants := make(map[string]Grant, len(entries))
	own := map[string]Pool{}
	for i, entry := range entries {
		where := fmt.Sprintf("lets[%d]", i)
		name, grant, pool, err := c.entry(entry, where, held)
		if err != nil {
			return nil, nil, err
		}
		if _, dup := grants[name]; dup {
			return nil, nil, c.refuse("lets writes %q more than once; each entry is a different ability or effect", strings.ReplaceAll(name, "-", " "))
		}
		grants[name] = grant
		if pool != nil {
			own[name] = *pool
		}
	}
	return grants, own, nil
}

func (c *compiler) entry(raw json.RawMessage, where string, held int) (string, Grant, *Pool, error) {
	obj, err := c.object(raw, where)
	if err != nil {
		return "", Grant{}, nil, err
	}
	if err := c.allowed(obj, where, wordsAt(PlaceLetsEntry)...); err != nil {
		return "", Grant{}, nil, err
	}
	useRaw, hasUse := obj[wordUse]
	giveRaw, hasGive := obj[wordGive]
	switch {
	case hasUse && hasGive:
		return "", Grant{}, nil, c.refuse("%s writes both `use` and `give`; an entry writes one of them: `use` names an ability, `give` writes an effect", where)
	case !hasUse && !hasGive:
		return "", Grant{}, nil, c.refuse("%s has neither `use` nor `give`; `use` is one of %s and `give` is written with %s",
			where, strings.Join(features.NamedAbilities(), ", "), strings.Join(giveEffects(), " or "))
	}
	var cost map[string]json.RawMessage
	if costRaw, ok := obj[wordCost]; ok {
		if cost, err = c.object(costRaw, where+" `cost`"); err != nil {
			return "", Grant{}, nil, err
		}
		if err := c.allowed(cost, where+" `cost`", wordsAt(PlaceCost)...); err != nil {
			return "", Grant{}, nil, err
		}
	}
	var (
		name  string
		grant Grant
	)
	if hasGive {
		name, grant, err = c.give(giveRaw, obj, cost, where)
	} else {
		name, grant, err = c.use(useRaw, obj, cost, where)
	}
	if err != nil {
		return "", Grant{}, nil, err
	}
	if _, ok := obj[wordUses]; ok {
		if _, ok := obj[wordCost]; ok {
			return "", Grant{}, nil, c.refuse("%s has both `cost` and `uses`; a use is paid from %s's charges or from the entry's own uses, not both", where, c.noun)
		}
	}
	var own *Pool
	if usesRaw, ok := obj[wordUses]; ok {
		if name == chargesPool {
			return "", Grant{}, nil, c.refuse("%s would keep its own uses in a pool named `charges`, which is the shared pool's name", where)
		}
		pool, err := c.pool(usesRaw, poolBlock{
			place: PlaceUses, block: where + " `uses`", max: where + " `uses.max`",
			refills: where + " `uses.refills`", on: where + " `uses.refills.on`",
		})
		if err != nil {
			return "", Grant{}, nil, err
		}
		own = &pool
		grant.Pool = name
		grant.Uses = 1
	}
	if cost != nil {
		chargesRaw, ok := cost[wordCharges]
		if !ok {
			return "", Grant{}, nil, c.refuse("%s `cost` names no `charges`; it is `charges`, a whole number of at least 1", where)
		}
		if held == 0 {
			return "", Grant{}, nil, c.refuse("%s `cost` is paid in `charges`, but %s declares no `charges`", where, c.noun)
		}
		uses, err := c.whole(chargesRaw, where+" cost.charges")
		if err != nil {
			return "", Grant{}, nil, err
		}
		if uses < 1 {
			return "", Grant{}, nil, c.refuse("%s `cost.charges` is %d; it is a whole number of at least 1", where, uses)
		}
		if uses > held {
			return "", Grant{}, nil, c.refuse("%s cost.charges is %d; %s holds at most %d", where, uses, c.noun, held)
		}
		grant.Pool = chargesPool
		grant.Uses = uses
	}
	if grant.Pool == "" && features.MustBeCounted(grant.Ability) {
		if hasGive {
			return "", Grant{}, nil, c.refuse("%s `give` is paid from a count; write `cost` or `uses`", where)
		}
		return "", Grant{}, nil, c.refuse("%s: `use` is %q, which gives its user something for its count alone; write `uses` or a `cost`", where, strings.ReplaceAll(name, "-", " "))
	}
	return name, grant, own, nil
}

// use reads a `use` entry: a named ability and the values it is used with. It
// returns the grant's name and the grant, not yet paid for.
func (c *compiler) use(useRaw json.RawMessage, obj, cost map[string]json.RawMessage, where string) (string, Grant, error) {
	if _, ok := cost[wordAction]; ok {
		return "", Grant{}, c.refuse("%s `cost.action` belongs to `give`; a named ability brings its own action", where)
	}
	var use string
	_ = json.Unmarshal(useRaw, &use)
	ref, ok := features.NamedAbility(use)
	if !ok && slices.Contains(giveEffects(), use) {
		return "", Grant{}, c.refuse("%s: `use` is %q; %s is an effect, written `give: { %s: ... }`", where, use, use, use)
	}
	if !ok {
		return "", Grant{}, c.refuse("%s: `use` is %s; it is one of %s", where, string(bytes.TrimSpace(useRaw)), strings.Join(features.NamedAbilities(), ", "))
	}
	grant := Grant{Ability: ref}
	if with, ok := obj[wordWith]; ok {
		if _, err := c.object(with, where+" `with`"); err != nil {
			return "", Grant{}, err
		}
		grant.Parameters = slices.Clone(bytes.TrimSpace(with))
	}
	if err := features.ValidateParameters(&features.ValidateParametersInput{Ref: ref, Parameters: grant.Parameters}); err != nil {
		return "", Grant{}, c.refuse("%s `with` for %q: %v", where, use, err)
	}
	return strings.ReplaceAll(use, " ", "-"), grant, nil
}

// giveEffects lists the words of a `give` that are an effect, each the pair of
// the other: exactly one is written. The rest of the words of a `give` go beside
// one of them.
func giveEffects() []string {
	var out []string
	for _, e := range table {
		if e.place == PlaceGive && e.orWord != "" {
			out = append(out, e.name)
		}
	}
	return out
}

// give reads a `give` entry: an effect written in place, and the action its
// use takes, which is the entry's `cost.action`.
func (c *compiler) give(giveRaw json.RawMessage, obj, cost map[string]json.RawMessage, where string) (string, Grant, error) {
	if _, ok := obj[wordWith]; ok {
		return "", Grant{}, c.refuse("%s `with` belongs to `use`; %s", where, withInsteadOf(giveRaw))
	}
	give, err := c.object(giveRaw, where+" `give`")
	if err != nil {
		return "", Grant{}, err
	}
	if len(give) == 0 {
		return "", Grant{}, c.refuse("%s `give` is empty; it is written with %s", where, strings.Join(giveEffects(), " or "))
	}
	if err := c.allowed(give, where+" `give`", wordsAt(PlaceGive)...); err != nil {
		return "", Grant{}, err
	}
	action := ""
	if raw, ok := cost[wordAction]; ok {
		var written string
		if json.Unmarshal(raw, &written) != nil || !slices.Contains(valueWords(PlaceCost, wordAction), written) {
			return "", Grant{}, c.refuse("%s `cost.action` is %s; it is one of %s", where, string(bytes.TrimSpace(raw)), strings.Join(valueWords(PlaceCost, wordAction), ", "))
		}
		action = written
	}
	_, hasHeal := give[wordHeal]
	_, hasStatus := give[wordStatus]
	switch {
	case hasHeal && hasStatus:
		return "", Grant{}, c.refuse("%s `give` writes both `heal` and `status`; it writes one of them: `heal` regains hit points, `status` gives a status that stays", where)
	case !hasHeal && !hasStatus:
		return "", Grant{}, c.refuse("%s `give` writes neither `heal` nor `status`; write one of them", where)
	case hasHeal:
		return c.giveHeal(give, action, where)
	}
	return c.giveStatus(give, action, where)
}

// withInsteadOf says where the values of the `give` that met a `with` go: the
// heal's amount, a status's words, or both when the `give` is not yet either.
func withInsteadOf(giveRaw json.RawMessage) string {
	const (
		heal   = "a `give` heal takes its amount in `give.heal`"
		status = "a `give` status takes its values in `give.status`, `give.until` and `give.defined`"
	)
	var give map[string]json.RawMessage
	_ = json.Unmarshal(giveRaw, &give)
	_, hasHeal := give[wordHeal]
	_, hasStatus := give[wordStatus]
	switch {
	case hasHeal && !hasStatus:
		return heal
	case hasStatus && !hasHeal:
		return status
	}
	return heal + " and " + status
}

// giveHeal reads a `give` that heals. `until` and `defined` belong to a status.
func (c *compiler) giveHeal(give map[string]json.RawMessage, action, where string) (string, Grant, error) {
	var stray []string
	for _, word := range []string{wordUntil, wordDefined} {
		if _, ok := give[word]; ok {
			stray = append(stray, "`"+word+"`")
		}
	}
	switch len(stray) {
	case 1:
		return "", Grant{}, c.refuse("%s `give` writes %s beside `heal`; it goes only with `status`", where, stray[0])
	case 2:
		return "", Grant{}, c.refuse("%s `give` writes %s beside `heal`; they go only with `status`", where, strings.Join(stray, " and "))
	}
	heal, err := features.GiveHeal(&features.GiveHealInput{Amount: give[wordHeal], Action: action})
	if err != nil {
		return "", Grant{}, c.refuse("%s `give.heal` %v", where, err)
	}
	return wordHeal, Grant{Ability: heal.Ability, Parameters: heal.Parameters}, nil
}

// giveStatus reads a `give` that gives a status: its id, the block the status
// is defined by and, optionally, for how many rounds.
func (c *compiler) giveStatus(give map[string]json.RawMessage, action, where string) (string, Grant, error) {
	var id string
	if err := json.Unmarshal(give[wordStatus], &id); err != nil || strings.TrimSpace(id) == "" {
		return "", Grant{}, c.refuse("%s `give.status` is %s; it is the status's id, written as text", where, string(bytes.TrimSpace(give[wordStatus])))
	}
	defined, ok := give[wordDefined]
	if !ok {
		return "", Grant{}, c.refuse("%s `give.status` is %q and `give` has no `defined`, the status's whole block; a site's compiler writes it from the site's `statuses:`", where, id)
	}
	if _, err := c.object(defined, where+" `give.defined`"); err != nil {
		return "", Grant{}, err
	}
	rounds := 0
	if untilRaw, ok := give[wordUntil]; ok {
		until, err := c.object(untilRaw, where+" `give.until`")
		if err != nil {
			return "", Grant{}, err
		}
		if err := c.allowed(until, where+" `give.until`", wordsAt(PlaceUntil)...); err != nil {
			return "", Grant{}, err
		}
		roundsRaw, ok := until[wordRounds]
		bounds := find(PlaceUntil, wordRounds).bounds
		if !ok {
			return "", Grant{}, c.refuse("%s `give.until` has no `rounds`; it is a whole number from %d to %d", where, bounds.Min, bounds.Max)
		}
		if rounds, err = strconv.Atoi(string(bytes.TrimSpace(roundsRaw))); err != nil {
			return "", Grant{}, c.refuse("%s `give.until.rounds` is %s; it must be a whole number", where, string(bytes.TrimSpace(roundsRaw)))
		}
		if rounds < bounds.Min || rounds > bounds.Max {
			return "", Grant{}, c.refuse("%s `give.until.rounds` is %d; it is a whole number from %d to %d", where, rounds, bounds.Min, bounds.Max)
		}
	}
	status, err := features.GiveStatus(&features.GiveStatusInput{ID: id, Defined: defined, Rounds: rounds, Action: action})
	if err != nil {
		return "", Grant{}, c.refuse("%s %v", where, err)
	}
	return wordStatus, Grant{Ability: status.Ability, Parameters: status.Parameters}, nil
}
