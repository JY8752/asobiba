package main

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestKeyboardGame(t *testing.T) {
	const keys = "qwertyuiopasdfghjkzxc1234567890"
	for _, game := range []struct {
		katakana      bool
		title, glyphs string
	}{
		{false, "ひらがなキーボード", "はひふへほまみむめもやゆよらりるれろわをん"},
		{true, "カタカナキーボード", "ハヒフヘホマミムメモヤユヨラリルレロワヲン"},
	} {
		t.Run(game.title, func(t *testing.T) {
			m := kanaMenuModel()
			m.width, m.height = 40, 18
			if game.katakana {
				m = press(m, 'k', "k")
			}
			for range 13 {
				m = press(m, tea.KeyDown, "")
			}
			m = press(m, tea.KeyEnter, "")
			check := func(want string) {
				t.Helper()
				v := m.View()
				assertFits(t, v.Content, m.width, m.height)
				plain := ansi.Strip(v.Content)
				if v.MouseMode != tea.MouseModeCellMotion || !strings.Contains(plain, game.title) || !strings.Contains(plain, want) {
					t.Fatalf("missing keyboard or %q:\n%s", want, plain)
				}
			}
			check("0 / 31")
			for i, glyph := range []rune(game.glyphs + "1234567890") {
				key := rune(keys[i])
				if key >= '0' && key <= '9' {
					m = press(m, tea.KeyEnter, "")
				}
				m = press(m, key, string(key))
				check(fmt.Sprintf("「%c」", glyph))
				if i == 0 {
					m = press(m, key, string(key))
					check("1 / 31")
				}
			}
			check("ぜんぶ")
			for _, size := range [][2]int{{40, 18}, {41, 20}, {47, 21}, {80, 24}, {100, 30}} {
				m.width, m.height = size[0], size[1]
				m = press(m, tea.KeySpace, " ")
				check("キーを おしてね")
				m = clickRenderedLabel(t, m, "8")
				check("「8」")
				m = clickRenderedLabel(t, m, "C")
				check(fmt.Sprintf("「%c」", []rune(game.glyphs)[20]))
				check("2 / 31")
				m = clickRenderedLabel(t, m, "1")
				m = press(m, '0', "0")
				m = clickRenderedLabel(t, m, "0")
				check("「100」")
				m = clickRenderedLabel(t, m, "Enter")
				check("キーを おしてね")
				check("4 / 31")
			}
			m.width = 39
			m = press(m, tea.KeySpace, " ")
			m = press(m, 'w', "w")
			m.width = 40
			check("4 / 31")
			m = press(m, tea.KeyEsc, "")
			if m.screen != ScreenMenu || m.group != kanaGroup {
				t.Fatal("Esc should return to the kana list")
			}
			m = press(m, tea.KeyEnter, "")
			check("0 / 31")
			m = press(press(m, tea.KeyEsc, ""), tea.KeyEsc, "")
			if m.screen != ScreenHome {
				t.Fatal("second Esc should return home")
			}
		})
	}
}

func TestKeyboardNumbers(t *testing.T) {
	m := initialModel()
	m.width, m.height = 40, 18
	m.openScreen(ScreenKeyboard)
	for n := 0; n <= 100; n++ {
		m = press(m, tea.KeyEnter, "")
		for _, digit := range fmt.Sprint(n) {
			m = press(m, digit, string(digit))
		}
		view := ansi.Strip(m.View().Content)
		assertFits(t, view, m.width, m.height)
		if !strings.Contains(view, fmt.Sprintf("「%d」", n)) {
			t.Fatalf("expected %d:\n%s", n, view)
		}
	}
	for _, step := range []struct {
		key  rune
		want string
	}{
		{'9', "9"}, {'9', "99"}, {'1', "1"}, {'0', "10"}, {'1', "1"},
		{'q', "は"}, {'0', "0"}, {'7', "7"}, {'3', "73"},
	} {
		m = press(m, step.key, string(step.key))
		if view := ansi.Strip(m.View().Content); !strings.Contains(view, "「"+step.want+"」") {
			t.Fatalf("expected %s after %c:\n%s", step.want, step.key, view)
		}
	}
}
