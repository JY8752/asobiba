package main

import "unicode/utf8"

type tvState struct {
	row, channel int
}

func (m model) tvFits() bool { return m.width >= 40 && m.height >= 18 }

func (m *model) tvKey(key string) {
	if !m.tvFits() {
		return
	}
	s := &m.tv
	rows := m.rows()
	n := utf8.RuneCountInString(rows[s.row])
	switch key {
	case "1", "2", "3", "4", "5":
		if channel := int(key[0] - '0'); channel <= n {
			s.channel = channel
		}
	case "enter", "space", " ", "right":
		s.channel = s.channel%n + 1
	case "left":
		if s.channel <= 1 {
			s.channel = n
		} else {
			s.channel--
		}
	case "down":
		s.row = (s.row + 1) % len(rows)
		s.channel = 1
	case "up":
		s.row = (s.row + len(rows) - 1) % len(rows)
		s.channel = 1
	}
}
