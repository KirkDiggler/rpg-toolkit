package main

import (
	_ "embed"
	"fmt"
	"html"
	"io/fs"
	"path"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

//go:embed style.css
var style string

const regenerate = "go -C docs/architecture/draw run ."

const (
	boxInset       = 12
	headerSize     = 28
	rowHeight      = 20
	charWidth      = 7.25 // 12 px row text
	titleCharWidth = charWidth * 13 / 12
	valuesSpace    = 46 // Six 10 px glyphs and space between the title and tag.
	flagInset      = 14
	flagRadius     = 8.5
)

type figure struct {
	name, file, claim string
	width, height     int
	boxes             []box // Drawing order, never map order.
	under, over, last svgText
}

type boxKind int

const (
	typeBox boxKind = iota
	exampleBox
	noteBox
	constantsBox
)

type box struct {
	kind                      boxKind
	title                     string
	ref                       typeRef
	layer, x, y, w, nameWidth int
	rows                      []row
}

type row struct {
	name, value, tone string
	flag              int
}

func (b box) label() string {
	if b.title != "" || b.kind == noteBox {
		return b.title
	}
	return path.Base(b.ref.dir) + "." + b.ref.name
}

func (b box) height() int    { return headerSize + len(b.rows)*rowHeight + 8 }
func (b box) rowY(i int) int { return b.y + headerSize + 10 + i*rowHeight }

func (b *box) resolve(repo fs.FS) error {
	if b.kind == noteBox {
		return nil
	}
	if b.title != "" {
		words := strings.FieldsFunc(b.title, func(r rune) bool {
			return r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r)
		})
		if !slices.Contains(words, b.ref.name) {
			return fmt.Errorf("title must contain the type name %q", b.ref.name)
		}
	}
	var fields []sourceField
	var err error
	kind := "field"
	if b.kind == constantsBox {
		kind = "constant"
		var underlying string
		underlying, fields, err = b.ref.readConstants(repo)
		if err == nil && b.title == "" {
			b.title = b.label() + " " + underlying
		}
	} else {
		fields, err = b.ref.read(repo)
	}
	if err != nil {
		return err
	}
	rows := make([]row, 0, len(b.rows))
	for _, r := range b.rows {
		text, err := b.ref.lookup(fields, r.name, kind)
		if err != nil {
			return err
		}
		if b.kind != exampleBox {
			r.value = text
		}
		rows = append(rows, r)
	}
	b.rows = rows
	return nil
}

func (f figure) render(repo fs.FS) ([]byte, error) {
	var out svgText
	out.linef(`<!-- drawn from the code by docs/architecture/draw; do not edit by hand -->`)
	out.linef(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" role="img" aria-label="%s">`, f.width, f.height, html.EscapeString(f.claim))
	out.linef("<style>\n%s</style>", style)
	out.linef(`<rect class="bg" width="100%%" height="100%%"/>`)
	out = append(out, f.under...)
	out = append(out, f.over...)
	for _, b := range f.boxes {
		if err := b.resolve(repo); err != nil {
			return nil, fmt.Errorf("drawing %s, box %s: %w; edit %s, then run %s", f.name, b.label(), err, f.file, regenerate)
		}
		if err := b.draw(&out, b.rows); err != nil {
			return nil, fmt.Errorf("drawing %s, box %s: %w", f.name, b.label(), err)
		}
	}
	out = append(out, f.last...)
	out.linef(`</svg>`)
	return out, nil
}

func (b box) draw(out *svgText, rows []row) error {
	note := ""
	if b.kind == noteBox {
		note = " note"
	}
	titleRoom := b.w - 2*boxInset
	if b.kind == exampleBox {
		titleRoom -= valuesSpace
	}
	if excess := float64(utf8.RuneCountInString(b.label()))*titleCharWidth - float64(titleRoom); excess > 0 {
		return fmt.Errorf("title %q overruns by %.2f px", b.label(), excess)
	}
	out.linef(`<rect class="bx%s" x="%d" y="%d" width="%d" height="%d" rx="6"/>`, note, b.x, b.y, b.w, b.height())
	out.linef(`<path class="hd h%d" d="M%d %d V%d a6 6 0 0 1 6 -6 H%d a6 6 0 0 1 6 6 V%d Z"/>`,
		b.layer, b.x, b.y+headerSize, b.y+6, b.x+b.w-6, b.y+headerSize)
	out.linef(`<text class="ttl%s" x="%d" y="%d">%s</text>`, note, b.x+boxInset, b.y+19, html.EscapeString(b.label()))
	if b.kind == exampleBox {
		out.linef(`<text class="values" x="%d" y="%d" text-anchor="end">values</text>`, b.x+b.w-boxInset, b.y+19)
	}
	for i, r := range rows {
		if err := b.checkRow(r); err != nil {
			return err
		}
		y := b.rowY(i) + 4
		if i > 0 {
			out.linef(`<line class="sep" x1="%d" y1="%d" x2="%d" y2="%d"/>`, b.x, y-14, b.x+b.w, y-14)
		}
		tone := ""
		if r.tone != "" {
			tone = " " + r.tone
		}
		out.linef(`<text class="fn" x="%d" y="%d">%s</text><text class="ft%s" x="%d" y="%d">%s</text>`,
			b.x+boxInset, y, html.EscapeString(r.name), tone, b.x+boxInset+b.nameWidth, y, html.EscapeString(r.value))
		if r.flag != 0 {
			out.flag(point{b.x + b.w - flagInset, y - 4}, r.flag)
		}
	}
	return nil
}

func (b box) checkRow(r row) error {
	if excess := float64(utf8.RuneCountInString(r.name))*charWidth - float64(b.nameWidth-6); excess > 0 {
		return fmt.Errorf("row %q name overruns by %.2f px", r.name, excess)
	}
	padding := 6.0
	if r.flag != 0 {
		padding = flagInset + flagRadius + 2
	}
	if excess := float64(utf8.RuneCountInString(r.value))*charWidth - (float64(b.w-boxInset-b.nameWidth) - padding); excess > 0 {
		return fmt.Errorf("row %q value overruns by %.2f px", r.name, excess)
	}
	return nil
}
