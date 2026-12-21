package store

import (
	"testing"
)

func TestParseSearchExpr(t *testing.T) {
	valid := []string{
		`type:Invoice`,
		`correspondent:"City Power" AND date:2025`,
		`(type:Invoice OR type:Receipt) AND NOT tag:paid`,
		`NOT ocr:failed AND (lease OR contract)`,
		`invoice OR receipt`,
		`type:Invoice NOT correspondent:Acme`,
		`date:2025-01..2025-06 AND "rent review"`,
		`date:>=2025-01-01 OR date:<=2020`,
	}
	for _, q := range valid {
		expr, err := ParseSearchExpr(q)
		if err != nil {
			t.Errorf("ParseSearchExpr(%q) error = %v", q, err)
			continue
		}
		if expr == nil {
			t.Errorf("ParseSearchExpr(%q) = nil", q)
			continue
		}
		sql, _ := expr.toSQL()
		if sql == "" {
			t.Errorf("ParseSearchExpr(%q).toSQL() is empty", q)
		}
	}

	invalid := []string{
		`(type:Invoice`,
		`type:Invoice)`,
		`AND type:Invoice`,
		`type:Invoice OR`,
		`NOT`,
		`type:`,
		`date:notadate`,
		`"unclosed`,
	}
	for _, q := range invalid {
		if _, err := ParseSearchExpr(q); err == nil {
			t.Errorf("ParseSearchExpr(%q) expected error, got nil", q)
		}
	}
}
