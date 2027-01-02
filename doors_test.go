package main

import (
	"image"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestDoorsMenu(t *testing.T) {
	for _, mode := range []struct {
		katakana bool
		title    string
	}{{false, "ドアの あいうえお 🚪"}, {true, "ドアの アイウエオ 🚪"}} {
		m := press(kanaMenuModel(), 'd', "d")
		m = doorsResize(m, 40, 18)
		if mode.katakana {
			m = press(m, 'k', "k")
		}
		for range 11 {
			m = press(m, tea.KeyDown, "")
		}
		if menu := doorsPlain(m); !strings.Contains(menu, "▶ 12  "+mode.title) {
			t.Fatalf("doors must be the twelfth kana game:\n%s", menu)
		}
		m = press(m, tea.KeyEnter, "")
		if !strings.Contains(doorsPlain(m), mode.title) || m.View().MouseMode != tea.MouseModeCellMotion {
			t.Fatal("menu must open the clickable doors game in the selected kana mode")
		}
		m = press(m, tea.KeyDown, "")
		m = press(m, tea.KeyRight, "")
		m = press(m, tea.KeyEnter, "")
		m = press(m, tea.KeyEsc, "")
		if m.screen != ScreenMenu {
			t.Fatal("Esc must return to the kana list")
		}
		m = press(m, tea.KeyEnter, "")
		if view := doorsPlain(m); !strings.Contains(view, "1 / 10") || strings.Contains(view, "🍄") {
			t.Fatal("reopening must start at the first row with the doors shut")
		}
		m = press(m, tea.KeyEnter, "")
		if !strings.Contains(doorsPlain(m), "🍦") {
			t.Fatal("reopening must select the first door")
		}
		m = press(press(m, tea.KeyEsc, ""), tea.KeyEsc, "")
		if m.screen != ScreenHome {
			t.Fatal("Esc from the list must return home")
		}
	}
}

func TestDoorsJourney(t *testing.T) {
	for _, katakana := range []bool{false, true} {
		m := initialModel()
		m.katakanaMode = katakana
		m.openScreen(ScreenDoors)
		for r, row := range m.rows() {
			for i, ch := range []rune(row) {
				m = doorsResize(m, 40, 18)
				m = doorsClickAt(m, doorLabelPoint(t, m, ch))
				thing := doorThings[[]rune(gojuonRows[r])[i]]
				view := doorsPlain(m)
				assertFits(t, view, 40, 18)
				if thing.emoji == "" || !strings.Contains(view, thing.emoji) {
					t.Fatalf("missing picture behind %c:\n%s", ch, view)
				}
				m = doorsResize(m, 80, 23)
				view = doorsPlain(m)
				assertFits(t, view, 80, 23)
				pt := doorLabelPoint(t, m, ch)
				lines := strings.Split(view, "\n")
				var picture, caption string
				for _, line := range lines[pt.Y+1:] {
					part := ansi.Cut(line, pt.X-6, pt.X+8)
					if strings.ContainsRune(part, ch) {
						caption = strings.TrimSpace(part)
						break
					}
					picture += part
				}
				if !strings.ContainsAny(picture, "▀█") {
					t.Fatalf("missing pixel art behind %c:\n%s", ch, view)
				}
				if caption == "" || (!strings.ContainsRune("をんヲン", ch) && !strings.HasPrefix(caption, string(ch))) {
					t.Fatalf("wrong word behind %c: %q\n%s", ch, caption, view)
				}
			}
			m = press(m, tea.KeyDown, "")
		}
	}
}

func TestDoorsIndependentReveal(t *testing.T) {
	m := initialModel()
	m.openScreen(ScreenDoors)
	for _, word := range []string{"あいす", "いぬ", "うさぎ", "えび", "おにぎり"} {
		if view := doorsPlain(m); strings.Contains(view, word) {
			t.Fatalf("word shown before opening door: %s", view)
		}
		m = press(m, tea.KeyEnter, "")
		if view := doorsPlain(m); !strings.Contains(view, word) {
			t.Fatalf("missing %s: %s", word, view)
		}
		m = press(m, tea.KeyRight, "")
	}
	m = press(m, tea.KeySpace, " ")
	m = doorsClickAt(m, doorLabelPoint(t, m, 'い'))
	view := doorsPlain(m)
	if strings.Contains(view, "あいす") || strings.Contains(view, "いぬ") || !strings.Contains(view, "うさぎ") || !strings.Contains(view, "おにぎり") {
		t.Fatalf("only the first two doors should close: %s", view)
	}
}

func TestDoorsRowNavigation(t *testing.T) {
	for _, katakana := range []bool{false, true} {
		m := initialModel()
		m.katakanaMode = katakana
		m.openScreen(ScreenDoors)
		m = doorsResize(m, 63, 22)
		m = press(m, tea.KeyUp, "")
		m = press(m, tea.KeyLeft, "")
		m = press(m, tea.KeyEnter, "")
		if view := doorsPlain(m); !strings.Contains(view, "10 / 10") || !strings.Contains(view, "🍞") || strings.Contains(view, "🪥") {
			t.Fatal("Up must wrap to the last row, and Left must select its last door")
		}
		m = press(m, tea.KeyLeft, "")
		m = press(m, tea.KeyEnter, "")
		toothbrush, bread := "はをみがく", "ぱん"
		if katakana {
			toothbrush, bread = "ハヲミガク", "パン"
		}
		if view := doorsPlain(m); !strings.Contains(view, "🪥") || !strings.Contains(view, toothbrush) || !strings.Contains(view, bread) {
			t.Fatalf("expected both special captions in the chosen script:\n%s", view)
		}

		m = doorsClickAt(m, doorsPoint(t, m, "[ つぎ ↓ ]", false))
		m = press(m, tea.KeyEnter, "")
		if view := doorsPlain(m); !strings.Contains(view, "1 / 10") || !strings.Contains(view, "🍦") || strings.ContainsAny(view, "🪥🍞") {
			t.Fatal("next must wrap, shut all doors and select the first")
		}
		m = doorsClickAt(m, doorsPoint(t, m, "[ ↑ まえ ]", false))
		m = press(m, tea.KeyEnter, "")
		if view := doorsPlain(m); !strings.Contains(view, "10 / 10") || !strings.Contains(view, "🐊") || strings.ContainsAny(view, "🍦🪥🍞") {
			t.Fatal("previous must wrap, shut all doors and select the first")
		}
		m = press(m, tea.KeyDown, "")
		m = press(m, tea.KeyDown, "")
		for range 3 {
			m = press(m, tea.KeyRight, "")
		}
		m = press(m, tea.KeyEnter, "")
		cake := "けーき"
		if katakana {
			cake = "ケーキ"
		}
		if view := doorsPlain(m); !strings.Contains(view, "🍰") || !strings.Contains(view, cake) || strings.Contains(view, "🐊") {
			t.Fatalf("down and right must select the cake door in the next row:\n%s", view)
		}
	}
}

func TestDoorsViewport(t *testing.T) {
	m := initialModel()
	m.openScreen(ScreenDoors)
	m = doorsResize(m, 40, 18)
	if view := doorsPlain(m); !strings.Contains(view, "1 / 10") || strings.Contains(view, "🍦") {
		t.Fatal("play inputs must have no effect while the window is too small")
	}
	for range 4 {
		m = press(m, tea.KeyDown, "")
	}
	m = doorsClickAt(m, doorLabelPoint(t, m, 'ぬ'))
	view := doorsPlain(m)
	assertFits(t, view, 40, 18)
	pt := doorsPoint(t, m, "🧸", false)
	lines := strings.Split(view, "\n")
	if !strings.Contains(lines[pt.Y+3], "ぬい") || !strings.Contains(lines[pt.Y+4], "ぐるみ") {
		t.Fatalf("the full teddy bear caption must fit below its door:\n%s", view)
	}
}

func doorsResize(m model, w, h int) model {
	next, _ := m.Update(tea.WindowSizeMsg{Width: w, Height: h})
	return next.(model)
}

func doorsClickAt(m model, p image.Point) model {
	next, _ := m.Update(tea.MouseClickMsg{X: p.X, Y: p.Y, Button: tea.MouseLeft})
	return next.(model)
}

func doorsPlain(m model) string { return ansi.Strip(m.View().Content) }

func doorLabelPoint(t *testing.T, m model, label rune) image.Point {
	t.Helper()
	return doorsPoint(t, m, string(label), true)
}

func doorsPoint(t *testing.T, m model, needle string, doorLine bool) image.Point {
	t.Helper()
	view := doorsPlain(m)
	for y, line := range strings.Split(view, "\n") {
		if doorLine && !strings.HasPrefix(strings.TrimLeft(line, " "), "║") {
			continue
		}
		if start := strings.Index(line, needle); start >= 0 {
			return image.Pt(ansi.StringWidth(line[:start]), y)
		}
	}
	t.Fatalf("could not find %q at its rendered location:\n%s", needle, view)
	return image.Point{}
}
