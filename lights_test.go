package main

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestLightsJourney(t *testing.T) {
	for _, katakana := range []bool{false, true} {
		m := initialModel()
		m.width, m.height = 40, 18
		m = press(m, 'd', "d")
		if katakana {
			m = press(m, 'k', "k")
		}
		for i := len(m.currentMenuItems()); i >= int(ScreenLights); i-- {
			m = press(m, tea.KeyUp, "")
		}
		menu := ansi.Strip(m.View().Content)
		if !strings.Contains(menu, "▶ 11  でんきの "+m.rows()[0]+" 💡") || !strings.Contains(menu, "q: おわり") {
			t.Fatalf("incomplete menu: %s", menu)
		}
		m = press(m, tea.KeyEnter, "")
		if m.screen != ScreenLights || m.View().MouseMode != tea.MouseModeCellMotion {
			t.Fatal("Selecting 11 must open the clickable lights game")
		}
		for index, ch := range m.kana() {
			if index%2 == 0 {
				m.width, m.height = 40, 18
			} else {
				m.width, m.height = 97, 27
			}
			view := m.View().Content
			assertFits(t, view, m.width, m.height)
			if !strings.Contains(ansi.Strip(view), fmt.Sprintf("「%c」の でんき", ch)) {
				t.Fatalf("expected %c at step %d", ch, index)
			}
			// Read coordinates from the glass, below the title and prompt.
			click := func(ch rune) {
				for y, line := range strings.Split(ansi.Strip(view), "\n") {
					if pos := strings.IndexRune(line, ch); y > (m.height-18)/2+2 && pos >= 0 {
						x := ansi.StringWidth(line[:pos]) + 1
						next, _ := m.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: x, Y: y})
						m = next.(model)
						return
					}
				}
				t.Fatalf("could not find bulb %c", ch)
			}
			if m.lights.lit == 0 {
				click(m.kana()[index+1])
				if !m.lights.retry || m.lights.lit != 0 {
					t.Fatal("clicking a later bulb should give a hint")
				}
			}
			before := m.lights.lit
			click(ch)
			click(ch)
			if m.lights.lit != before+1 || m.lights.retry {
				t.Fatalf("expected only %c to light up", ch)
			}
			if m.lights.pause > 0 {
				row := m.lights.row
				m = press(m, tea.KeyEnter, "")
				if !strings.Contains(ansi.Strip(m.View().Content), m.rows()[row]+" ぴかぴか") {
					t.Fatal("show all the lit bulbs together before changing rows")
				}
				for range lightsPause {
					next, _ := m.Update(tickMsg{})
					m = next.(model)
				}
				if m.lights.row != row+1 || m.lights.lit != 0 {
					t.Fatal("expected the next row of unlit bulbs")
				}
			}
		}
		m = press(m, tea.KeyEnter, "")
		end := ansi.Strip(m.View().Content)
		if !strings.Contains(end, "46 / 46") || !strings.Contains(end, "ぜんぶ ついたね") {
			t.Fatal("completion should stay visible")
		}
		if katakana {
			m = press(m, 'r', "r")
		} else {
			for y, line := range strings.Split(end, "\n") {
				if pos := strings.Index(line, lightsReplay); pos >= 0 {
					next, _ := m.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: ansi.StringWidth(line[:pos]), Y: y})
					m = next.(model)
					break
				}
			}
		}
		if m.lights != (lightsState{}) {
			t.Fatal("replay should reset lights")
		}
		m = press(m, tea.KeyEsc, "")
		if m.screen != ScreenMenu {
			t.Fatal("Esc should return to menu")
		}
	}
}

func TestLightsKeysAndResize(t *testing.T) {
	m := initialModel()
	m.openScreen(ScreenLights)
	for _, size := range [][2]int{{39, 18}, {40, 17}, {40, 18}, {55, 21}, {80, 22}, {80, 23}, {80, 24}} {
		m.width, m.height = size[0], size[1]
		before := m.lights.lit
		m = press(m, tea.KeyEnter, "")
		if m.width < 40 || m.height < 18 {
			if m.lights.lit != before || !strings.Contains(ansi.Strip(m.View().Content), "ひろげてね") {
				t.Fatal("pause when the terminal is too small")
			}
		} else if m.lights.lit != before+1 {
			t.Fatal("Enter should light the next bulb")
		}
		assertFits(t, m.View().Content, m.width, m.height)
	}
	// The widest sparkle must fit even at the right edge of the smallest scene.
	m.width, m.height = 40, 18
	for range lightsPause {
		next, _ := m.Update(tickMsg{})
		m = next.(model)
		assertFits(t, m.View().Content, m.width, m.height)
	}
}
