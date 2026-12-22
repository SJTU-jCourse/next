package identity

import "testing"

func TestEmailWhitelist_AllowsExactAndDomain(t *testing.T) {
	w := NewEmailWhitelist([]string{"alice@example.edu", "@jcourse.edu", "@sjtu.edu.cn", "@alumni.sjtu.edu.cn"})

	cases := []struct {
		email string
		want  bool
	}{
		{email: "alice@example.edu", want: true},
		{email: "bob@jcourse.edu", want: true},
		{email: "bob@sjtu.edu.cn", want: true},
		{email: "bob@alumni.sjtu.edu.cn", want: true},
		{email: "bob@example.com", want: false},
		{email: "bob@evil.sjtu.edu.cn", want: false},
		{email: "@sjtu.edu.cn", want: false},
		{email: "bob@alumni.sjtu.edu.cn.extra", want: false},
	}

	for _, tc := range cases {
		if got := w.Allows(tc.email); got != tc.want {
			t.Fatalf("Allows(%q) = %v, want %v", tc.email, got, tc.want)
		}
	}
}

func TestUsernameFromEmail(t *testing.T) {
	deriver := NewBLAKE2bUsernameDeriver(UsernameDeriverConfig{Salt: "SALT"})
	got, err := deriver.UsernameFromEmail("Alice@Example.EDU")
	if err != nil {
		t.Fatalf("UsernameFromEmail: %v", err)
	}
	if got != "ca96242b3be38504f62aedd9191470aa" {
		t.Fatalf("UsernameFromEmail = %q", got)
	}

	alumni, err := deriver.UsernameFromEmail("alice@alumni.sjtu.edu.cn")
	if err != nil {
		t.Fatalf("UsernameFromEmail alumni: %v", err)
	}
	sjtu, err := deriver.UsernameFromEmail("alice@sjtu.edu.cn")
	if err != nil {
		t.Fatalf("UsernameFromEmail sjtu: %v", err)
	}
	if alumni != sjtu {
		t.Fatalf("same local part usernames differ: %q != %q", alumni, sjtu)
	}

	for _, email := range []string{"not an email", "@sjtu.edu.cn", "alice@", "alice@sjtu@edu.cn", "alice @sjtu.edu.cn"} {
		if _, err := deriver.UsernameFromEmail(email); err == nil {
			t.Fatalf("UsernameFromEmail(%q) expected invalid email error", email)
		}
	}
}

func TestValidateEmailDomain(t *testing.T) {
	allowed := DefaultEmailDomains()
	for _, email := range []string{"alice@sjtu.edu.cn", "Alice@Alumni.SJTU.edu.cn"} {
		if err := ValidateEmailDomain(email, allowed); err != nil {
			t.Fatalf("ValidateEmailDomain(%q) = %v", email, err)
		}
	}
	for _, email := range []string{"alice@example.com", "alice@evil.sjtu.edu.cn", "alice", "@sjtu.edu.cn"} {
		if err := ValidateEmailDomain(email, allowed); err == nil {
			t.Fatalf("ValidateEmailDomain(%q) expected error", email)
		}
	}
	if err := ValidateEmailDomain("alice@anything.com", nil); err != nil {
		t.Fatalf("empty allowed domains should skip validation: %v", err)
	}
}
