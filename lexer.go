package main

import (
	"fmt"
	"strings"
	"unicode"
)

type TokenType int

const (
	TokenUnknown TokenType = iota
	TokenInstruction
	TokenRegister
	TokenNumber
	TokenString
	TokenLabel
	TokenLabelRef
	TokenComma
	TokenComment
	TokenEOL
	TokenEOF
)

type Token struct {
	Type  TokenType
	Value string
	Line  int
	Col   int
}

func (t Token) String() string {
	return fmt.Sprintf("%v('%s')", t.Type, t.Value)
}

type Lexer struct {
	source []rune
	pos    int
	line   int
	col    int
}

func NewLexer(source string) *Lexer {
	return &Lexer{
		source: []rune(source),
		pos:    0,
		line:   1,
		col:    1,
	}
}

func (l *Lexer) NextToken() Token {
	for l.pos < len(l.source) {
		ch := l.source[l.pos]

		switch {
		case unicode.IsSpace(ch):
			if ch == '\n' {
				l.line++
				l.col = 1
				token := Token{TokenEOL, "\n", l.line - 1, l.col - 1}
				l.pos++
				return token
			} else if ch != '\t' && ch != ' ' {
				l.col++
			}
			l.pos++

		case ch == ';':
			start := l.pos
			for l.pos < len(l.source) && l.source[l.pos] != '\n' {
				l.pos++
			}
			token := Token{TokenComment, string(l.source[start:l.pos]), l.line, l.col}
			l.col += len(token.Value)
			return token

		case ch == ',':
			token := Token{TokenComma, ",", l.line, l.col}
			l.pos++
			l.col++
			return token

		case ch == '@':
			start := l.pos + 1
			l.pos++
			l.col++
			for l.pos < len(l.source) && (unicode.IsLetter(l.source[l.pos]) || unicode.IsDigit(l.source[l.pos]) || l.source[l.pos] == '_') {
				l.pos++
			}
			token := Token{TokenLabelRef, string(l.source[start:l.pos]), l.line, l.col - 1}
			l.col += len(token.Value)
			return token

		case ch == ':':
			start := l.pos + 1
			l.pos++
			l.col++
			for l.pos < len(l.source) && (unicode.IsLetter(l.source[l.pos]) || unicode.IsDigit(l.source[l.pos]) || l.source[l.pos] == '_') {
				l.pos++
			}
			token := Token{TokenLabel, string(l.source[start:l.pos]), l.line, l.col - 1}
			l.col += len(token.Value)
			return token

		case unicode.IsLetter(ch) || ch == '_':
			start := l.pos
			for l.pos < len(l.source) && (unicode.IsLetter(l.source[l.pos]) || unicode.IsDigit(l.source[l.pos]) || l.source[l.pos] == '_') {
				l.pos++
			}
			value := string(l.source[start:l.pos])
			tokenType := TokenInstruction
			if strings.HasPrefix(value, "r") {
				tokenType = TokenRegister
			}
			token := Token{tokenType, value, l.line, l.col}
			l.col += len(value)
			return token

		case unicode.IsDigit(ch) || ch == '-':
			start := l.pos
			if ch == '-' {
				l.pos++
				l.col++
				if l.pos >= len(l.source) || !unicode.IsDigit(l.source[l.pos]) {
					return Token{TokenUnknown, "-", l.line, l.col - 1}
				}
			}
			for l.pos < len(l.source) && unicode.IsDigit(l.source[l.pos]) {
				l.pos++
			}
			token := Token{TokenNumber, string(l.source[start:l.pos]), l.line, l.col}
			l.col += len(token.Value)
			return token

		case ch == '"':
			var result []rune
			l.pos++
			l.col++
			for l.pos < len(l.source) && l.source[l.pos] != '"' {
				if l.source[l.pos] == '\\' && l.pos+1 < len(l.source) {
					// Handle escape sequences
					l.pos++
					l.col++
					switch l.source[l.pos] {
					case 'n':
						result = append(result, '\n')
					case 't':
						result = append(result, '\t')
					case '\\':
						result = append(result, '\\')
					case '"':
						result = append(result, '"')
					default:
						result = append(result, l.source[l.pos])
					}
				} else if l.source[l.pos] == '\n' {
					l.line++
					l.col = 1
					result = append(result, '\n')
				} else {
					result = append(result, l.source[l.pos])
					l.col++
				}
				l.pos++
			}
			if l.pos < len(l.source) {
				l.pos++
				l.col++
			}
			strValue := string(result)
			token := Token{TokenString, strValue, l.line, l.col - len(strValue) - 1}
			return token

		default:
			token := Token{TokenUnknown, string(ch), l.line, l.col}
			l.pos++
			l.col++
			return token
		}
	}

	return Token{TokenEOF, "", l.line, l.col}
}
