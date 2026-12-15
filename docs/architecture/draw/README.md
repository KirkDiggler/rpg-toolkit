# Drawings from the code

## My pull request failed this check

Run these commands from the toolkit root. On a pull request or push to `main`,
CI runs this check when a Go file, `go.mod`, or `go.sum` selects this module,
or when CI [checks every module](../../how-to/run-tests.md#what-ci-runs).
Changes to a Go file outside this module or to the architecture docs alone do
not select this module; run the drawing and proof checks below for those edits.

| The error says… | What to do | What to commit |
|---|---|---|
| A field or constant shown in a drawing changed | Update the row in the named drawing's Go file to match the declaration, then run `go -C docs/architecture/draw run .`. | The drawing's Go file and regenerated SVG, alongside the code change. |
| A test named in a proof row no longer exists | Find what proves the claim and update the named Markdown row. If you cannot prove it, remove the stale citation and mark the claim `believed`. Run `go -C docs/architecture/draw run . -check`. | The corrected Markdown page alongside the test change. |
| The committed SVG differs or is missing | Run `go -C docs/architecture/draw run .`; do not edit the SVG by hand. | The regenerated SVG alongside its source changes. |

This tool reads Go declarations to draw architecture diagrams as standalone SVGs for the component guides. The module tests check both the drawings and the names of tests cited as proof.

## Add a drawing

1. Add a Go file beside [`machine_types.go`](machine_types.go). Give the `figure` a unique file name stem, the repository-relative path to its Go file, a one-sentence claim, and a canvas size.
2. Add boxes in drawing order and use their anchors to connect them with curves, hooks, or paths. Use the claim as the image's alt text when embedding it in a component guide.
3. Add the figure to the list in [`main.go`](main.go). Run the generator from the toolkit root and commit the new drawing source and SVG together:

   ```sh
   go -C docs/architecture/draw run .
   ```

## Change a drawing

Edit its `.go` file, not the SVG. For real types, name the package directory relative to the toolkit root, the type, and the rows to draw in the order you want. Adjust the box or its name column if the layout check reports an overrun. For example values and note text, update the words in the drawing itself. Regenerate, open the SVG to check its layout, and commit the changed files.

- A **type box** (the default) shows declared field types or interface method signatures. Specify row names, not their type text.
- An **example box** (`exampleBox`) checks the type and row names but shows the `value` you supply for each row. Its header has a muted `values` tag to distinguish it from a type box.
- A **constants box** (`constantsBox`) shows a named type and its underlying type, with the typed constants you list. It reads explicit types and conversion-typed values (such as `Taken("move")`) as written, leaving a value blank if the declaration inherits the previous expression in a `const` group.
- A **note box** (`noteBox`) has free rows, a dashed outline, and an italic title. Its text is not checked against Go declarations.

Code-backed box titles default to `package.Type`, using the last element of the source directory as the package. A constants box also shows the underlying type in its default title. If you supply a custom title, it must contain the type's name.

## What a line means

A solid line leaving a field row means that field holds or names the shape at the other end. A dashed line may leave a row when the relationship is about that row, not the whole box; label it with the relationship, such as “read by” or “refuses as”. Check each relationship against the source.

A relationship between whole boxes leaves from the title bar: use solid slate (`e4`/`f4`, tone `"4"`) for what happens next, or a labeled dashed line for a relationship that is not a sequence. Explain each line style used in the drawing's key.

## Check drawings and proofs

`go -C docs/architecture/draw run . -check` writes nothing. It renders each drawing in memory and compares the bytes to the file in [`../drawings/`](../drawings/), then checks Go test citations and reports their count. `go -C docs/architecture/draw test ./...` runs the same checks.

Put test names in backticks in a table inside a `<details>` block whose `<summary>` starts with `Proof`. For a table outside a fold, put `<!-- check-proof -->` on its own line immediately above the table. The checker looks for the declaration of the cited test function or suite method; `TestSuite/TestMethod` and `(*Suite).TestMethod` cite `TestMethod`. It does not run the cited test or determine whether its assertions prove the claim.

For example, changing the drawing's `States` row to `MissingStates` produces:

```text
An architecture drawing or proof no longer matches the code. This is docs/architecture/draw: see docs/architecture/draw/README.md.
drawing machine-types, box machine.Recipe: type mechanics/effects/machine.Recipe has no field "MissingStates"; current fields: Ref, Stacks, Initial, Bag, Trackers, States; edit docs/architecture/draw/machine_types.go, then run go -C docs/architecture/draw run .
```
