package main

import (
	"fmt"
	"image"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
)

type tvLayout struct {
	set, remote image.Rectangle
}

func (m model) tvLayout() tvLayout {
	w, h := min(m.width, 88), min(m.height-2, 22)
	x, y := (m.width-w)/2, (m.height-h)/2
	remoteWidth, gap := 12, 2
	if w >= 60 {
		remoteWidth, gap = 16, 4
	}
	right := x + w
	top := (m.height - 16) / 2
	return tvLayout{
		set:    image.Rect(x, y, right-remoteWidth-gap, y+h),
		remote: image.Rect(right-remoteWidth, top, right, top+16),
	}
}

type tvButton struct {
	key, label, color string
	bounds            image.Rectangle
}

func (m model) tvButtons(r image.Rectangle) []tvButton {
	var buttons []tvButton
	add := func(slot int, key, label, color string) {
		y := r.Min.Y + 1 + 2*slot
		buttons = append(buttons, tvButton{key, label, color, image.Rect(r.Min.X+2, y, r.Max.X-2, y+2)})
	}
	for i, ch := range []rune(m.rows()[m.tv.row]) {
		key := strconv.Itoa(i + 1)
		add(i, key, key+"  "+string(ch), palette[i])
	}
	add(5, "up", "↑ まえ", "#F2ECFF")
	add(6, "down", "↓ つぎ", "#F2ECFF")
	return buttons
}

func (m *model) tvClick(x, y int) {
	if !m.tvFits() {
		return
	}
	for _, button := range m.tvButtons(m.tvLayout().remote) {
		if image.Pt(x, y).In(button.bounds) {
			m.tvKey(button.key)
			return
		}
	}
}

func (m model) tvView() string {
	l := m.tvLayout()
	lines := make([]string, m.height)
	put := func(x, y int, text string) {
		lines[y] += strings.Repeat(" ", x-lipgloss.Width(lines[y])) + text
	}
	center := func(y int, text string) { put((m.width-lipgloss.Width(text))/2, y, text) }
	center(l.set.Min.Y-1, colorful(m.gameTitle(ScreenTV), 0))
	for i, line := range m.tvSet(l.set.Dx(), l.set.Dy()) {
		put(l.set.Min.X, l.set.Min.Y+i, line)
	}
	for i, line := range m.tvRemote(l.remote) {
		put(l.remote.Min.X, l.remote.Min.Y+i, line)
	}
	hint := "クリック / ←→: もじ  ↑↓: ぎょう  Esc: もどる"
	if lipgloss.Width(hint) > m.width {
		hint = "←→: もじ  ↑↓: ぎょう  Esc: もどる"
	}
	center(l.set.Max.Y, hint)
	return strings.Join(lines, "\n")
}

func (m model) tvRemote(r image.Rectangle) []string {
	body := lipgloss.NewStyle().Foreground(lipgloss.Color("#242044")).Background(lipgloss.Color("#B1A6DB")).Bold(true)
	lines := make([]string, r.Dy())
	for i := range lines {
		lines[i] = body.Render(strings.Repeat(" ", r.Dx()))
	}
	edge := lipgloss.NewStyle().Foreground(lipgloss.Color("#B1A6DB"))
	lines[0] = edge.Render("▄") + body.Width(r.Dx()-2).Align(lipgloss.Center).Render("リモコン") + edge.Render("▄")
	lines[r.Dy()-1] = edge.Render("▀") + body.Render(strings.Repeat(" ", r.Dx()-2)) + edge.Render("▀")
	side := body.Render("  ")
	for slot, b := range m.tvButtons(r) {
		i := b.bounds.Min.Y - r.Min.Y
		face := body.Background(lipgloss.Color(b.color)).Width(b.bounds.Dx()).Align(lipgloss.Center)
		shadow := body.Foreground(lipgloss.Color("#635590"))
		if slot+1 == m.tv.channel {
			face = face.Foreground(lipgloss.Color(b.color)).Background(lipgloss.Color("#102438"))
			shadow = shadow.Foreground(lipgloss.Color(b.color))
			b.label = "▶" + b.label + "◀"
		}
		lines[i] = side + face.Render(b.label) + side
		lines[i+1] = side + shadow.Render(strings.Repeat("▀", b.bounds.Dx())) + side
	}
	return lines
}

func (m model) tvSet(w, h int) []string {
	trim := lipgloss.NewStyle().Foreground(lipgloss.Color("#FFAE61"))
	caseStyle := trim.Background(lipgloss.Color("#FFAE61")).Foreground(lipgloss.Color("#6C352A"))
	center := func(s string) string { return lipgloss.PlaceHorizontal(w, lipgloss.Center, s) }
	lines := []string{center(trim.Render("●╲  ╱●"))}
	if h >= 21 {
		lines = []string{center(trim.Render("●    ●")), center(trim.Render("╲  ╱"))}
	}
	lines = append(lines, trim.Render("▄")+caseStyle.Render(strings.Repeat(" ", w-2))+trim.Render("▄"))
	side := caseStyle.Render("  ")
	for _, line := range m.tvPicture(w-4, h-len(lines)-2) {
		lines = append(lines, side+line+side)
	}
	grille := caseStyle.Width(w).Align(lipgloss.Center).Render("≡≡≡   あそびば   ≡≡≡")
	feet := center(trim.Render("▀▀▀▀" + strings.Repeat(" ", w-16) + "▀▀▀▀"))
	return append(lines, grille, feet)
}

func (m model) tvPicture(w, h int) []string {
	glass := lipgloss.NewStyle().Background(lipgloss.Color("#102438")).Foreground(lipgloss.Color("#F6F4FC"))
	lines := make([]string, h)
	if m.tv.channel == 0 {
		var bars string
		for i, color := range palette {
			width := (i+1)*w/len(palette) - i*w/len(palette)
			bars += glass.Background(lipgloss.Color(color)).Render(strings.Repeat(" ", width))
		}
		for y := range lines {
			lines[y] = bars
			if y >= h/2-1 && y <= h/2+1 {
				lines[y] = glass.Render(strings.Repeat(" ", w))
			}
		}
		lines[h/2] = glass.Width(w).Align(lipgloss.Center).Bold(true).Render("リモコンを おしてね")
		return lines
	}
	i := m.tv.channel - 1
	ch := []rune(m.rows()[m.tv.row])[i]
	ink := glass.Foreground(lipgloss.Color(palette[i]))
	lines[0] = ink.Width(w).Bold(true).Render(fmt.Sprintf(" CH %02d  「%c」", i+1, ch))
	var glyph string
	if w >= dotKanaWidth*2 && h >= 16 {
		var rows []string
		for _, dots := range dotKanaPatterns[ch] {
			rows = append(rows, dotKanaLine(dots, 2))
		}
		glyph = strings.Join(rows, "\n")
	} else {
		glyph = compactKana(ch)
	}
	picture := ink.Width(w).Height(h-2).Align(lipgloss.Center, lipgloss.Center).Render(glyph)
	copy(lines[1:], strings.Split(picture, "\n"))
	lines[h-1] = glass.Render(strings.Repeat(" ", w))
	return lines
}
