package main

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
)

const (
	lightsPause  = 16 // Leave the whole row glowing for 1.6 seconds.
	lightsReplay = "[ もういちど ]"
)

type lightsState struct {
	row, lit     int
	pause, flash int
	retry        bool
}

func (m model) lightsFit() bool { return m.width >= 40 && m.height >= 18 }

func (m model) lightsDone() bool {
	return m.lights.row == len(m.rows())-1 && m.lights.lit == len([]rune(m.rows()[m.lights.row]))
}

func (m *model) lightBulb(i int) {
	s := &m.lights
	if s.pause > 0 || i < s.lit {
		return
	}
	s.retry = i != s.lit
	if s.retry {
		return
	}
	s.lit++
	s.flash = 5
	if s.lit == len([]rune(m.rows()[s.row])) && !m.lightsDone() {
		s.pause = lightsPause
	}
}

func (m *model) tickLights() {
	if !m.lightsFit() {
		return
	}
	if m.lights.flash > 0 {
		m.lights.flash--
	}
	if m.lights.pause > 0 {
		m.lights.pause--
		if m.lights.pause == 0 {
			m.lights = lightsState{row: m.lights.row + 1}
		}
	}
}

func (m *model) lightsKey(key string) {
	if !m.lightsFit() {
		return
	}
	if m.lightsDone() {
		if key == "r" || key == "R" {
			m.openScreen(ScreenLights)
		}
		return
	}
	if key == "enter" || key == "space" || key == " " {
		m.lightBulb(m.lights.lit)
	}
}

type lightsLayout struct {
	left, top, stride, height int
	bulb, house               []string
}

func (m model) lightsLayout() lightsLayout {
	l := lightsLayout{height: 18, bulb: smallBulb, house: smallHouse}
	if m.width >= 80 && m.height >= 23 {
		l.height, l.bulb, l.house = min(24, m.height), bigBulb, bigHouse
	}
	l.stride = min(len(l.bulb[0])+4, m.width/5)
	n := len([]rune(m.rows()[m.lights.row]))
	l.left, l.top = (m.width-n*l.stride)/2, (m.height-l.height)/2
	return l
}

func (l lightsLayout) bulbY(i int) int { return l.top + 4 + i%2 }
func (l lightsLayout) bulbX(i int) int { return l.left + i*l.stride + (l.stride-len(l.bulb[0]))/2 }
func (l lightsLayout) replayY() int    { return l.top + l.height - 2 }

func (m *model) lightsClick(x, y int) {
	if !m.lightsFit() {
		return
	}
	l := m.lightsLayout()
	if m.lightsDone() {
		w := lipgloss.Width(lightsReplay)
		left := (m.width - w) / 2
		if y == l.replayY() && x >= left && x < left+w {
			m.openScreen(ScreenLights)
		}
		return
	}
	for i := range []rune(m.rows()[m.lights.row]) {
		dx, dy := x-l.bulbX(i), y-l.bulbY(i)
		if dx >= 0 && dx < len(l.bulb[0]) && dy >= 1 && dy < len(l.bulb)/2 {
			m.lightBulb(i)
			return
		}
	}
}

// Two pixel rows share a terminal row. The spaces marked with @ hold a full-width kana.
var bigBulb = []string{
	".......||.......",
	".......||.......",
	".....ssssss.....",
	".....SssssS.....",
	".....SSSSSS.....",
	".....ssssss.....",
	".....eeeeee.....",
	"....egggggge....",
	"...egggggggge...",
	"..eghhggggggge..",
	".eghhggggggggge.",
	".eghgggggggggge.",
	".eggggg@@ggggge.",
	".eggggg@@ggggge.",
	".egggggggggggge.",
	"..egggggggggge..",
	"...egggggggge...",
	"....eeggggee....",
	"......eeee......",
	"................",
}

var smallBulb = []string{
	"...||...",
	"...||...",
	"..ssss..",
	"..SSSS..",
	"..eeee..",
	".ehggge.",
	"ehggggge",
	"egggggge",
	"egg@@gge",
	"egg@@gge",
	".egggge.",
	"..eeee..",
}

var bigHouse = []string{
	".......rr.......",
	"......rrrr.rr...",
	".....rrrrrrrr...",
	"....rrrrrrrr....",
	"...rrrrrrrrrr...",
	"..rrrrrrrrrrrr..",
	"...wwwwwwwwww...",
	"...wggwddwggw...",
	"...wggwddwggw...",
	"...wwwwddwwww...",
}

var smallHouse = []string{
	"...rr...",
	"..rrrr..",
	".rrrrrr.",
	"rrrrrrrr",
	".wwwwww.",
	".wggggw.",
	".wggggw.",
	".wwwwww.",
}

const night = "#131933"

func lightInk(fg, bg string) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(fg)).Background(lipgloss.Color(bg))
}

func lightArt(art []string, colors map[byte]string, ch rune) []string {
	lines := make([]string, len(art)/2)
	for y := range lines {
		upper, lower := art[2*y], art[2*y+1]
		var line strings.Builder
		for x := 0; x < len(upper); {
			if upper[x] == '@' {
				line.WriteString(lightInk(colors['@'], colors['g']).Bold(true).Render(string(ch)))
				x += 2
				continue
			}
			end := x + 1
			for end < len(upper) && upper[end] == upper[x] && lower[end] == lower[x] {
				end++
			}
			pixel := "▀"
			if upper[x] == lower[x] {
				pixel = "█"
				if upper[x] == '.' || upper[x] == 'g' {
					pixel = " "
				}
			}
			line.WriteString(lightInk(colors[upper[x]], colors[lower[x]]).Render(strings.Repeat(pixel, end-x)))
			x = end
		}
		lines[y] = line.String()
	}
	return lines
}

func (m model) lightsView() string {
	s, l := m.lights, m.lightsLayout()
	row := []rune(m.rows()[s.row])
	total := s.lit
	for _, prev := range m.rows()[:s.row] {
		total += len([]rune(prev))
	}
	ink := lightInk("#EDF2FF", night)
	gold := lightInk("#FFDF82", night).Bold(true)
	lines := make([]string, m.height)
	put := func(x, y int, text string) {
		lines[y] += ink.Render(strings.Repeat(" ", x-lipgloss.Width(lines[y]))) + text
	}
	center := func(y int, text string) { put((m.width-lipgloss.Width(text))/2, y, text) }
	if m.width >= 64 {
		stars := lightInk("#829EDD", night)
		put(m.width/2-28, l.top+1, stars.Render("✦    ·     ✧"))
		put(m.width/2+16, l.top+1, stars.Render("✧     ·    ✦"))
	}
	center(l.top, ink.Bold(true).Render(m.currentMenuItems()[ScreenLights-1])+gold.Render(fmt.Sprintf("   %d / %d", total, len(m.kana()))))
	switch {
	case m.lightsDone():
		center(l.top+2, gold.Render("★ ぜんぶ ついたね！ ★"))
		center(l.replayY(), gold.Render(lightsReplay))
		center(l.replayY()+1, ink.Render("R もういちど   Esc もどる"))
	case s.pause > 0:
		center(l.top+2, gold.Render("★ "+string(row)+" ぴかぴか！ ★"))
	default:
		prompt := "「%c」の でんきを つけよう"
		if s.retry {
			prompt = "「%c」は どこかな？"
		}
		center(l.top+2, gold.Render(fmt.Sprintf(prompt, row[s.lit])))
	}
	if !m.lightsDone() {
		center(l.replayY()+1, ink.Render("クリック / Enter   Esc もどる"))
	}

	for i, ch := range row {
		x, y := l.bulbX(i), l.bulbY(i)
		mid := x + len(l.bulb[0])/2
		color := palette[(i+s.row)%len(palette)]
		colors := map[byte]string{
			'.': night, '|': "#68759A", 's': "#9AA6C9", 'S': "#58668D",
			'e': "#596D9D", 'g': "#2E3D68", 'h': "#869ECD", '@': "#EDF2FF",
			'r': "#48598B", 'w': "#28355C", 'd': "#151D3C",
		}
		if i < s.lit {
			colors['g'], colors['e'], colors['h'], colors['@'] = color, "#FFF1BB", "#FFFFFF", "#241737"
			colors['s'] = "#FFDD84"
			if i == s.lit-1 && s.flash >= 4 {
				colors['g'], colors['e'] = "#FFF6CB", color
			}
		} else if i == s.lit {
			colors['e'] = "#FFE28A"
		}
		if i%2 == 1 {
			put(mid-1, y-1, lightInk(colors['|'], night).Render("██"))
		}
		for dy, line := range lightArt(l.bulb, colors, ch) {
			put(x, y+dy, line)
		}
		markerY := y + len(l.bulb)/2
		if i == s.lit {
			put(mid-1, markerY, gold.Render("▲"))
		} else if i < s.lit {
			spark := "✦  ·"
			if (m.ticks/4+i)%2 == 0 {
				spark = "·  ✦"
			}
			if i == s.lit-1 && s.flash > 0 {
				spark = "✧ ✦  ✧"
				if s.flash <= 2 {
					spark = "· ✧  ✦ ·"
				}
			}
			put(mid-lipgloss.Width(spark)/2, markerY, lightInk(color, night).Render(spark))
		}
		for dy, line := range lightArt(l.house, colors, ch) {
			put(x, l.replayY()-len(l.house)/2+dy, line)
		}
	}
	for y, line := range lines {
		lines[y] += ink.Render(strings.Repeat(" ", m.width-lipgloss.Width(line)))
	}
	return strings.Join(lines, "\n")
}
