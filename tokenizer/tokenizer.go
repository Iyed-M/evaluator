package tokenizer

import (
	"errors"
	"fmt"
	"log/slog"
)

type Tokenizer struct {
	payload []byte
	current int
}

type TokenType string

type token struct {
	Type  TokenType
	Value []byte
}

func (t token) String() string {
	if t.Type == TokenValue {
		return string(t.Value)
	}
	return string(t.Type)
}

// token enum
const (
	TokenValue      TokenType = "Value"
	TokenLeftParen  TokenType = "("
	TokenRightParen TokenType = ")"
	TokenOpPlus     TokenType = "+"
	TokenOpMinus    TokenType = "-"
	TokenOpMultiply TokenType = "*"
	TokenOpDivide   TokenType = "/"

	_TokenWhiteSpace TokenType = "whitespace"
)

func NewTokenizer(payload []byte) *Tokenizer {
	return &Tokenizer{
		payload: payload,
		current: 0,
	}
}

type SkipFlag uint8

const (
	SkipWhiteSpace SkipFlag = iota
)

func (t *Tokenizer) nextSkipWhiteSpace() (byte, error) {
	for {
		b, err := t.next()
		if err != nil {
			return 0, err
		}
		if !isWhiteSpace(b) {
			return b, nil
		}
	}
}

func isWhiteSpace(b byte) bool {
	return b == '\n' || b == '\r' || b == ' ' || b == '\t'
}

func (t *Tokenizer) next() (b byte, err error) {
	if len(t.payload) == 0 {
		return 0, ErrEOF
	}
	b = t.payload[0]
	t.payload = t.payload[1:]
	return b, nil
}

func (t *Tokenizer) peek() (b byte, err error) {
	if len(t.payload) == 0 {
		return 0, ErrEOF
	}
	return t.payload[0], nil
}

func (t *Tokenizer) getTokenValue(firstByte byte) ([]byte, error) {
	value := []byte{firstByte}

	// a number can only have 0 or 1 dot (1 in case of float)
	dotCount := 0
	for {
		b, err := t.peek()
		if errors.Is(err, ErrEOF) {
			return value, err
		}

		if err != nil {
			return nil, fmt.Errorf("could not parse token value: %w", err)
		}
		if !decimalOrDot(b) {
			if dotCount > 1 {
				return nil, fmt.Errorf("%w: numberValue=%s", ErrInvalidNumber, string(value))
			}
			return value, nil
		}

		if b == '.' {
			dotCount++
		}
		value = append(value, b)
		t.nextSkipWhiteSpace()
	}
}

func (t *Tokenizer) Tokenize() ([]token, error) {
	var tokens []token
	for t.current < len(t.payload) {
		slog.Info("new tokenize iteration", "tokens", tokens)
		b, err := t.nextSkipWhiteSpace()
		if errors.Is(err, ErrEOF) {
			return tokens, nil
		}
		if err != nil {
			return nil, err
		}
		token, err := t.token(b)
		if errors.Is(err, ErrEOF) {
			return tokens, nil
		}
		if err != nil {
			return nil, err
		}

		if token.Type != _TokenWhiteSpace {
			tokens = append(tokens, token)
		}
	}
	return tokens, nil
}

func (t *Tokenizer) token(b byte) (token, error) {
	var token token
	switch {
	case isWhiteSpace(b):
		token.Type = _TokenWhiteSpace
	case b == '(':
		token.Type = TokenLeftParen
	case b == ')':
		token.Type = TokenRightParen
	case b == '*':
		token.Type = TokenOpMultiply
	case b == '-':
		token.Type = TokenOpMinus
	case b == '+':
		token.Type = TokenOpPlus
	case b == '/':
		token.Type = TokenOpDivide
	case decimalOrDot(b):
		value, err := t.getTokenValue(b)
		assignToken := func() {
			token.Type = TokenValue
			token.Value = value
		}
		if errors.Is(err, ErrEOF) {
			assignToken()
			break
		}
		if err != nil {
			return token, fmt.Errorf("failed to parse value token: %w", err)
		}
		assignToken()
	default:
		return token, fmt.Errorf("can not tokenize unrecognizable byte=%b byte_string=%s", b, string(b))
	}
	return token, nil
}

func decimalOrDot(b byte) bool {
	return b >= '0' && b <= '9' || b == '.'
}

var (
	ErrInvalidNumber = errors.New("invalid number")
	ErrEOF           = errors.New("EOF")
)
