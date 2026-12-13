package autofiling

import "testing"

func TestParseAndMatch(t *testing.T) {
	tests := []struct {
		name  string
		query string
		text  string
		want  bool
	}{
		{
			name:  "single keyword case insensitive",
			query: "Invoice",
			text:  "Monthly INVOICE #1234",
			want:  true,
		},
		{
			name:  "and both present",
			query: "invoice and electric",
			text:  "Electric Company Invoice",
			want:  true,
		},
		{
			name:  "and one missing",
			query: "invoice and water",
			text:  "Electric Company Invoice",
			want:  false,
		},
		{
			name:  "or either present",
			query: "water or electric",
			text:  "Electric Company Invoice",
			want:  true,
		},
		{
			name:  "parentheses with and/or",
			query: "(Keyword1 and keyword2) or keyword3",
			text:  "Only keyword3 is here",
			want:  true,
		},
		{
			name:  "precedence and binds tighter than or",
			query: "a or b and c",
			text:  "a",
			want:  true,
		},
		{
			name:  "precedence and binds tighter than or false case",
			query: "a or b and c",
			text:  "b",
			want:  false,
		},
		{
			name:  "parentheses override precedence",
			query: "(a or b) and c",
			text:  "a",
			want:  false,
		},
		{
			name:  "quoted phrase with spaces",
			query: `"electric company" and invoice`,
			text:  "Bill from Electric\n  Company - Invoice",
			want:  true,
		},
		{
			name:  "quoted phrase containing and/or as literal words",
			query: `"terms and conditions" or "profit or loss"`,
			text:  "See Terms and Conditions attached",
			want:  true,
		},
		{
			name:  "uppercase operators",
			query: `(Alpha AND Beta) OR Gamma`,
			text:  "alpha beta",
			want:  true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			expr, err := Parse(tc.query)
			if err != nil {
				t.Fatalf("Parse(%q) error: %v", tc.query, err)
			}
			if got := Match(expr, tc.text); got != tc.want {
				t.Errorf("Match(%q, %q) = %v, want %v", tc.query, tc.text, got, tc.want)
			}
		})
	}
}

func TestParseErrors(t *testing.T) {
	bad := []string{
		"",
		"   ",
		"and",
		"or",
		"foo and",
		"foo or",
		"and foo",
		"(foo and bar",
		"foo and bar)",
		"()",
		`"unclosed quote`,
		`""`,
		`"   "`,
		"foo bar",
		"(foo) (bar)",
	}
	for _, q := range bad {
		if _, err := Parse(q); err == nil {
			t.Errorf("Parse(%q) succeeded, want error", q)
		}
	}
}

func TestSettingsMatchOrder(t *testing.T) {
	s := Settings{
		Rules: []Rule{
			{Query: `invoice and "electric company"`, FolderID: 10},
			{Query: `invoice`, FolderID: 20},
		},
	}
	if id, ok := s.Match("Electric Company Invoice"); !ok || id != 10 {
		t.Fatalf("first match = (%d, %v), want (10, true)", id, ok)
	}
	if id, ok := s.Match("Water Invoice"); !ok || id != 20 {
		t.Fatalf("second match = (%d, %v), want (20, true)", id, ok)
	}
	if _, ok := s.Match("Personal letter"); ok {
		t.Fatalf("unexpected match")
	}
}
