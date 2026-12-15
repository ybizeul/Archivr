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
		{
			name:  "not keyword absent",
			query: "not draft",
			text:  "Final Invoice",
			want:  true,
		},
		{
			name:  "not keyword present",
			query: "not draft",
			text:  "Draft Invoice",
			want:  false,
		},
		{
			name:  "and not excludes match",
			query: "invoice and not draft",
			text:  "Draft Invoice",
			want:  false,
		},
		{
			name:  "and not allows match",
			query: "invoice and not draft",
			text:  "Final Invoice",
			want:  true,
		},
		{
			name:  "not with parenthesized expression",
			query: "invoice and not (draft or cancelled)",
			text:  "Cancelled Invoice",
			want:  false,
		},
		{
			name:  "not binds tighter than and",
			query: "not a and b",
			text:  "a b",
			want:  false,
		},
		{
			name:  "not binds tighter than and true case",
			query: "not a and b",
			text:  "b",
			want:  true,
		},
		{
			name:  "not binds tighter than or",
			query: "not a or b",
			text:  "a b",
			want:  true,
		},
		{
			name:  "double negation",
			query: "not not invoice",
			text:  "Invoice #1",
			want:  true,
		},
		{
			name:  "uppercase NOT",
			query: "invoice AND NOT draft",
			text:  "Final Invoice",
			want:  true,
		},
		{
			name:  "quoted not as literal word",
			query: `"do not pay" and invoice`,
			text:  "Invoice - DO NOT PAY",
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
		"not",
		"foo not",
		"foo not bar",
		"foo and not",
		"not ()",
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
			{Kind: KindFolder, Query: `invoice and "electric company"`, FolderID: 10},
			{Kind: KindFolder, Query: `invoice`, FolderID: 20},
			{Kind: KindCorrespondent, Query: `"electric company"`, Correspondent: "Electric Co"},
			{Kind: KindCorrespondent, Query: `invoice`, Correspondent: "Generic Vendor"},
			{Kind: KindType, Query: `invoice`, TypeID: 5},
			{Kind: KindType, Query: `electric`, TypeID: 6},
		},
	}
	res := s.MatchAll("Electric Company Invoice")
	if res.FolderID == nil || *res.FolderID != 10 {
		t.Fatalf("folder = %v, want 10", res.FolderID)
	}
	if res.Correspondent == nil || *res.Correspondent != "Electric Co" {
		t.Fatalf("correspondent = %v, want Electric Co", res.Correspondent)
	}
	if res.TypeID == nil || *res.TypeID != 5 {
		t.Fatalf("type = %v, want 5", res.TypeID)
	}

	res2 := s.MatchAll("Water Invoice")
	if res2.FolderID == nil || *res2.FolderID != 20 {
		t.Fatalf("second folder = %v, want 20", res2.FolderID)
	}
	if res2.Correspondent == nil || *res2.Correspondent != "Generic Vendor" {
		t.Fatalf("second correspondent = %v, want Generic Vendor", res2.Correspondent)
	}
	if res2.TypeID == nil || *res2.TypeID != 5 {
		t.Fatalf("second type = %v, want 5", res2.TypeID)
	}

	res3 := s.MatchAll("Personal letter")
	if res3.FolderID != nil || res3.Correspondent != nil || res3.TypeID != nil {
		t.Fatalf("unexpected match: %+v", res3)
	}
}
