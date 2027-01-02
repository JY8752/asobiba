package main

import (
	"fmt"
	"image"
	"strings"

	"charm.land/lipgloss/v2"
)

const (
	kanaGroup = iota
	numberGroup
)

var groups = [...]struct {
	name  string
	games []Screen
}{
	kanaGroup: {"かなあそび", []Screen{
		ScreenGojuon, ScreenName, ScreenMissing, ScreenMistake, ScreenTrain,
		ScreenTrace, ScreenFishing, ScreenKanaButtons, ScreenIce, ScreenStickers, ScreenLights, ScreenDoors, ScreenTV, ScreenKeyboard,
	}},
	numberGroup: {"すうじあそび", []Screen{ScreenBalloons}},
}

var gameTitles = [...]struct{ normal, katakana string }{
	ScreenGojuon:      {"あいうえお 📖", "アイウエオ 📖"},
	ScreenName:        {"おなまえ 🏷️", ""},
	ScreenMissing:     {"むし食い 🐛", ""},
	ScreenMistake:     {"まちがい探し 🔍", ""},
	ScreenTrain:       {"ひらがな列車 🚂", "カタカナ列車 🚂"},
	ScreenTrace:       {"ひらがなを なぞる 🖍", "カタカナを なぞる 🖍"},
	ScreenFishing:     {"ひらがなつり 🎣", "カタカナつり 🎣"},
	ScreenKanaButtons: {"ひらがなボタン 🔘", "カタカナボタン 🔘"},
	ScreenIce:         {"こおりの あいうえお 🧊", "こおりの アイウエオ 🧊"},
	ScreenStickers:    {"ひらがなシールちょう 🟣", "カタカナシールちょう 🟣"},
	ScreenLights:      {"でんきの あいうえお 💡", "でんきの アイウエオ 💡"},
	ScreenDoors:       {"ドアの あいうえお 🚪", "ドアの アイウエオ 🚪"},
	ScreenTV:          {"テレビの あいうえお 📺", "テレビの アイウエオ 📺"},
	ScreenKeyboard:    {"ひらがなキーボード ⌨️", "カタカナキーボード ⌨️"},
	ScreenBalloons:    {"すうじの ふうせん 🎈", ""},
}

func (m model) gameTitle(screen Screen) string {
	t := gameTitles[screen]
	if m.katakanaMode && t.katakana != "" {
		return t.katakana
	}
	return t.normal
}

func (m *model) choose(i int) {
	if m.screen == ScreenHome {
		m.group, m.screen = i, ScreenMenu
		return
	}
	m.selected[m.group] = i
	m.openScreen(groups[m.group].games[i])
}

func (m *model) menuKey(key string) {
	index, count := &m.group, len(groups)
	if m.screen == ScreenMenu {
		index, count = &m.selected[m.group], len(groups[m.group].games)
	}
	switch key {
	case "left", "up":
		*index = (*index + count - 1) % count
	case "right", "down":
		*index = (*index + 1) % count
	case "enter":
		m.choose(*index)
	case "d", "k":
		if m.screen == ScreenMenu && m.group == kanaGroup {
			if key == "k" {
				m.katakanaMode = !m.katakanaMode
			} else {
				m.dotMode = !m.dotMode
			}
		}
	default:
		if i := strings.Index("1234567890", key); len(key) == 1 && i >= 0 && i < count {
			m.choose(i)
		}
	}
}

func (m *model) menuClick(x, y int) {
	if m.width < 40 || m.height < 18 {
		return
	}
	p := image.Pt(x, y)
	if m.screen == ScreenHome {
		for i := range groups {
			if p.In(m.homeCard(i)) {
				m.choose(i)
				return
			}
		}
		return
	}
	l := m.menuLayout()
	if p.In(l.items) {
		m.choose(y - l.items.Min.Y)
	} else if p.In(l.back) {
		m.screen = ScreenHome
	}
}

func (m model) homeCard(i int) image.Rectangle {
	gap := min(4, m.width-40)
	w := min(29, (m.width-gap)/2)
	x := (m.width-2*w-gap)/2 + i*(w+gap)
	h := min(14, m.height-7)
	y := (m.height - h) / 2
	return image.Rect(x, y, x+w, y+h)
}

var homeArt = [...]struct{ picture, ink, paper string }{
	kanaGroup:   {compactKana('あ'), "#A52955", "#FFD2DF"},
	numberGroup: {balloonNumber(123), "#105082", "#AFE9FF"},
}

func (m model) homeView() string {
	lines := make([]string, m.height)
	center := func(y int, text string) { lines[y] = lipgloss.PlaceHorizontal(m.width, lipgloss.Center, text) }
	top := m.homeCard(0).Min.Y
	center(top-3, colorful("🌈 あそびば", m.color))
	center(top-1, "どっちで あそぶ？")
	for i, g := range groups {
		r := m.homeCard(i)
		art, fg, bg := homeArt[i].picture, homeArt[i].ink, homeArt[i].paper
		border, edge, marker := lipgloss.RoundedBorder(), fg, "  "
		if i == m.group {
			border, edge, marker = lipgloss.ThickBorder(), "#FFDE62", "▶ "
		}
		label := fmt.Sprintf("%s%d  %s", marker, i+1, g.name)
		style := lipgloss.NewStyle().Width(r.Dx()-2).Align(lipgloss.Center, lipgloss.Center).
			Foreground(lipgloss.Color(fg)).Background(lipgloss.Color(bg))
		artHeight := min(9, r.Dy()-4)
		card := lipgloss.NewStyle().Border(border).BorderForeground(lipgloss.Color(edge)).
			Render(style.Height(artHeight).Render(art) + "\n" + style.Height(r.Dy()-2-artHeight).Bold(true).Render(label))
		for dy, line := range strings.Split(card, "\n") {
			y := r.Min.Y + dy
			lines[y] += strings.Repeat(" ", r.Min.X-lipgloss.Width(lines[y])) + line
		}
	}
	center(m.homeCard(0).Max.Y+1, "クリック / ← → と Enter   q: おわり")
	return strings.Join(lines, "\n")
}

type gameMenuLayout struct {
	items, back image.Rectangle
	titleY      int
	exitHint    string
}

const backLabel = "Esc: もどる"
const menuExitHint = backLabel + "   q: おわり"
const compactMenuExitHint = backLabel + "  q: おわり クリック/↑↓/Enter"

func (m model) menuLayout() gameMenuLayout {
	h := m.height
	if notice := m.dotSizeNotice(); notice != "" {
		h -= lipgloss.Height(notice)
	}
	n := len(groups[m.group].games)
	footer := 2
	if m.group == kanaGroup {
		footer++
	}
	exitHint := menuExitHint
	if h < n+footer+1 {
		footer--
		exitHint = compactMenuExitHint
	}
	titleRows := 1
	if h < n+footer+titleRows {
		titleRows = 0
	}
	spare := max(0, h-n-footer-titleRows)
	gap := min(2, spare/2)
	top := (spare - gap*2) / 2
	x, y := (m.width-32)/2, top+titleRows+gap
	backY := y + n + gap + footer - 1
	backX := (m.width - lipgloss.Width(exitHint)) / 2
	return gameMenuLayout{
		items:    image.Rect(x, y, x+32, y+n),
		back:     image.Rect(backX, backY, backX+lipgloss.Width(backLabel), backY+1),
		titleY:   top + titleRows - 1,
		exitHint: exitHint,
	}
}

func (m model) menuView() string {
	if m.width < 40 || m.height < 18 {
		return ""
	}
	l := m.menuLayout()
	g := groups[m.group]
	lines := make([]string, l.back.Max.Y)
	center := func(y int, text string) { lines[y] = strings.Repeat(" ", (m.width-lipgloss.Width(text))/2) + text }
	if l.titleY >= 0 {
		center(l.titleY, colorful("🌈 "+g.name, m.color))
	}
	for i, screen := range g.games {
		marker := "  "
		style := lipgloss.NewStyle().Width(l.items.Dx()).Foreground(lipgloss.Color(palette[i%len(palette)]))
		if i == m.selected[m.group] {
			marker = "▶ "
			style = style.Bold(true).Foreground(lipgloss.Color("#20172E")).Background(lipgloss.Color("#F8E56B"))
		}
		label := fmt.Sprintf("%s%d  %s", marker, i+1, m.gameTitle(screen))
		lines[l.items.Min.Y+i] = strings.Repeat(" ", l.items.Min.X) + style.Render(label)
	}
	y := l.back.Min.Y
	center(y, l.exitHint)
	if m.group == kanaGroup {
		mode, kana := "ふつう", "ひらがな"
		if m.dotMode {
			mode = "ドット"
		}
		if m.katakanaMode {
			kana = "カタカナ"
		}
		center(y-1, "k: かな="+kana+"   d: もじ="+mode)
		y--
	}
	if l.exitHint == menuExitHint {
		center(y-1, "クリック / ↑ ↓ と Enter")
	}
	return strings.Join(lines, "\n")
}
