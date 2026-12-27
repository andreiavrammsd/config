package parser

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode"
)

type tokens struct {
	name  token
	value token
}

func (t *tokens) reset() {
	t.name.reset()
	t.value.reset()
}

type Parser struct {
	vars           map[string]string
	stream         stream
	tokens         tokens
	currentToken   tokenKind
	quote          rune
	innerQuoteOpen bool
}

// quotePreviousOffset points to the character before the current quote.
const quotePreviousOffset = 2

var (
	errMissingEqual = errors.New("missing '='")
	errMissingName  = errors.New("missing variable name")
	errMismatched   = errors.New("mismatched quotes")
	errUnterminated = errors.New("unterminated quote")
)

// Parse stores valid variables and reports malformed entries in input order.
func (p *Parser) Parse(r io.Reader, vars map[string]string) error {
	p.vars = vars
	p.stream.reset(r)
	p.resetEntry()

	var problems []error

	start := 1

	for {
		err := p.stream.advance()
		if err != nil && !errors.Is(err, io.EOF) {
			if len(problems) == 0 {
				return err
			}

			return errors.Join(append(problems, err)...)
		}

		if err != nil || p.isAtLineEnd() || p.isAtCommentBegin() {
			if problem := p.finishEntry(); problem != nil {
				problems = append(problems, fmt.Errorf("line %d: %w", start, problem))
			}

			if err != nil {
				return errors.Join(problems...)
			}

			p.resetEntry()

			if p.stream.isAtCommentBegin() {
				p.setToken(commentToken)
			}
		} else {
			p.consume()
		}

		if p.atToken(nameToken) {
			start = p.stream.line
		}
	}
}

func (p *Parser) consume() {
	switch {
	case p.atToken(commentToken):
		return
	case p.atToken(valueToken):
		p.tokens.value.append(p.stream.current)
		p.updateQuote()
	case p.stream.isAtEqualSign():
		p.setToken(valueToken)
	case !p.stream.isAtSpace():
		p.tokens.name.append(p.stream.current)
	}
}

func (p *Parser) resetEntry() {
	p.tokens.reset()
	p.setToken(nameToken)
	p.quote = 0
	p.innerQuoteOpen = false
}

func (p *Parser) finishEntry() error {
	switch {
	case p.mismatchedQuotes():
		return errMismatched
	case p.quote != 0:
		return errUnterminated
	case p.atToken(nameToken) && len(p.tokens.name) > 0:
		return errMissingEqual
	case p.atToken(valueToken):
		if len(p.tokens.name) == 0 {
			return errMissingName
		}

		p.vars[string(p.tokens.name)] = cleanVarValue(p.tokens.value)
	}

	return nil
}

func (p *Parser) mismatchedQuotes() bool {
	// Paired inner quotes can end a line in a valid multiline value.
	if !p.innerQuoteOpen {
		return false
	}

	for _, last := range slices.Backward(p.tokens.value) {
		if last == '\n' || last == '\r' {
			return false
		}

		if !unicode.IsSpace(last) {
			return last != p.quote && (last == '"' || last == '\'')
		}
	}

	return false
}

func (p *Parser) atToken(kind tokenKind) bool {
	return p.currentToken == kind
}

func (p *Parser) setToken(kind tokenKind) {
	p.currentToken = kind
}

func (p *Parser) isAtCommentBegin() bool {
	return p.quote == 0 && p.stream.isAtCommentBegin()
}

func (p *Parser) isAtLineEnd() bool {
	return p.stream.isAtLineEnd() && (p.quote == 0 || p.mismatchedQuotes())
}

func (p *Parser) updateQuote() {
	if p.stream.current != '"' && p.stream.current != '\'' {
		return
	}

	// An odd number of preceding backslashes means the quote is escaped.
	backslashes := 0
	for i := len(p.tokens.value) - quotePreviousOffset; i >= 0 && p.tokens.value[i] == '\\'; i-- {
		backslashes++
	}

	if backslashes%2 == 0 {
		switch p.quote {
		case 0:
			p.quote = p.stream.current
		case p.stream.current:
			p.quote = 0
			p.innerQuoteOpen = false
		default:
			p.innerQuoteOpen = !p.innerQuoteOpen
		}
	}
}

// cleanVarValue trims surrounding whitespace and quotes, and unescapes quotes in quoted values.
func cleanVarValue(value []rune) string {
	start, end := 0, len(value)

	for start < end && unicode.IsSpace(value[start]) {
		start++
	}

	for start < end && unicode.IsSpace(value[end-1]) {
		end--
	}

	if end-start >= 2 && (value[start] == '"' || value[start] == '\'') && value[start] == value[end-1] {
		for i := start; i < end-1; i++ {
			if value[i] == '\\' && value[i+1] == value[start] {
				copy(value[i:], value[i+1:])
				value = value[:len(value)-1]
				end--
			}
		}
	}

	return strings.Trim(strings.TrimSpace(string(value)), `"'`)
}

func New() *Parser {
	return &Parser{}
}
