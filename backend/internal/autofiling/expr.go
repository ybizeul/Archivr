// Package autofiling parses and evaluates keyword rules that automatically file
// documents into folders based on OCR text.
package autofiling

import (
	"fmt"
	"strings"
	"unicode"
)

// Expr is a parsed boolean keyword expression.
type Expr interface {
	eval(normalizedText string) bool
}

type wordExpr struct {
	needle string // lowercased, whitespace-collapsed
}

func (w wordExpr) eval(text string) bool {
	return strings.Contains(text, w.needle)
}

type andExpr struct {
	left, right Expr
}

func (a andExpr) eval(text string) bool {
	return a.left.eval(text) && a.right.eval(text)
}

type orExpr struct {
	left, right Expr
}

func (o orExpr) eval(text string) bool {
	return o.left.eval(text) || o.right.eval(text)
}

type notExpr struct {
	expr Expr
}

func (n notExpr) eval(text string) bool {
	return !n.expr.eval(text)
}

// Match reports whether text satisfies the compiled expression.
func Match(e Expr, text string) bool {
	if e == nil {
		return false
	}
	return e.eval(normalizeText(text))
}

// normalizeText lowercases s and collapses any run of whitespace into a single space,
// so quoted multi-word phrases still match across OCR line breaks.
func normalizeText(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	inSpace := false
	for _, r := range strings.ToLower(s) {
		if unicode.IsSpace(r) {
			if !inSpace && b.Len() > 0 {
				b.WriteByte(' ')
				inSpace = true
			}
			continue
		}
		b.WriteRune(r)
		inSpace = false
	}
	return strings.TrimRight(b.String(), " ")
}

type tokenKind int

const (
	tokEOF tokenKind = iota
	tokLParen
	tokRParen
	tokAnd
	tokOr
	tokNot
	tokWord
)

type token struct {
	kind tokenKind
	val  string
}

func tokenize(input string) ([]token, error) {
	var tokens []token
	i := 0
	for i < len(input) {
		r := rune(input[i])
		if unicode.IsSpace(r) {
			i++
			continue
		}
		switch input[i] {
		case '(':
			tokens = append(tokens, token{kind: tokLParen, val: "("})
			i++
		case ')':
			tokens = append(tokens, token{kind: tokRParen, val: ")"})
			i++
		case '"':
			i++
			var b strings.Builder
			closed := false
			for i < len(input) {
				if input[i] == '\\' && i+1 < len(input) && (input[i+1] == '"' || input[i+1] == '\\') {
					b.WriteByte(input[i+1])
					i += 2
					continue
				}
				if input[i] == '"' {
					i++
					closed = true
					break
				}
				b.WriteByte(input[i])
				i++
			}
			if !closed {
				return nil, fmt.Errorf("unclosed double quote")
			}
			val := normalizeText(b.String())
			if val == "" {
				return nil, fmt.Errorf("empty quoted keyword")
			}
			tokens = append(tokens, token{kind: tokWord, val: val})
		default:
			start := i
			for i < len(input) {
				c := input[i]
				if c == '(' || c == ')' || c == '"' || unicode.IsSpace(rune(c)) {
					break
				}
				i++
			}
			raw := input[start:i]
			switch strings.ToLower(raw) {
			case "and":
				tokens = append(tokens, token{kind: tokAnd, val: raw})
			case "or":
				tokens = append(tokens, token{kind: tokOr, val: raw})
			case "not":
				tokens = append(tokens, token{kind: tokNot, val: raw})
			default:
				tokens = append(tokens, token{kind: tokWord, val: normalizeText(raw)})
			}
		}
	}
	tokens = append(tokens, token{kind: tokEOF})
	return tokens, nil
}

type parser struct {
	tokens []token
	pos    int
}

func (p *parser) peek() token {
	return p.tokens[p.pos]
}

func (p *parser) next() token {
	t := p.tokens[p.pos]
	if p.pos < len(p.tokens)-1 {
		p.pos++
	}
	return t
}

// Parse compiles a keyword expression of the form:
//
//	(keyword1 and "keyword 2") or not keyword3
//
// "not" binds tighter than "and", which binds tighter than "or". Parentheses override precedence.
func Parse(input string) (Expr, error) {
	if strings.TrimSpace(input) == "" {
		return nil, fmt.Errorf("expression cannot be empty")
	}
	tokens, err := tokenize(input)
	if err != nil {
		return nil, err
	}
	p := &parser{tokens: tokens}
	expr, err := p.parseOr()
	if err != nil {
		return nil, err
	}
	if tok := p.peek(); tok.kind != tokEOF {
		return nil, fmt.Errorf("unexpected %q; expected 'and' or 'or'", tok.val)
	}
	return expr, nil
}

func (p *parser) parseOr() (Expr, error) {
	left, err := p.parseAnd()
	if err != nil {
		return nil, err
	}
	for p.peek().kind == tokOr {
		p.next()
		right, err := p.parseAnd()
		if err != nil {
			return nil, err
		}
		left = orExpr{left: left, right: right}
	}
	return left, nil
}

func (p *parser) parseAnd() (Expr, error) {
	left, err := p.parseNot()
	if err != nil {
		return nil, err
	}
	for p.peek().kind == tokAnd {
		p.next()
		right, err := p.parseNot()
		if err != nil {
			return nil, err
		}
		left = andExpr{left: left, right: right}
	}
	return left, nil
}

func (p *parser) parseNot() (Expr, error) {
	if p.peek().kind == tokNot {
		p.next()
		expr, err := p.parseNot()
		if err != nil {
			return nil, err
		}
		return notExpr{expr: expr}, nil
	}
	return p.parseFactor()
}

func (p *parser) parseFactor() (Expr, error) {
	tok := p.peek()
	switch tok.kind {
	case tokWord:
		p.next()
		return wordExpr{needle: tok.val}, nil
	case tokLParen:
		p.next()
		expr, err := p.parseOr()
		if err != nil {
			return nil, err
		}
		if p.peek().kind != tokRParen {
			return nil, fmt.Errorf("missing closing parenthesis")
		}
		p.next()
		return expr, nil
	case tokEOF:
		return nil, fmt.Errorf("unexpected end of expression")
	default:
		return nil, fmt.Errorf("unexpected %q; expected a keyword, 'not', or '('", tok.val)
	}
}
