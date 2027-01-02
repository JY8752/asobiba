package main

import (
	"fmt"
	"image"
	"math/bits"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
)

func (m model) keyboardView() string {
	keys := m.keyboardKeys()
	top := keys[0].bounds.Min.Y - m.keyboardPreviewHeight() - 1
	lines := make([]string, m.height)
	put := func(x, y int, text string) {
		lines[y] += strings.Repeat(" ", x-lipgloss.Width(lines[y])) + text
	}
	center := func(y int, text string) { put((m.width-lipgloss.Width(text))/2, y, text) }
	center(top, colorful(m.gameTitle(ScreenKeyboard), 0))
	draw := func(r image.Rectangle, label, glyph, ink, paper, rim string) {
		face := lipgloss.NewStyle().Foreground(lipgloss.Color(ink)).Background(lipgloss.Color(paper)).
			Width(r.Dx()).Align(lipgloss.Center).Bold(true)
		put(r.Min.X, r.Min.Y, face.Render(label))
		put(r.Min.X, r.Min.Y+1, face.Render(glyph))
		if r.Dy() == 3 {
			shadow := lipgloss.NewStyle().Foreground(lipgloss.Color(rim)).Render(strings.Repeat("▀", r.Dx()))
			put(r.Min.X, r.Min.Y+2, shadow)
		}
	}
	previewColor := palette[4]
	for i, key := range keys {
		color := palette[i%len(palette)]
		lit := m.keyboard.lit&(1<<i) != 0
		last := m.keyboard.last == key.glyph
		if last {
			previewColor = color
		}
		label := strings.ToUpper(key.key)
		ink, paper, rim := color, "#302A48", "#504466"
		if lit {
			ink, paper, rim = "#20172E", color, color
			label += "·"
		}
		if last {
			paper, rim = "#FFF4C9", "#FFB45E"
			label = "▸" + strings.ToUpper(key.key)
		}
		if key.glyph >= '0' && key.glyph <= '9' {
			label = "·"
			if lit {
				label = "✦"
			}
			if last {
				label = "★"
			}
		}
		draw(key.bounds, label, string(key.glyph), ink, paper, rim)
	}
	draw(keyboardEnterBounds(keys), "Enter", "けす", "#E1F4FF", "#394563", "#556586")
	for i, line := range m.keyboardReadout(len(keys), previewColor) {
		center(top+1+i, line)
	}
	center(keys[len(keys)-1].bounds.Max.Y, "クリック  Space: リセット  Esc: もどる")
	return strings.Join(lines, "\n")
}

func (m model) keyboardReadout(total int, color string) []string {
	art := "すうじ  0〜100"
	label := "キーを おしてね"
	if ch := m.keyboard.last; ch != 0 {
		if ch >= '0' && ch <= '9' {
			digits := strconv.Itoa(m.keyboard.number)
			label = "「" + digits + "」"
			art = keyboardNumber(digits)
		} else {
			label = fmt.Sprintf("「%c」", ch)
			art = compactKana(ch)
		}
	}
	count := bits.OnesCount32(m.keyboard.lit)
	status := fmt.Sprintf("%d / %d", count, total)
	glass := lipgloss.NewStyle().Height(m.keyboardPreviewHeight()).Align(lipgloss.Center, lipgloss.Center).Bold(true)
	preview := glass.Width(22).Background(lipgloss.Color("#1F2038")).Foreground(lipgloss.Color(color)).Render(art)
	mark := " "
	if count == total {
		mark = "★ ぜんぶ！ ★"
	}
	info := glass.Width(18).Background(lipgloss.Color("#2B2443")).Foreground(lipgloss.Color("#F6EDFF")).
		Render(label + "\n" + status + "\n" + mark)
	return strings.Split(lipgloss.JoinHorizontal(lipgloss.Top, preview, info), "\n")
}

func keyboardNumber(digits string) string {
	pixels := [2]string{"  ", "██"}
	if len(digits) == 3 {
		pixels = [2]string{" ", "█"}
	}
	var lines [7]string
	for i, ch := range digits {
		for y, dots := range balloonDigits[ch-'0'] {
			if i > 0 {
				lines[y] += " "
			}
			for x := 4; x >= 0; x-- {
				lines[y] += pixels[(dots>>x)&1]
			}
		}
	}
	return strings.Join(lines[:], "\n")
}
