package greetings

import (
	"regexp"
	"testing"
)

func TestHello(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    *regexp.Regexp
		wantErr bool
	}{
		{
			name:  "correct name input",
			input: "Gladys",
			want:  regexp.MustCompile(`\b` + "Gladys" + `\b`),
		},
		{
			name:    "empty name input",
			input:   "",
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := Hello(test.input)

			if test.wantErr {
				if err == nil || got != "" {
					t.Fatalf(`Hello("") = %q, %v; want "", error`, got, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("Hello(%q) returned unexpected error: %v", test.input, err)
			}
			if !test.want.MatchString(got) {
				t.Errorf("Hello(%q) = %q; want %q", test.input, got, test.want)
			}
		})
	}
}
