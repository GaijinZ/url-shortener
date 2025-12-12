package utils

import (
	"testing"
)

func TestGenerateShortURL(t *testing.T) {
	tests := []struct {
		name     string
		length   int
		wantErr  bool
		errMsg   string
		validate func(string) bool
	}{
		{
			name:     "valid length 6",
			length:   6,
			wantErr:  false,
			validate: func(s string) bool { return len(s) == 6 },
		},
		{
			name:     "valid length 10",
			length:   10,
			wantErr:  false,
			validate: func(s string) bool { return len(s) == 10 },
		},
		{
			name:     "valid length 1",
			length:   1,
			wantErr:  false,
			validate: func(s string) bool { return len(s) == 1 },
		},
		{
			name:     "zero length",
			length:   0,
			wantErr:  true,
			errMsg:   "length must be positive",
			validate: func(s string) bool { return true },
		},
		{
			name:     "negative length",
			length:   -5,
			wantErr:  true,
			errMsg:   "length must be positive",
			validate: func(s string) bool { return true },
		},
		{
			name:     "large length 100",
			length:   100,
			wantErr:  false,
			validate: func(s string) bool { return len(s) == 100 },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GenerateShortURL(tt.length)

			if (err != nil) != tt.wantErr {
				t.Errorf("GenerateShortURL() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr && err != nil && err.Error() != tt.errMsg {
				t.Errorf("GenerateShortURL() error message = %v, want %v", err.Error(), tt.errMsg)
				return
			}

			if !tt.validate(got) {
				t.Errorf("GenerateShortURL() result validation failed: %v", got)
				return
			}

			// Validate all characters are from allowed set
			for _, ch := range got {
				if !isValidChar(rune(ch)) {
					t.Errorf("GenerateShortURL() contains invalid character: %c", ch)
				}
			}
		})
	}
}

func TestGenerateShortURLUniqueness(t *testing.T) {
	length := 8
	generated := make(map[string]bool)

	for i := 0; i < 100; i++ {
		shortURL, err := GenerateShortURL(length)
		if err != nil {
			t.Fatalf("GenerateShortURL() error = %v", err)
		}

		if generated[shortURL] {
			t.Errorf("GenerateShortURL() generated duplicate: %s", shortURL)
		}
		generated[shortURL] = true
	}

	if len(generated) != 100 {
		t.Errorf("GenerateShortURL() expected 100 unique values, got %d", len(generated))
	}
}

func isValidChar(ch rune) bool {
	validChars := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	for _, c := range validChars {
		if c == ch {
			return true
		}
	}
	return false
}
