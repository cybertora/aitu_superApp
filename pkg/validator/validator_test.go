package validator

import "testing"

type sample struct {
	Email    string `validate:"required,aitu_email"`
	Password string `validate:"required,strong_password"`
}

func TestAituRules(t *testing.T) {
	v := Get()
	cases := []struct {
		name string
		in   sample
		ok   bool
	}{
		{"valid", sample{Email: "rasul@astanait.edu.kz", Password: "Strong123"}, true},
		{"bad domain", sample{Email: "rasul@gmail.com", Password: "Strong123"}, false},
		{"weak password", sample{Email: "r@astanait.edu.kz", Password: "weakweak"}, false},
		{"no digit", sample{Email: "r@astanait.edu.kz", Password: "StrongPwd"}, false},
		{"too short", sample{Email: "r@astanait.edu.kz", Password: "A1bcdef"}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := v.Struct(tc.in)
			if tc.ok && err != nil {
				t.Fatalf("expected ok, got %v", err)
			}
			if !tc.ok && err == nil {
				t.Fatalf("expected error")
			}
		})
	}
}
