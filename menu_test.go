package main

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestHomeNavigation(t *testing.T) {
	m := initialModel()
	home := ansi.Strip(m.View().Content)
	if m.screen != ScreenHome || !strings.Contains(home, "あそびば") || !strings.Contains(home, "かなあそび") || !strings.Contains(home, "すうじあそび") || strings.Contains(home, "ふうせん") {
		t.Fatalf("expected the two categories: %s", home)
	}
	m = press(m, '1', "1")
	if m.screen != ScreenMenu || m.group != kanaGroup || strings.Contains(ansi.Strip(m.View().Content), "ふうせん") {
		t.Fatal("1 should list only kana games")
	}
	m = press(m, 'k', "k")
	m = press(m, 'd', "d")
	m = press(m, '0', "0")
	if m.screen != ScreenStickers {
		t.Fatal("0 should still open stickers")
	}
	m = press(m, tea.KeyEsc, "")
	m = press(m, tea.KeyEsc, "")
	m = press(m, '2', "2")
	m = press(m, 'k', "k")
	m = press(m, 'd', "d")
	m = press(m, '0', "0")
	m = press(m, '9', "9")
	nums := ansi.Strip(m.View().Content)
	if m.screen != ScreenMenu || !strings.Contains(nums, "すうじの ふうせん") || strings.Contains(nums, "カタカナ") || strings.Contains(nums, "k:") || strings.Contains(nums, "ドット") {
		t.Fatalf("unexpected number menu: %s", nums)
	}
	m = press(m, '1', "1")
	if m.screen != ScreenBalloons {
		t.Fatal("1 should open balloons in number menu")
	}
	m = press(m, tea.KeyEsc, "")
	if m.screen != ScreenMenu || m.group != numberGroup {
		t.Fatal("return to number games")
	}
	m = press(m, tea.KeyEsc, "")
	if m.screen != ScreenHome || m.group != numberGroup {
		t.Fatal("return to numbers on home")
	}
	m = press(m, tea.KeyLeft, "")
	m = press(m, tea.KeyEnter, "")
	if !m.katakanaMode || !m.dotMode || !strings.Contains(ansi.Strip(m.View().Content), "▶ 10  カタカナシールちょう") {
		t.Fatal("returning to kana should restore modes and selection")
	}
}

func TestMenuClicks(t *testing.T) {
	for _, size := range [][2]int{{40, 18}, {41, 19}, {80, 24}, {95, 29}} {
		for group, g := range groups {
			m := initialModel()
			m.width, m.height = size[0], size[1]
			m.dotMode = true
			clickText := func(label string) {
				t.Helper()
				v := m.View()
				assertFits(t, v.Content, m.width, m.height)
				if v.MouseMode != tea.MouseModeCellMotion {
					t.Fatal("menu mouse input disabled")
				}
				for y, line := range strings.Split(ansi.Strip(v.Content), "\n") {
					if offset := strings.Index(line, label); offset >= 0 {
						next, _ := m.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: ansi.StringWidth(line[:offset]), Y: y})
						m = next.(model)
						return
					}
				}
				t.Fatalf("%v missing %q: %s", size, label, ansi.Strip(v.Content))
			}
			clickText(g.name)
			if m.screen != ScreenMenu || m.group != group {
				t.Fatalf("could not open %s", g.name)
			}
			for _, game := range g.games {
				clickText(m.gameTitle(game))
				if m.screen != game {
					t.Fatalf("%v: expected %v, opened %v", size, game, m.screen)
				}
				m = press(m, tea.KeyEsc, "")
			}
			clickText(backLabel)
			if m.screen != ScreenHome {
				t.Fatal("back should return to home")
			}
		}
	}
}
