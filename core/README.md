# RPG Toolkit Core

The core module provides fundamental interfaces and types that form the foundation of the RPG toolkit.

## Overview

This module defines the essential building blocks for creating RPG game systems, including:

- **Entity Interface**: The base interface that all game objects must implement
- **Ref Type**: Type-safe references to game mechanics (features, skills, conditions, etc.)
- **Error Definitions**: Common error types used throughout the toolkit

## Installation

```bash
go get github.com/KirkDiggler/rpg-toolkit/core
```

## Usage

### Implementing the Entity Interface

All game objects in the RPG toolkit must implement the `Entity` interface:

```go
type Entity interface {
    GetID() string
    GetType() string
}
```

Example implementation:

```go
type Character struct {
    id   string
    name string
}

func (c *Character) GetID() string {
    return c.id
}

func (c *Character) GetType() string {
    return "character"
}
```

### Using Refs (Type References)

The `Ref` type provides a type-safe way to reference game mechanics like features, skills, and conditions:

```go
// Build a ref from its three parts
rage := core.MustNewRef(core.RefInput{Module: "core", Type: "feature", ID: "rage"})

// Parse from string format
ref, err := core.ParseString("core:feature:rage")
if err != nil {
    return err
}

// Pair a ref with where it came from
feature := core.NewWithSourcedRef(rage, &core.Source{Category: core.SourceClass, Name: "barbarian"})

// String forms
// feature.ID.String() is "core:feature:rage"
// feature.Source.String() is "class:barbarian"
```

#### Ref Structure

![A core.Ref box with Module, Type and ID, the same ref filled in as dnd5e:tools:thieves-tools, a note of what ParseString refuses, and a note of how the refs package writes each name once.](../docs/architecture/drawings/a-ref.svg)

A Ref has three fields. Its string form has three parts, or four when the id
names a group:
- **Module**: Which module defined this (`"dnd5e"`, `"wildemount"`)
- **Type**: Category of mechanic (`"feature"`, `"proficiency"`, `"skill"`, `"condition"`)
- **ID**: The specific identifier (`"rage"`, `"sneak_attack"`, `"plushie:skeleton-dog"`)

String format: `module:type:id`

Module and type are single identifier parts. **The id is everything after the
second colon**: one or more parts joined by `:`, every part non-empty and drawn
from letters, digits, `_` and `-`. So `dnd5e:props:plushie:skeleton-dog` is a
ref whose id is `plushie:skeleton-dog`, which is as deep as a ref goes today.

The grammar does not decide what the id's parts mean — that belongs to the
content that mints them rather than to core — but it does cap how many there
are: **four segments in total**, module and type plus up to two id parts. The
current use case is organizing assets by group, and four is what that takes.
If a need for more turns up, raise the cap then, on a solid use case rather
than in advance. `String()` rejoins the id verbatim, so parsing and printing
are exact inverses at any depth within the cap.

### Error Handling

The core module provides several predefined errors and error types for detailed reporting:

```go
// Using predefined errors
if entity == nil {
    return core.ErrNilEntity
}

// Creating detailed entity errors
err := core.NewEntityError("create", "character", "char-123", core.ErrDuplicateEntity)

// Ref validation errors
ref, err := core.ParseString("invalid::format")
if core.IsParseError(err) {
    // Handle parse error
}
```

## Common Errors

### Entity Errors
- `ErrEntityNotFound`: Entity cannot be found
- `ErrInvalidEntity`: Entity is invalid or malformed
- `ErrDuplicateEntity`: Entity with the same ID already exists
- `ErrNilEntity`: Nil entity provided
- `ErrEmptyEntityID`: Entity has an empty or invalid ID
- `ErrInvalidType`: Entity has an invalid or unrecognized type

### Ref Errors
- `ErrEmptyString`: Ref string is empty
- `ErrInvalidFormat`: String doesn't match expected format
- `ErrEmptyComponent`: One of the Ref components is empty
- `ErrInvalidCharacters`: Component contains invalid characters
- `ErrTooFewSegments`: Fewer than the two colons a ref needs
- `ErrTooManySegments`: More than four segments — an id may carry parts, but
  not without limit

## Testing

Run tests with:

```bash
go test ./...
```

## License

[Add your license information here]