package main

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestTVRemote(t *testing.T) {
	for _, katakana := range []bool{false, true} {
		m := initialModel()
		m.width, m.height = 40, 18
		m = press(m, tea.KeyEnter, "")
		m = press(m, 'd', "d")
		if katakana {
			m = press(m, 'k', "k")
		}
		for range 12 {
			m = press(m, tea.KeyDown, "")
		}
		if menu := ansi.Strip(m.View().Content); !strings.Contains(menu, "▶ 13  テレビの "+m.rows()[0]+" 📺") {
			t.Fatalf("missing TV in kana menu:\n%s", menu)
		}
		m = press(m, tea.KeyEnter, "")
		if m.View().MouseMode != tea.MouseModeCellMotion || !strings.Contains(ansi.Strip(m.View().Content), "リモコンを おしてね") {
			t.Fatal("TV must start ready for a remote click")
		}
		sizes := [][2]int{{40, 18}, {81, 25}, {59, 21}, {60, 22}, {100, 30}}
		for row, chars := range m.rows() {
			for i, ch := range []rune(chars) {
				size := sizes[(row+i)%len(sizes)]
				next, _ := m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
				m = clickRenderedLabel(t, next.(model), fmt.Sprintf("%d  %c", i+1, ch))
				view := ansi.Strip(m.View().Content)
				assertFits(t, view, m.width, m.height)
				if !strings.Contains(view, fmt.Sprintf("CH %02d  「%c」", i+1, ch)) {
					t.Fatalf("remote did not tune to %c:\n%s", ch, view)
				}
			}
			m = clickRenderedLabel(t, m, "↓ つぎ")
		}
		m = clickRenderedLabel(t, m, "↑ まえ")
		want := "「わ」"
		if katakana {
			want = "「ワ」"
		}
		if !strings.Contains(ansi.Strip(m.View().Content), want) {
			t.Fatal("previous row should wrap from the first row to the last")
		}
		m = press(m, tea.KeyEsc, "")
		if m.screen != ScreenMenu {
			t.Fatal("Esc must return to the kana menu")
		}
		m = press(m, tea.KeyEnter, "")
		if !strings.Contains(ansi.Strip(m.View().Content), "リモコンを おしてね") {
			t.Fatal("reopening should reset the TV")
		}
		m = press(press(m, tea.KeyEsc, ""), tea.KeyEsc, "")
		if m.screen != ScreenHome {
			t.Fatal("second Esc must return home")
		}
	}
}

func clickRenderedLabel(t *testing.T, m model, label string) model {
	t.Helper()
	view := ansi.Strip(m.View().Content)
	lines := strings.Split(view, "\n")
	for y := len(lines) - 1; y >= 0; y-- {
		line := lines[y]
		if pos := strings.Index(line, label); pos >= 0 {
			x := ansi.StringWidth(line[:pos]) + ansi.StringWidth(label) - 1
			next, _ := m.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: x, Y: y})
			return next.(model)
		}
	}
	t.Fatalf("missing button %q:\n%s", label, view)
	return m
}

func TestTVPicture(t *testing.T) {
	m := initialModel()
	m.openScreen(ScreenTV)
	m = press(m, '1', "")
	for _, ch := range []rune("あい") {
		view := ansi.Strip(m.View().Content)
		for _, dots := range dotKanaPatterns[ch] {
			if !strings.Contains(view, dotKanaLine(dots, 2)) {
				t.Fatalf("missing pixels of %c:\n%s", ch, view)
			}
		}
		m = press(m, tea.KeyRight, "")
	}
}

func TestTVKeys(t *testing.T) {
	m := initialModel()
	m.openScreen(ScreenTV)
	for _, step := range []struct {
		key  rune
		want string
	}{
		{tea.KeyEnter, "あ"}, {tea.KeySpace, "い"}, {'5', "お"},
		{tea.KeyRight, "あ"}, {tea.KeyLeft, "お"}, {tea.KeyDown, "か"},
		{tea.KeyUp, "あ"}, {tea.KeyUp, "わ"}, {tea.KeyLeft, "ん"},
		{'4', "ん"}, {tea.KeyRight, "わ"}, {'2', "を"},
	} {
		m = press(m, step.key, "")
		if view := ansi.Strip(m.View().Content); !strings.Contains(view, "「"+step.want+"」") {
			t.Fatalf("expected %s after key %d:\n%s", step.want, step.key, view)
		}
	}
	for _, size := range [][2]int{{39, 18}, {40, 17}} {
		m.width, m.height = size[0], size[1]
		m = press(m, tea.KeyEnter, "")
		if !strings.Contains(ansi.Strip(m.View().Content), "ひろげてね") {
			t.Fatal("small terminal should show resize hint")
		}
	}
	m.width, m.height = 40, 18
	if !strings.Contains(ansi.Strip(m.View().Content), "「を」") {
		t.Fatal("channel must not change while the TV is hidden")
	}
}
