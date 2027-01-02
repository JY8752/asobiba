package main

import (
	"image"
	"strings"
)

type keyboardState struct {
	last   rune
	number int
	lit    uint32
}

func (s *keyboardState) press(i int, glyph rune) {
	if glyph >= '0' && glyph <= '9' {
		digit := int(glyph - '0')
		s.number = s.number*10 + digit
		if s.number > 100 {
			s.number = digit
		}
	} else {
		s.number = 0
	}
	s.last = glyph
	s.lit |= 1 << i
}

type keyboardButton struct {
	key    string
	glyph  rune
	bounds image.Rectangle
}

func (m model) keyboardPreviewHeight() int {
	if m.height >= 23 {
		return 9
	}
	return 7
}

func (m model) keyboardFits() bool { return m.width >= 40 && m.height >= 18 }

func (m model) keyboardKeys() []keyboardButton {
	rows := [...]string{"1234567890", "qwertyuiop", "asdfghjk", "zxc"}
	glyphs := []rune(rows[0] + strings.Join(m.rows()[5:], ""))
	stride := min(8, (m.width+1)/len(rows[0]))
	spare := m.width - (len(rows[0])*stride - 1)
	indent := min(spare, stride/2)
	x := (spare - indent) / 2
	header := 1 + m.keyboardPreviewHeight()
	keyHeight := min(3, (m.height-header-1)/len(rows))
	h := header + len(rows)*keyHeight + 1
	y := (m.height-h)/2 + header
	keys := make([]keyboardButton, 0, len(glyphs))
	for row, labels := range rows {
		offset := 0
		if row > 0 {
			offset = indent + (row-1)*stride/2
		}
		top := y + row*keyHeight
		for col, key := range labels {
			left := x + offset + col*stride
			keys = append(keys, keyboardButton{
				key:    string(key),
				glyph:  glyphs[len(keys)],
				bounds: image.Rect(left, top, left+stride-1, top+keyHeight),
			})
		}
	}
	return keys
}

func keyboardEnterBounds(keys []keyboardButton) image.Rectangle {
	last := keys[len(keys)-1].bounds
	return image.Rect(last.Max.X+1, last.Min.Y, last.Max.X+17, last.Max.Y)
}

func (m *model) keyboardKey(key string) {
	if !m.keyboardFits() {
		return
	}
	switch key {
	case "enter", "backspace":
		m.keyboard = keyboardState{lit: m.keyboard.lit}
		return
	case "space", " ":
		m.keyboard = keyboardState{}
		return
	}
	key = strings.ToLower(key)
	for i, button := range m.keyboardKeys() {
		if key == button.key {
			m.keyboard.press(i, button.glyph)
			return
		}
	}
}

func (m *model) keyboardClick(x, y int) {
	if !m.keyboardFits() {
		return
	}
	p := image.Pt(x, y)
	keys := m.keyboardKeys()
	if p.In(keyboardEnterBounds(keys)) {
		m.keyboardKey("enter")
		return
	}
	for i, button := range keys {
		if p.In(button.bounds) {
			m.keyboard.press(i, button.glyph)
			return
		}
	}
}
