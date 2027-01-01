package main

import (
	"fmt"
	"image"
	"strings"

	"charm.land/lipgloss/v2"
)

type doorsState struct {
	row, cursor int
	open        [5]bool
}

func (m model) doorsFit() bool { return m.width >= 40 && m.height >= 18 }

func (m *model) changeDoorRow(step int) {
	n := len(m.rows())
	m.doors = doorsState{row: (m.doors.row + step + n) % n}
}

func (m *model) toggleDoor(i int) {
	m.doors.cursor = i
	m.doors.open[i] = !m.doors.open[i]
}

func (m *model) doorsKey(key string) {
	if !m.doorsFit() {
		return
	}
	n := len([]rune(m.rows()[m.doors.row]))
	s := &m.doors
	switch key {
	case "left":
		s.cursor = (s.cursor + n - 1) % n
	case "right":
		s.cursor = (s.cursor + 1) % n
	case "up":
		m.changeDoorRow(-1)
	case "down":
		m.changeDoorRow(1)
	case "enter", "space", " ":
		m.toggleDoor(s.cursor)
	}
}

const (
	doorsPrev = "[ ↑ まえ ]"
	doorsNext = "[ つぎ ↓ ]"
)

type doorsLayout struct {
	first, prev, next image.Rectangle
	gap               int
}

func (m model) doorsLayout(count int) doorsLayout {
	gap := 1
	if m.width >= 78 {
		gap = 2
	}
	w := min(14, (m.width-4*gap)/5)
	h := 7
	if w >= 12 && m.height >= 19 {
		h = 9
		if m.height >= 21 {
			h = 11
		}
	}
	x := (m.width - count*w - (count-1)*gap) / 2
	y := (m.height-h-10)/2 + 4
	controls := y + h + 3
	margin := (m.width - 36) / 2
	return doorsLayout{
		first: image.Rect(x, y, x+w, y+h),
		prev:  image.Rect(margin, controls, margin+lipgloss.Width(doorsPrev), controls+1),
		next:  image.Rect(m.width-margin-lipgloss.Width(doorsNext), controls, m.width-margin, controls+1),
		gap:   gap,
	}
}

func (l doorsLayout) door(i int) image.Rectangle {
	return l.first.Add(image.Pt(i*(l.first.Dx()+l.gap), 0))
}

func (m *model) doorsClick(x, y int) {
	if !m.doorsFit() {
		return
	}
	row := []rune(m.rows()[m.doors.row])
	l, p := m.doorsLayout(len(row)), image.Pt(x, y)
	switch {
	case p.In(l.prev):
		m.changeDoorRow(-1)
	case p.In(l.next):
		m.changeDoorRow(1)
	default:
		for i := range row {
			if p.In(l.door(i)) {
				m.toggleDoor(i)
				return
			}
		}
	}
}

func (m model) doorsView() string {
	s := m.doors
	row, hiragana := []rune(m.rows()[s.row]), []rune(gojuonRows[s.row])
	l := m.doorsLayout(len(row))
	wall := lipgloss.NewStyle().Foreground(lipgloss.Color("#F6E9FF")).Background(lipgloss.Color("#241B34"))
	gold := wall.Bold(true).Foreground(lipgloss.Color("#FFE283"))
	lines := make([]string, m.height)
	put := func(x, y int, text string) {
		lines[y] += wall.Render(strings.Repeat(" ", x-lipgloss.Width(lines[y]))) + text
	}
	center := func(y int, text string) { put((m.width-lipgloss.Width(text))/2, y, text) }
	top := l.first.Min.Y
	center(top-4, gold.Render(m.gameTitle(ScreenDoors)))
	center(top-3, wall.Render("ドアの なかは なにかな？"))

	for i, label := range row {
		r := l.door(i)
		selected := i == s.cursor
		color := palette[i]
		edge := wall.Foreground(lipgloss.Color(color))
		if selected {
			put(r.Min.X+(r.Dx()-1)/2, r.Min.Y-1, gold.Render("▼"))
			edge = gold
		}
		face := wall.Background(lipgloss.Color(color)).Foreground(lipgloss.Color("#241B34"))
		inside := wall.Background(lipgloss.Color("#FFF2CB")).Foreground(lipgloss.Color("#392338"))
		thing := doorThings[hiragana[i]]
		for dy, line := range drawDoor(label, thing, r.Dx(), r.Dy(), s.open[i], edge, face, inside) {
			put(r.Min.X, r.Min.Y+dy, line)
		}
		if s.open[i] {
			for dy, line := range doorCaption(thing.word, label, m.katakanaMode, r.Dx(), inside) {
				put(r.Min.X, r.Max.Y+dy, line)
			}
		}
	}

	controls := l.prev.Min.Y
	put(l.prev.Min.X, controls, gold.Render(doorsPrev))
	center(controls, wall.Render(fmt.Sprintf("%d / %d", s.row+1, len(m.rows()))))
	put(l.next.Min.X, controls, gold.Render(doorsNext))
	center(controls+1, wall.Render("クリック / ← → と Enter・Space"))
	center(controls+2, wall.Render("Esc: もどる"))
	for y, line := range lines {
		lines[y] += wall.Render(strings.Repeat(" ", m.width-lipgloss.Width(line)))
	}
	return strings.Join(lines, "\n")
}

func drawDoor(label rune, thing doorThing, width, height int, open bool, edge, face, inside lipgloss.Style) []string {
	w := width - 2
	body := func(text string) string { return edge.Render("║") + text + edge.Render("║") }
	rule := func(l, fill, r string) string { return edge.Render(l + strings.Repeat(fill, w) + r) }
	lines := make([]string, height)
	lines[0] = rule("╔", "═", "╗")
	lines[1] = body(face.Width(w).Align(lipgloss.Center).Bold(true).Render(string(label)))
	lines[2] = rule("╟", "─", "╢")
	lines[height-1] = rule("╚", "═", "╝")
	if open {
		picture := thing.draw(w, height-4, inside)
		for i, line := range picture {
			lines[3+i] = body(line)
		}
		return lines
	}
	for y := 3; y < height-1; y++ {
		panel := "│" + strings.Repeat(" ", w-2) + "│"
		switch y {
		case 3:
			panel = "┌" + strings.Repeat("─", w-2) + "┐"
		case height - 2:
			panel = "└" + strings.Repeat("─", w-2) + "┘"
		case height/2 + 1:
			panel = "│" + strings.Repeat(" ", w-3) + "●│"
		}
		lines[y] = body(face.Render(panel))
	}
	return lines
}

func (thing doorThing) draw(width, height int, ink lipgloss.Style) []string {
	box := ink.Width(width).Height(height).Align(lipgloss.Center, lipgloss.Center)
	content := thing.emoji
	if height >= 5 {
		box = box.Background(lipgloss.Color(doorColors['.']))
		content = strings.Join(pixelArt(thing.picture, doorColors, 0), "\n")
	}
	return strings.Split(box.Render(content), "\n")
}

func doorCaption(word string, label rune, katakana bool, width int, ink lipgloss.Style) []string {
	if katakana {
		word = strings.Map(func(ch rune) rune {
			if 'ぁ' <= ch && ch <= 'ゖ' {
				return ch + ('ァ' - 'ぁ')
			}
			return ch
		}, word)
	}
	chars := []rune(word)
	lines := [][]rune{chars}
	if lipgloss.Width(word) > width {
		lines = [][]rune{chars[:len(chars)/2], chars[len(chars)/2:]}
	}
	caption := make([]string, len(lines))
	for i, line := range lines {
		x := (width - 2*len(line)) / 2
		caption[i] = ink.Render(strings.Repeat(" ", x))
		for _, ch := range line {
			style := ink
			if ch == label {
				style = style.Foreground(lipgloss.Color("#8B2055")).Bold(true).Underline(true)
			}
			caption[i] += style.Render(string(ch))
		}
		caption[i] += ink.Render(strings.Repeat(" ", width-x-2*len(line)))
	}
	return caption
}
