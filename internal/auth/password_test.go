package auth

import "testing"

func TestPasswordHashRoundTrip(t *testing.T) {
	hash, err := HashPassword("Secure123")
	if err != nil {
		t.Fatalf("HashPassword returned an error: %v", err)
	}
	if !CheckPassword(hash, "Secure123") {
		t.Fatal("expected password to match its hash")
	}
	if CheckPassword(hash, "wrong-password") {
		t.Fatal("did not expect a different password to match")
	}
}

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		valid    bool
	}{
		{"valid", "member123", true},
		{"too short", "a1", false},
		{"letters only", "password", false},
		{"numbers only", "12345678", false},
		{"surrounding spaces", " member123 ", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := ValidatePassword(test.password)
			if (err == nil) != test.valid {
				t.Fatalf("ValidatePassword(%q) error=%v, valid=%v", test.password, err, test.valid)
			}
		})
	}
}
