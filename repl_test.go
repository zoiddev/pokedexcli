package main

import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		// add more cases here
		{
			input:    "Pikachu, I choose you!",
			expected: []string{"pikachu", "i", "choose", "you"},
		},
		{
			input:    "Gotta catch ’em all!",
			expected: []string{"gotta", "catch", "em", "all"},
		},
		{
			input:    "PREPARE for trouble and make it DOUBLE!",
			expected: []string{"prepare", "for", "trouble", "and", "make", "it", "double"},
		},
		{
			input:    "",
			expected: []string{},
		},
	}		

for _, c := range cases {
	actual := cleanInput(c.input)
	// Check the length of the actual slice
	// if they don't match, use t.Errorf and continue to the next case
	if len(actual) != len(c.expected) {
		t.Errorf("Length mismatch Expected %d, got %d",len(c.expected), len(actual) )
	}
	for i := range actual {
		word := actual[i]
		expectedWord := c.expected[i]
		// Check each word in the slice
		// if they don't match, use t.Errorf to print an error message
		// and fail the test
		if len(word) != len(expectedWord){
			t.Errorf("Word length mismatch, expected %s Length: %d got %s Length: %d", 
				expectedWord, len(expectedWord), word, len(word))
			t.Fail()
		}
	}
}	
}