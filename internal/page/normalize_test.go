package page

import "testing"

func TestNormalizePageLabel(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		// Whitespace handling (spaces are removed)
		{"  12  ", "12"},
		{"12   34", "1234"},

		// ASCII letter lowercasing
		{"XII", "xii"},
		{"Preface", "preface"},

		// Leading zeros
		{"0012", "12"},
		{"0", "0"},
		{"00", "0"},

		// Roman numerals (kept as lowercase)
		{"i", "i"},
		{"I", "i"},
		{"ii", "ii"},
		{"III", "iii"},
		{"iv", "iv"},
		{"V", "v"},
		{"vi", "vi"},
		{"VII", "vii"},
		{"viii", "viii"},
		{"IX", "ix"},
		{"x", "x"},
		{"XI", "xi"},
		{"xii", "xii"},

		// Mixed content (spaces and hyphens removed)
		{"p.12", "p.12"},
		{"12a", "12a"},
		{"Fig 3", "fig3"},

		// Only digits
		{"123", "123"},
		{"001", "1"},

		// Full-width to half-width conversion
		{"１", "1"},
		{"１２３", "123"},
		{"Ａ", "a"},
		{"ＡＢＣ", "abc"},
		{"Ａ１", "a1"},

		// Hyphen normalization and removal
		{"a-1", "a1"},
		{"A-1", "a1"},
		{"a 1", "a1"},
		{"Ａー１", "a1"},
		{"Ａ－１", "a1"},
		{"a—1", "a1"},  // Em dash
		{"a–1", "a1"},  // En dash
		{"a―1", "a1"},  // Horizontal bar

		// Complex cases - all should be the same
		{"a-1", "a1"},
		{"A-1", "a1"},
		{"a 1", "a1"},
		{"Ａ－１", "a1"},
		{"Ａー１", "a1"},
		{"A 1", "a1"},

		// Mixed full-width and half-width
		{"１２a", "12a"},
		{"a１２", "a12"},
		{"Ａ１Ｂ２", "a1b2"},

		// Page numbers with sections
		{"1-1", "11"},
		{"1 1", "11"},
		{"１－１", "11"},
		{"appendix-a", "appendixa"},
		{"Appendix A", "appendixa"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := NormalizePageLabel(tt.input)
			if result != tt.expected {
				t.Errorf("NormalizePageLabel(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestNormalizePageLabel_Equivalence(t *testing.T) {
	// Test that different representations normalize to the same value
	testGroups := [][]string{
		// Same page number, different representations
		{"i", "I"},
		{"1", "１"},
		{"a-1", "A-1", "a 1", "A 1", "Ａ－１", "Ａー１"},
		{"appendix-a", "Appendix-A", "APPENDIX A", "appendix a"},
	}

	for _, group := range testGroups {
		if len(group) < 2 {
			continue
		}
		normalized := make([]string, len(group))
		for i, input := range group {
			normalized[i] = NormalizePageLabel(input)
		}

		// All should be equal
		expected := normalized[0]
		for i, result := range normalized {
			if result != expected {
				t.Errorf("Equivalence test failed: %q normalized to %q, but %q normalized to %q",
					group[0], expected, group[i], result)
			}
		}
	}
}
