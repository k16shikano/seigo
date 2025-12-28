package page

import "testing"

func TestValidatePageLabel(t *testing.T) {
	tests := []struct {
		label    string
		maxPage  int
		wantErr  bool
		errorMsg string
	}{
		// Valid cases
		{"1", 100, false, ""},
		{"12", 100, false, ""},
		{"123", 200, false, ""},
		{"i", 0, false, ""},
		{"ii", 0, false, ""},
		{"iii", 0, false, ""},
		{"xii", 0, false, ""},
		{"I", 0, false, ""},
		{"XII", 0, false, ""},
		{"a-1", 0, false, ""},
		{"A-1", 0, false, ""},
		{"1-1", 0, false, ""},
		{"appendix-a", 0, false, ""},
		{"Appendix A", 0, false, ""},
		{"appendix", 0, false, ""},
		{"p.12", 0, false, ""},
		{"Fig 3", 0, false, ""},
		{"Figure 10", 0, false, ""},
		{"Table 5", 0, false, ""},
		{"a1", 0, false, ""},
		{"A1", 0, false, ""},

		// Full-width variants
		{"１", 100, false, ""},
		{"１２", 100, false, ""},
		{"Ａ１", 0, false, ""},

		// Invalid cases - empty
		{"", 0, true, "ページ番号を入力してください"},
		{"   ", 0, true, "ページ番号を入力してください"},

		// Invalid cases - too long
		{"this-is-a-very-long-page-number-label", 0, true, "30文字以内"},

		// Invalid cases - invalid characters
		{"page@12", 0, true, "使用できない文字"},
		{"12#", 0, true, "使用できない文字"},
		{"page!1", 0, true, "使用できない文字"},

		// Invalid cases - exceeds max page
		{"100", 50, true, "ページ数を超えています"},
		{"999", 100, true, "ページ数を超えています"},

		// Invalid cases - zero or negative
		{"0", 0, true, "1以上である必要"},
		{"-1", 0, true, "形式が不正"}, // "-1" might match section pattern but not a valid page number

		// Invalid cases - nonsensical patterns
		{"xyz", 0, true, "形式が不正"},
		{"abc def ghi", 0, true, "形式が不正"},
		{"12 34 56", 0, true, "形式が不正"},
	}

	for _, tt := range tests {
		t.Run(tt.label, func(t *testing.T) {
			errMsg := ValidatePageLabel(tt.label, tt.maxPage)
			hasErr := errMsg != ""

			if hasErr != tt.wantErr {
				t.Errorf("ValidatePageLabel(%q, %d) error = %v, wantErr %v (msg: %q)",
					tt.label, tt.maxPage, hasErr, tt.wantErr, errMsg)
				return
			}

			if tt.wantErr && tt.errorMsg != "" {
				if !contains(errMsg, tt.errorMsg) {
					t.Errorf("ValidatePageLabel(%q, %d) error message = %q, want to contain %q",
						tt.label, tt.maxPage, errMsg, tt.errorMsg)
				}
			}
		})
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && len(substr) > 0 &&
		(s[:len(substr)] == substr || s[len(s)-len(substr):] == substr ||
		findSubstring(s, substr)))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
