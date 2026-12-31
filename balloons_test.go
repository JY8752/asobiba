package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestBalloonsJourney(t *testing.T) {
	for _, keyboard := range []bool{false, true} {
		m := initialModel()
		m.width, m.height = 40, 18
		if keyboard {
			m = press(m, tea.KeyEnter, "")
			m = press(m, 'k', "k")
			m = press(m, 'd', "d")
			m = press(m, tea.KeyEsc, "")
		}
		m = press(m, tea.KeyRight, "")
		m = press(m, tea.KeyEnter, "")
		menu := ansi.Strip(m.View().Content)
		if !strings.Contains(menu, "▶ 1  すうじの ふうせん 🎈") || !strings.Contains(menu, "q: おわり") {
			t.Fatalf("incomplete menu: %s", menu)
		}
		m = press(m, tea.KeyEnter, "")
		if m.screen != ScreenBalloons || m.View().MouseMode != tea.MouseModeCellMotion {
			t.Fatal("expected clickable balloons")
		}
		click := func(x, y int) {
			next, _ := m.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: x, Y: y})
			m = next.(model)
		}
		tick := func() {
			next, _ := m.Update(tickMsg{})
			m = next.(model)
		}
		for n := 0; n <= 100; n++ {
			if keyboard || n%2 == 1 {
				m.width, m.height = 91, 27
			} else {
				m.width, m.height = 40, 18
			}
			b := m.balloons
			view := m.View().Content
			assertFits(t, view, m.width, m.height)
			if b.next != n || !strings.Contains(ansi.Strip(view), fmt.Sprintf("「%d」を", n)) {
				t.Fatalf("missing target %d: %s", n, ansi.Strip(view))
			}
			slot := slices.Index(b.numbers[:b.count()], n)
			if slot < 0 {
				t.Fatalf("no balloon for %d", n)
			}
			if keyboard {
				for _, digit := range strconv.Itoa(n) {
					m = press(m, digit, string(digit))
				}
			} else {
				if n%5 == 0 && n < 100 {
					other := m.balloonRect((slot + 1) % 5)
					click(other.Min.X+other.Dx()/2, other.Min.Y+other.Dy()/2)
					if !m.balloons.retry || m.balloons.next != n {
						t.Fatal("wrong balloon must remain playable")
					}
				}
				r := m.balloonRect(slot)
				x, y := r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2
				line := strings.Split(ansi.Strip(view), "\n")[y]
				if r.Dy() == 5 && !strings.Contains(ansi.Cut(line, r.Min.X, r.Max.X), strconv.Itoa(n)) {
					t.Fatalf("label missing on small balloon %d", n)
				}
				if ansi.Cut(line, r.Max.X-1, r.Max.X) != "█" {
					t.Fatalf("drawing %d erased the right edge of the balloon", n)
				}
				click(x, y)
				click(x, y)
			}
			if m.balloons.next != n+1 || m.balloons.retry {
				t.Fatalf("expected one pop at %d, got %+v", n, m.balloons)
			}
			if n%5 == 4 {
				assertFits(t, m.View().Content, m.width, m.height)
				for range balloonBurstTicks {
					tick()
				}
			}
		}
		for range 10 {
			tick()
		}
		end := ansi.Strip(m.View().Content)
		if !strings.Contains(end, "100まで できたね") {
			t.Fatalf("missing fireworks: %s", end)
		}
		if keyboard {
			m = press(m, 'r', "r")
		} else {
			for y, line := range strings.Split(end, "\n") {
				if pos := strings.Index(line, balloonReplay); pos >= 0 {
					click(ansi.StringWidth(line[:pos])+1, y)
					break
				}
			}
		}
		if m.balloons.next != 0 {
			t.Fatal("replay must start at 0")
		}
		m = press(m, tea.KeyEsc, "")
		if m.screen != ScreenMenu {
			t.Fatal("Esc must return to the menu")
		}
	}
}

func TestBalloonTyping(t *testing.T) {
	m := initialModel()
	m.openScreen(ScreenBalloons)
	m.balloons.deal(10)
	m = press(m, '1', "1")
	if m.balloons.next != 10 || m.balloons.typed != "1" {
		t.Fatal("wait for the second digit")
	}
	m = press(m, '2', "2")
	if !m.balloons.retry || m.balloons.typed != "" || m.balloons.next != 10 {
		t.Fatal("wrong second digit must allow retry")
	}
	m.width = 39
	m = press(m, '1', "1")
	if m.balloons.typed != "" {
		t.Fatal("ignore input while too small")
	}
	m.width = 80
	m = press(m, '1', "1")
	m = press(m, '0', "0")
	if m.balloons.next != 11 || m.balloons.retry {
		t.Fatal("retry should pop 10")
	}
}
