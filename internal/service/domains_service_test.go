package service

import "testing"

func TestIsValidDomain(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"valid .com", "example.com", true},
		{"valid .ru", "ya.ru", true},
		{"valid subdomain", "sub.example.com", true},
		{"valid with dash", "my-domain.example.com", true},
		{"empty string", "", false},
		{"single label", "localhost", false},
		{"starts with dash", "-example.com", false},
		{"ends with dash", "example-.com", false},
		{"spaces", "example .com", false},
		{"uppercase fails", "EXAMPLE.COM", false}, // must be lowercase
		{"too long label", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa.com", false}, // 65 chars
		{"valid max label", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa.com", true}, // 63 chars
		{"dot only", ".", false},
		{"double dot", "example..com", false},
		{"numeric", "123.456", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isValidDomain(tt.input)
			if got != tt.want {
				t.Errorf("isValidDomain(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}
