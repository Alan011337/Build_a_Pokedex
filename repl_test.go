package main


import(
	"testing"
)


func TestCleanInput(t *testing.T) {
    cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "  Baga  Yallo  ",
			expected: []string{"baga", "yallo"},
		},
		{
			input:    "  CHUDAI  WATTA  ",
			expected: []string{"chudai", "watta"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		// Check the length of the actual slice
		// if they don't match, use t.Errorf and continue to the next case
		if len(actual) != len(c.expected) {
			t.Errorf("Expected Length: %v; Actual Length: %v", len(c.expected), len(actual))
			continue
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			// Check each word in the slice
			// if they don't match, use t.Errorf to print an error message
			// and fail the test
			if word != expectedWord {
				t.Errorf("Expected Word: %s; Actual Word: %s", expectedWord, word)
			}
		}
	}
}