package parser

import (
	"bufio"
	"io"
	"unicode"
)

type stream struct {
	reader  *bufio.Reader
	current rune
	line    int
}

func (s *stream) reset(input io.Reader) {
	s.line = 1
	s.current = 0

	if s.reader == nil {
		s.reader = bufio.NewReader(input)
	} else {
		s.reader.Reset(input)
	}
}

func (s *stream) advance() (err error) {
	previous := s.current
	s.current, _, err = s.reader.ReadRune()

	// Treat CRLF as a single line break, including inside quoted values.
	if s.current == '\r' || (s.current == '\n' && previous != '\r') {
		s.line++
	}

	return
}

func (s *stream) isAtCommentBegin() bool {
	return s.current == '#'
}

func (s *stream) isAtLineEnd() bool {
	return s.current == '\n' || s.current == '\r'
}

func (s *stream) isAtEqualSign() bool {
	return s.current == '='
}

func (s *stream) isAtSpace() bool {
	return unicode.IsSpace(s.current)
}
