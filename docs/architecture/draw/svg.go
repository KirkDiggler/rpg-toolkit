package main

import (
	"fmt"
	"html"
	"strings"
)

type svgText []byte

type point struct{ x, y int }

type direction int

const (
	right direction = iota
	left
	down
	up
)

func (s *svgText) linef(format string, args ...any) {
	*s = append(fmt.Appendf(*s, format, args...), '\n')
}

func (f *figure) band(layer, x, y, w, h int, n, title, path string) {
	f.under.linef(`<rect class="band b%d" x="%d" y="%d" width="%d" height="%d" rx="14"/>`, layer, x, y, w, h)
	tx := x + 20
	if n != "" {
		f.under.linef(`<text class="bandn c%d" x="%d" y="%d">%s</text>`, layer, tx, y+30, html.EscapeString(n))
		tx += 20
	}
	f.under.linef(`<text class="bandt c%d" x="%d" y="%d">%s</text>`, layer, tx, y+30, html.EscapeString(title))
	if path != "" {
		f.under.linef(`<text class="bandp" x="%d" y="%d" text-anchor="end">%s</text>`, x+w-20, y+30, html.EscapeString(path))
	}
}

func (b box) right(i int) point   { return point{b.x + b.w, b.rowY(i)} }
func (b box) left(i int) point    { return point{b.x, b.rowY(i)} }
func (b box) titleLeft() point    { return point{b.x, b.y + 14} }
func (b box) titleRight() point   { return point{b.x + b.w, b.y + 14} }
func (b box) top(dx int) point    { return point{b.x + dx, b.y} }
func (b box) bottom(dx int) point { return point{b.x + dx, b.y + b.height()} }

const arrowSize = 7

func (s *svgText) arrow(p point, dir direction, class string) {
	const half = 4
	a, b := point{p.x - arrowSize, p.y - half}, point{p.x - arrowSize, p.y + half}
	switch dir {
	case left:
		a, b = point{p.x + arrowSize, p.y - half}, point{p.x + arrowSize, p.y + half}
	case down:
		a, b = point{p.x - half, p.y - arrowSize}, point{p.x + half, p.y - arrowSize}
	case up:
		a, b = point{p.x - half, p.y + arrowSize}, point{p.x + half, p.y + arrowSize}
	}
	s.linef(`<polygon class="%s" points="%d,%d %d,%d %d,%d"/>`, class, p.x, p.y, a.x, a.y, b.x, b.y)
}

func (f *figure) curve(p, q point, tone string) {
	mid := float64(p.x+q.x) / 2
	dir, end := right, q.x-arrowSize
	if q.x < p.x {
		dir, end = left, q.x+arrowSize
	}
	d := fmt.Sprintf("M%d %d C%g %d,%g %d,%d %d", p.x, p.y, mid, p.y, mid, q.y, end, q.y)
	f.path(d, tone, p, q, dir, "")
}

func (f *figure) hook(p, q point, tone string, bulge int) {
	d := fmt.Sprintf("M%d %d C%d %d,%d %d,%d %d", p.x, p.y, p.x+bulge, p.y, q.x+bulge, q.y, q.x+arrowSize, q.y)
	f.path(d, tone, p, q, left, "")
}

func (f *figure) path(d, tone string, p, q point, dir direction, extra string) {
	class := "e e" + tone
	if extra != "" {
		class += " " + extra
	}
	f.over.linef(`<path class="%s" d="%s"/>`, class, html.EscapeString(d))
	fill := "f" + tone
	f.over.linef(`<circle class="%s" cx="%d" cy="%d" r="3.2"/>`, fill, p.x, p.y)
	f.over.arrow(q, dir, fill)
}

func (f *figure) label(x, y int, text, tone string) {
	for i, line := range strings.Split(text, "\n") {
		f.over.linef(`<text class="elab c%s" x="%d" y="%d">%s</text>`, tone, x, y+i*15, html.EscapeString(line))
	}
}

func (s *svgText) flag(p point, n int) {
	s.linef(`<circle class="flagc" cx="%d" cy="%d" r="%g"/><text class="flagt" x="%d" y="%d">%d</text>`, p.x, p.y, flagRadius, p.x, p.y+4, n)
}

func (f *figure) flag(x, y, n int) { f.last.flag(point{x, y}, n) }
