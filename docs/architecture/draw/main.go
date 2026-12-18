// Command draw renders source-checked architecture SVGs for the toolkit docs.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
)

const (
	drawingsDir = "docs/architecture/drawings"
	checkIntro  = "An architecture drawing or proof no longer matches the code. This is docs/architecture/draw: see docs/architecture/draw/README.md."
)

func main() {
	if err := run("", os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func checkFailure(err error) error {
	return fmt.Errorf("%s\n%w", checkIntro, err)
}

func run(start string, args []string) (err error) {
	flags := flag.NewFlagSet("draw", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	check := flags.Bool("check", false, "verify committed drawings and proof names without writing")
	defer func() {
		if *check && err != nil {
			err = checkFailure(err)
		}
	}()
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected arguments %q; use %s or add -check", flags.Args(), regenerate)
	}
	if start == "" {
		start, err = os.Getwd()
		if err != nil {
			return fmt.Errorf("locate working directory: %w", err)
		}
	}
	root, err := findRoot(start)
	if err != nil {
		return err
	}
	repo, err := os.OpenRoot(root)
	if err != nil {
		return fmt.Errorf("open toolkit repository: %w", err)
	}
	drawErr := draw(repo, *check)
	if drawErr == nil && *check {
		var count int
		count, drawErr = checkProofs(repo.FS())
		fmt.Printf("Checked %d architecture proof test names.\n", count)
	}
	return errors.Join(drawErr, repo.Close())
}

func draw(repo *os.Root, check bool) error {
	for _, f := range []figure{
		machineTypes(), partInPlay(), whereAStatusLives(), aGiving(), twoClocks(),
		whatCountsAsGiven(), aSaveAskedByAStatus(), whatAStatusTakesAway(),
		whereAnEndingIsTold(), aStatusSaysItself(), theLayers(), aRef(), whereEachNameIsBorn(),
		theNamesAcrossTheSeams(), threeWaysAConditionIsWritten(), whereAConditionHooksIn(), whatARollCarries(),
		toldBeforeAndAppliedAtTheRoll(), aSpellNamesWhatItGives(), aConditionAsData(),
	} {
		svg, err := f.render(repo.FS())
		if err != nil {
			return err
		}
		file := path.Join(drawingsDir, f.name+".svg")
		if check {
			if err := checkSVG(repo.FS(), f.name, file, svg); err != nil {
				return err
			}
			continue
		}
		if err := repo.MkdirAll(drawingsDir, 0o755); err != nil {
			return fmt.Errorf("create drawings directory: %w", err)
		}
		if err := repo.WriteFile(file, svg, 0o644); err != nil {
			return fmt.Errorf("write drawing %s: %w", f.name, err)
		}
	}
	return nil
}

func findRoot(start string) (string, error) {
	for dir := filepath.Clean(start); ; dir = filepath.Dir(dir) {
		if isFile(filepath.Join(dir, "knowledge", "map.md")) && isFile(filepath.Join(dir, ".golangci.yml")) {
			return dir, nil
		}
		if filepath.Dir(dir) == dir {
			return "", fmt.Errorf("no toolkit repository root above %s (need knowledge/map.md and .golangci.yml)", start)
		}
	}
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

func checkSVG(repo fs.FS, name, file string, want []byte) error {
	got, err := fs.ReadFile(repo, file)
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("drawing %s: %s is missing; run %s and commit the changed files", name, file, regenerate)
	}
	if err != nil {
		return fmt.Errorf("read drawing %s: %w", name, err)
	}
	if !bytes.Equal(got, want) {
		return fmt.Errorf("drawing %s: %s differs; run %s and commit the changed files", name, file, regenerate)
	}
	return nil
}
