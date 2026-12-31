package main

import (
	"image"
	"math/rand/v2"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
)

const (
	balloonGoal       = 100
	balloonReplay     = "[ もういちど ]"
	balloonBatch      = 5
	balloonBurstTicks = 7
)

type balloonState struct {
	first, next int
	numbers     [balloonBatch]int
	typed       string
	retry       bool
	burst       int
}

func (b *balloonState) deal(first int) {
	*b = balloonState{first: first, next: first}
	for i := range b.count() {
		b.numbers[i] = first + i
	}
	rand.Shuffle(b.count(), func(i, j int) { b.numbers[i], b.numbers[j] = b.numbers[j], b.numbers[i] })
}

func (b balloonState) count() int    { return min(balloonBatch, balloonGoal+1-b.first) }
func (b balloonState) cleared() bool { return b.next == b.first+b.count() }

func (b *balloonState) tick() {
	if b.burst > 0 {
		b.burst--
		if b.burst == 0 && b.cleared() && b.next <= balloonGoal {
			b.deal(b.next)
		}
	}
}

func (b *balloonState) pop(n int) {
	if b.cleared() || n < b.next {
		return
	}
	b.typed = ""
	b.retry = n != b.next
	if !b.retry {
		b.next++
		b.burst = balloonBurstTicks
	}
}

func (b *balloonState) key(key string) {
	if b.next > balloonGoal && (key == "r" || key == "R") {
		b.deal(0)
		return
	}
	if b.cleared() {
		return
	}
	if key == "backspace" || key == "delete" {
		b.typed, b.retry = "", false
		return
	}
	if len(key) != 1 || key[0] < '0' || key[0] > '9' {
		return
	}
	target := strconv.Itoa(b.next)
	b.typed += key
	b.retry = !strings.HasPrefix(target, b.typed)
	if b.retry {
		b.typed = ""
	} else if b.typed == target {
		b.pop(b.next)
	}
}

func (m model) balloonsFit() bool { return m.width >= 40 && m.height >= 18 }

// The body is the click target. The trailing ribbon is decorative.
func (m model) balloonRect(i int) image.Rectangle {
	n := m.balloons.count()
	if n == 1 {
		x, y := (m.width-23)/2, (m.height-11)/2
		return image.Rect(x, y, x+23, y+9)
	}
	stride := min(21, m.width/n)
	w, h := 7, 5
	if stride >= 15 && m.height >= 22 {
		w, h = 15, 9
	}
	x := (m.width-stride*n)/2 + i*stride + (stride-w)/2
	y := (m.height-h-2)/2 + (i%2)*2 - 1
	return image.Rect(x, y, x+w, y+h)
}

func (m model) balloonReplayRect() image.Rectangle {
	w := lipgloss.Width(balloonReplay)
	x, y := (m.width-w)/2, m.height-4
	return image.Rect(x, y, x+w, y+1)
}

func (m *model) balloonClick(x, y int) {
	if !m.balloonsFit() {
		return
	}
	p := image.Pt(x, y)
	if m.balloons.next > balloonGoal {
		if p.In(m.balloonReplayRect()) {
			m.balloons.deal(0)
		}
		return
	}
	for i, n := range m.balloons.numbers[:m.balloons.count()] {
		if p.In(m.balloonRect(i)) {
			m.balloons.pop(n)
			return
		}
	}
}
