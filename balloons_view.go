package main

import (
	"fmt"
	"image"
	"math"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
)

// The sky deepens from morning blue to midnight every ten numbers.
var balloonSkies = []string{
	"#246DA2", "#237BA0", "#1D828D", "#28748C", "#486FA5",
	"#7166A3", "#A65C86", "#804C87", "#554581", "#293965", "#121D42",
}

var balloonColors = [][2]string{
	{"#FF829B", "#D84974"}, {"#FFD763", "#EA963D"}, {"#63E6C7", "#23ADAC"},
	{"#D1A4FF", "#9E71DE"}, {"#80DBFF", "#46A0E1"},
}

// Five columns by seven pixels, packed two pixel rows per terminal line.
var balloonDigits = [10][7]byte{
	{14, 17, 17, 17, 17, 17, 14}, {4, 12, 4, 4, 4, 4, 14}, {14, 17, 1, 2, 4, 8, 31},
	{30, 1, 1, 14, 1, 1, 30}, {2, 6, 10, 18, 31, 2, 2}, {31, 16, 16, 30, 1, 1, 30},
	{14, 16, 16, 30, 17, 17, 14}, {31, 1, 2, 4, 8, 8, 8}, {14, 17, 17, 14, 17, 17, 14},
	{14, 17, 17, 15, 1, 1, 14},
}

func balloonNumber(n int) string {
	var lines [4]string
	for i, ch := range strconv.Itoa(n) {
		digit := balloonDigits[ch-'0']
		for y := range lines {
			if i > 0 {
				lines[y] += " "
			}
			for x := 4; x >= 0; x-- {
				top := (digit[2*y] >> x) & 1
				var bottom byte
				if 2*y+1 < len(digit) {
					bottom = (digit[2*y+1] >> x) & 1
				}
				lines[y] += string([4]rune{' ', '▀', '▄', '█'}[top+2*bottom])
			}
		}
	}
	return strings.Join(lines[:], "\n")
}

type balloonScene struct {
	*lipgloss.Canvas
	sky string
}

func (s balloonScene) put(x, y int, text string) {
	layer := lipgloss.NewLayer(text)
	layer.Draw(s.Canvas, image.Rect(x, y, x+layer.Width(), y+layer.Height()))
}

func (s balloonScene) center(x, y int, text string) {
	s.put(x-lipgloss.Width(text)/2, y, text)
}

func (s balloonScene) skyText(fg string) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(fg)).Background(lipgloss.Color(s.sky))
}

func (s balloonScene) balloon(r image.Rectangle, n, tick int, color [2]string) {
	mid := r.Min.X + r.Dx()/2
	face, rim := s.skyText(color[0]), s.skyText(color[1])
	insets := []int{2, 0, 0, 1, 2}
	if r.Dy() == 9 {
		insets = []int{4, 2, 1, 0, 0, 0, 1, 2, 5}
	}
	for y, inset := range insets {
		w := r.Dx() - 2*inset
		line := face.Render(strings.Repeat("█", w-1)) + rim.Render("█")
		if y == 0 {
			line = face.Render("▄" + strings.Repeat("█", w-2) + "▄")
		} else if y == len(insets)-1 {
			line = rim.Render(strings.Repeat("▀", w))
		}
		s.put(r.Min.X+inset, r.Min.Y+y, line)
	}
	ink := lipgloss.NewStyle().Foreground(lipgloss.Color("#202348")).Background(lipgloss.Color(color[0]))
	if r.Dy() == 9 {
		s.put(r.Min.X+3, r.Min.Y+1, ink.Foreground(lipgloss.Color("#FFF6E8")).Render("▄█"))
		s.center(mid, r.Min.Y+3, ink.Render(balloonNumber(n)))
	} else {
		s.center(mid, r.Min.Y+2, ink.Bold(true).Render(strconv.Itoa(n)))
	}
	s.put(mid, r.Max.Y-1, rim.Render("◆"))
	s.put(mid, r.Max.Y, s.skyText("#E0F6FF").Render("│"))
	if r.Max.Y+1 < s.Height()-4 {
		tail := "╰╮"
		if tick >= 4 {
			tail = "╭╯"
			mid--
		}
		s.put(mid, r.Max.Y+1, s.skyText("#E0F6FF").Render(tail))
	}
}

func (s balloonScene) sparks(x, y, radius int, color string) {
	for i := range 12 {
		angle := math.Pi * float64(i) / 6
		dx := int(math.Round(float64(radius) * 2 * math.Cos(angle)))
		dy := int(math.Round(float64(radius) * math.Sin(angle)))
		if x+dx < 0 || x+dx >= s.Width() || y+dy < 0 || y+dy >= s.Height() {
			continue
		}
		mark := "✦"
		if i%2 == 0 {
			mark = "·"
		}
		s.put(x+dx, y+dy, s.skyText(color).Render(mark))
	}
}

func (s balloonScene) scenery(stage int) lipgloss.Style {
	w, h := s.Width(), s.Height()
	s.Compose(lipgloss.NewLayer(s.skyText("#FFFFFF").Width(w).Height(h).Render(" ")))
	if stage >= 6 {
		for i := range w / 5 {
			s.put((i*23+3)%w, (i*7+1)%(h-5), s.skyText("#BDCAF4").Render("·"))
		}
	}
	cloud := "#C6EBF6"
	if stage >= 5 {
		cloud = "#F6C3D6"
	}
	if stage >= 8 {
		cloud = "#878CCA"
	}
	for _, x := range []int{1, w - 15} {
		if w >= 60 {
			s.put(x, 1, s.skyText(cloud).Render("    ▂▆██▆▂"))
			s.put(x, 2, s.skyText(cloud).Render(" ▂▆████████▆▂"))
		}
	}
	edge := "▁▂▄▆▇██▇▆▄▅▇██▇▅▄▂"
	s.put(0, h-4, s.skyText(cloud).Render(string([]rune(strings.Repeat(edge, w/lipgloss.Width(edge)+1))[:w])))
	footer := lipgloss.NewStyle().Background(lipgloss.Color(cloud)).Foreground(lipgloss.Color("#16213E"))
	s.put(0, h-3, footer.Width(w).Height(3).Render(" "))
	return footer
}

func (m model) balloonView() string {
	b := m.balloons
	stage := b.first / 10
	s := balloonScene{lipgloss.NewCanvas(m.width, m.height), balloonSkies[stage]}
	mid := m.width / 2
	white := s.skyText("#FFFFFF").Bold(true)
	gold := s.skyText("#FFEA87").Bold(true)
	footer := s.scenery(stage)
	if b.next > balloonGoal {
		for i, x := range []int{m.width / 5, m.width * 4 / 5, mid} {
			s.sparks(x, m.height/2-1, 1+(m.ticks+i*3)%5, palette[(m.color+i)%len(palette)])
		}
		s.center(mid, 2, gold.Render("★ 100まで できたね！ ★"))
		s.center(mid, m.height/2-3, gold.Render(balloonNumber(100)))
		r := m.balloonReplayRect()
		s.put(r.Min.X, r.Min.Y, white.Render(balloonReplay))
		s.center(mid, m.height-2, footer.Bold(true).Render("R もういちど   Esc もどる"))
		return s.Render()
	}

	s.center(mid, 0, white.Render(m.currentMenuItems()[ScreenBalloons-1]))
	prompt := fmt.Sprintf("「%d」を さがそう！", b.next)
	switch {
	case b.cleared():
		prompt = "★ ぜんぶ われたね！ ★"
	case b.retry:
		prompt = fmt.Sprintf("「%d」は どこかな？", b.next)
	case b.typed != "":
		prompt = fmt.Sprintf("%d   →   %s%s", b.next, b.typed, strings.Repeat("_", len(strconv.Itoa(b.next))-len(b.typed)))
	}
	s.center(mid, 2, gold.Render(prompt))
	for i, n := range b.numbers[:b.count()] {
		r := m.balloonRect(i)
		color := balloonColors[(i+stage)%len(balloonColors)]
		if n == balloonGoal {
			color = balloonColors[1]
		}
		if n >= b.next {
			s.balloon(r, n, (m.ticks+i*3)%8, color)
			continue
		}
		x, y := r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2
		if n == b.next-1 && b.burst > 0 {
			s.sparks(x, y, min(r.Dx()/4, 1+(balloonBurstTicks-b.burst)/2), color[0])
		}
		s.center(x, y, gold.Render("★"))
	}
	var trail strings.Builder
	for i := stage * 10; i <= min(stage*10+9, balloonGoal); i++ {
		style := footer
		if i == b.next {
			style = style.Bold(true).Background(lipgloss.Color("#192945")).Foreground(lipgloss.Color("#FFEA87"))
		}
		trail.WriteString(style.Render(fmt.Sprintf(" %d ", i)))
	}
	s.center(mid, m.height-3, trail.String())
	s.center(mid, m.height-1, footer.Render("クリック / すうじキー   Esc もどる"))
	return s.Render()
}
