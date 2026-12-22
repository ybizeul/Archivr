package store

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// searchExpr is a parsed boolean search expression combining full-text terms and document criteria.
type searchExpr interface {
	toSQL() (string, []any)
	positiveTextTerms(out *[]string)
}

type searchAnd struct{ left, right searchExpr }
type searchOr struct{ left, right searchExpr }
type searchNot struct{ expr searchExpr }
type searchText struct{ raw string }
type searchCriterion struct {
	prop  string // title, type, correspondent, date, ocr, tag
	value string
	from  string // populated when prop == "date"
	to    string // populated when prop == "date"
}

func (a searchAnd) toSQL() (string, []any) {
	ls, la := a.left.toSQL()
	rs, ra := a.right.toSQL()
	return "(" + ls + " AND " + rs + ")", append(la, ra...)
}

func (a searchAnd) positiveTextTerms(out *[]string) {
	a.left.positiveTextTerms(out)
	a.right.positiveTextTerms(out)
}

func (o searchOr) toSQL() (string, []any) {
	ls, la := o.left.toSQL()
	rs, ra := o.right.toSQL()
	return "(" + ls + " OR " + rs + ")", append(la, ra...)
}

func (o searchOr) positiveTextTerms(out *[]string) {
	o.left.positiveTextTerms(out)
	o.right.positiveTextTerms(out)
}

func (n searchNot) toSQL() (string, []any) {
	s, a := n.expr.toSQL()
	return "(NOT (" + s + "))", a
}

func (n searchNot) positiveTextTerms(_ *[]string) {}

func (t searchText) toSQL() (string, []any) {
	match := FTSQuery(t.raw)
	if match == "" {
		return "1=1", nil
	}
	return "d.id IN (SELECT document_id FROM documents_fts WHERE documents_fts MATCH ?)", []any{match}
}

func (t searchText) positiveTextTerms(out *[]string) {
	*out = append(*out, t.raw)
}

func (c searchCriterion) toSQL() (string, []any) {
	switch c.prop {
	case "title":
		match := FTSQuery(c.value)
		if match == "" {
			return "1=1", nil
		}
		return "d.id IN (SELECT document_id FROM documents_fts WHERE documents_fts MATCH ?)", []any{"title : (" + match + ")"}
	case "type":
		if id, err := strconv.ParseInt(c.value, 10, 64); err == nil && id > 0 {
			return "(d.type_id = ? OR COALESCE(t.name, '') = ? COLLATE NOCASE)", []any{id, c.value}
		}
		return "COALESCE(t.name, '') = ? COLLATE NOCASE", []any{c.value}
	case "correspondent":
		return "COALESCE(c.name, '') = ? COLLATE NOCASE", []any{c.value}
	case "ocr":
		return "d.ocr_status = ?", []any{strings.ToLower(c.value)}
	case "tag":
		return `EXISTS (SELECT 1 FROM document_tags dt JOIN tags tg ON tg.id = dt.tag_id
			WHERE dt.document_id = d.id AND tg.name = ? COLLATE NOCASE)`, []any{c.value}
	case "date":
		if c.from != "" && c.to != "" {
			return "(d.document_date IS NOT NULL AND d.document_date >= ? AND d.document_date <= ?)", []any{c.from, c.to}
		}
		if c.from != "" {
			return "(d.document_date IS NOT NULL AND d.document_date >= ?)", []any{c.from}
		}
		return "(d.document_date IS NOT NULL AND d.document_date <= ?)", []any{c.to}
	default:
		return "1=1", nil
	}
}

func (c searchCriterion) positiveTextTerms(out *[]string) {
	if c.prop == "title" {
		*out = append(*out, c.value)
	}
}

// positiveTerms joins the words an expression looks for, leaving out negated ones, for excerpts.
func positiveTerms(expr searchExpr) string {
	var terms []string
	expr.positiveTextTerms(&terms)
	return strings.Join(terms, " ")
}

type sTokKind int

const (
	sTokEOF sTokKind = iota
	sTokLParen
	sTokRParen
	sTokAnd
	sTokOr
	sTokNot
	sTokWord
	sTokCriterion
)

type sToken struct {
	kind  sTokKind
	prop  string
	val   string
}

var searchProps = map[string]bool{
	"title":         true,
	"type":          true,
	"correspondent": true,
	"date":          true,
	"ocr":           true,
	"tag":           true,
}

// isStructuredSearch reports whether q uses boolean operators, parentheses, or property:value criteria.
func isStructuredSearch(q string) bool {
	tokens, err := tokenizeSearch(q)
	if err != nil {
		return true
	}
	for _, tok := range tokens {
		if tok.kind != sTokWord {
			return true
		}
	}
	return false
}

func tokenizeSearch(input string) ([]sToken, error) {
	var tokens []sToken
	i := 0
	for i < len(input) {
		if unicode.IsSpace(rune(input[i])) {
			i++
			continue
		}
		switch input[i] {
		case '(':
			tokens = append(tokens, sToken{kind: sTokLParen, val: "("})
			i++
		case ')':
			tokens = append(tokens, sToken{kind: sTokRParen, val: ")"})
			i++
		case '"':
			val, next, err := readQuoted(input, i)
			if err != nil {
				return nil, err
			}
			i = next
			if val != "" {
				tokens = append(tokens, sToken{kind: sTokWord, val: val})
			}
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
			// Check for property:value (with optional quoted value right after ':').
			if colon := strings.IndexByte(raw, ':'); colon > 0 {
				prop := strings.ToLower(raw[:colon])
				if searchProps[prop] {
					val := raw[colon+1:]
					if val == "" && i < len(input) && input[i] == '"' {
						qval, next, err := readQuoted(input, i)
						if err != nil {
							return nil, err
						}
						val = qval
						i = next
					}
					if val == "" {
						return nil, fmt.Errorf("missing value for %s:", prop)
					}
					tokens = append(tokens, sToken{kind: sTokCriterion, prop: prop, val: val})
					continue
				}
			}
			switch strings.ToUpper(raw) {
			case "AND":
				tokens = append(tokens, sToken{kind: sTokAnd, val: raw})
			case "OR":
				tokens = append(tokens, sToken{kind: sTokOr, val: raw})
			case "NOT":
				tokens = append(tokens, sToken{kind: sTokNot, val: raw})
			default:
				tokens = append(tokens, sToken{kind: sTokWord, val: raw})
			}
		}
	}
	return tokens, nil
}

func readQuoted(input string, start int) (string, int, error) {
	i := start + 1
	var b strings.Builder
	for i < len(input) {
		if input[i] == '\\' && i+1 < len(input) && (input[i+1] == '"' || input[i+1] == '\\') {
			b.WriteByte(input[i+1])
			i += 2
			continue
		}
		if input[i] == '"' {
			return strings.TrimSpace(b.String()), i + 1, nil
		}
		b.WriteByte(input[i])
		i++
	}
	return "", i, fmt.Errorf("unclosed double quote")
}

type searchParser struct {
	tokens []sToken
	pos    int
}

func (p *searchParser) peek() sToken {
	if p.pos >= len(p.tokens) {
		return sToken{kind: sTokEOF}
	}
	return p.tokens[p.pos]
}

func (p *searchParser) next() sToken {
	tok := p.peek()
	if p.pos < len(p.tokens) {
		p.pos++
	}
	return tok
}

// ParseSearchExpr parses a boolean search query with AND, OR, NOT, parentheses,
// property:value criteria, and free-text terms.
func ParseSearchExpr(q string) (searchExpr, error) {
	tokens, err := tokenizeSearch(q)
	if err != nil {
		return nil, err
	}
	if len(tokens) == 0 {
		return nil, nil
	}
	p := &searchParser{tokens: tokens}
	expr, err := p.parseOr()
	if err != nil {
		return nil, err
	}
	if p.peek().kind != sTokEOF {
		return nil, fmt.Errorf("unexpected %q", p.peek().val)
	}
	return expr, nil
}

func (p *searchParser) parseOr() (searchExpr, error) {
	left, err := p.parseAnd()
	if err != nil {
		return nil, err
	}
	for p.peek().kind == sTokOr {
		p.next()
		right, err := p.parseAnd()
		if err != nil {
			return nil, err
		}
		left = searchOr{left: left, right: right}
	}
	return left, nil
}

func (p *searchParser) parseAnd() (searchExpr, error) {
	left, err := p.parseNot()
	if err != nil {
		return nil, err
	}
	for {
		k := p.peek().kind
		if k == sTokAnd {
			p.next()
			right, err := p.parseNot()
			if err != nil {
				return nil, err
			}
			left = searchAnd{left: left, right: right}
			continue
		}
		// Implicit AND between adjacent terms, criteria, NOT, or '('.
		if k == sTokWord || k == sTokCriterion || k == sTokNot || k == sTokLParen {
			right, err := p.parseNot()
			if err != nil {
				return nil, err
			}
			left = searchAnd{left: left, right: right}
			continue
		}
		break
	}
	return left, nil
}

func (p *searchParser) parseNot() (searchExpr, error) {
	if p.peek().kind == sTokNot {
		p.next()
		inner, err := p.parseNot()
		if err != nil {
			return nil, err
		}
		return searchNot{expr: inner}, nil
	}
	return p.parsePrimary()
}

func (p *searchParser) parsePrimary() (searchExpr, error) {
	tok := p.peek()
	switch tok.kind {
	case sTokLParen:
		p.next()
		inner, err := p.parseOr()
		if err != nil {
			return nil, err
		}
		if p.peek().kind != sTokRParen {
			return nil, fmt.Errorf("missing closing parenthesis")
		}
		p.next()
		return inner, nil
	case sTokWord:
		p.next()
		return searchText{raw: tok.val}, nil
	case sTokCriterion:
		p.next()
		if tok.prop == "date" {
			from, to, err := parseDateRange(tok.val)
			if err != nil {
				return nil, err
			}
			return searchCriterion{prop: "date", value: tok.val, from: from, to: to}, nil
		}
		return searchCriterion{prop: tok.prop, value: tok.val}, nil
	default:
		return nil, fmt.Errorf("expected a search term or criterion")
	}
}

func parseDateBound(raw string, end bool) (string, error) {
	s := strings.TrimSpace(raw)
	switch len(s) {
	case 4:
		y, err := strconv.Atoi(s)
		if err != nil || y < 1000 || y > 9999 {
			return "", fmt.Errorf("invalid date %q", raw)
		}
		if end {
			return fmt.Sprintf("%04d-12-31", y), nil
		}
		return fmt.Sprintf("%04d-01-01", y), nil
	case 7:
		t, err := time.Parse("2006-01", s)
		if err != nil {
			return "", fmt.Errorf("invalid date %q", raw)
		}
		if end {
			last := t.AddDate(0, 1, -1)
			return last.Format("2006-01-02"), nil
		}
		return t.Format("2006-01-02"), nil
	case 10:
		t, err := time.Parse("2006-01-02", s)
		if err != nil {
			return "", fmt.Errorf("invalid date %q", raw)
		}
		return t.Format("2006-01-02"), nil
	default:
		return "", fmt.Errorf("invalid date %q", raw)
	}
}

func parseDateRange(raw string) (string, string, error) {
	s := strings.TrimSpace(raw)
	if strings.HasPrefix(s, ">=") {
		from, err := parseDateBound(s[2:], false)
		return from, "", err
	}
	if strings.HasPrefix(s, "<=") {
		to, err := parseDateBound(s[2:], true)
		return "", to, err
	}
	if strings.Contains(s, "..") {
		parts := strings.Split(s, "..")
		if len(parts) != 2 {
			return "", "", fmt.Errorf("invalid date range %q", raw)
		}
		var from, to string
		var err error
		if strings.TrimSpace(parts[0]) != "" {
			if from, err = parseDateBound(parts[0], false); err != nil {
				return "", "", err
			}
		}
		if strings.TrimSpace(parts[1]) != "" {
			if to, err = parseDateBound(parts[1], true); err != nil {
				return "", "", err
			}
		}
		if from == "" && to == "" {
			return "", "", fmt.Errorf("invalid date range %q", raw)
		}
		return from, to, nil
	}
	from, err := parseDateBound(s, false)
	if err != nil {
		return "", "", err
	}
	to, err := parseDateBound(s, true)
	return from, to, err
}
