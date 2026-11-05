package link

import (
	"strings"
	"testing"
	"time"

	"pendekin/auth"
)

func protectedLink(t *testing.T, confirm bool) *Link {
	t.Helper()
	hash, err := auth.HashPassword("secret")
	if err != nil {
		t.Fatal(err)
	}
	return &Link{HasPassword: true, passwordHash: hash, ConfirmRedirect: confirm}
}

func TestDecideUnlock(t *testing.T) {
	now := time.Now()
	both := protectedLink(t, true)
	pwOnly := protectedLink(t, false)
	valid := newUnlockToken(both, now)

	cases := []struct {
		name            string
		l               *Link
		password, token string
		want            unlockResult
	}{
		{"wrong password", both, "nope", "", unlockDenied},
		{"password then review", both, "secret", "", unlockReview},
		{"token after review", both, "", valid, unlockRedirect},
		{"forged token", both, "", "9999999999.abc", unlockExpired},
		{"password only link", pwOnly, "secret", "", unlockRedirect},
		{"token from another password", pwOnly, "", valid, unlockExpired},
		{"post skips no review", &Link{ConfirmRedirect: true}, "", "", unlockReview},
		{"plain link", &Link{}, "", "", unlockRedirect},
	}
	for _, c := range cases {
		if got := decideUnlock(c.l, c.password, c.token, now); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
	if got := decideUnlock(both, "", valid, now.Add(unlockTokenTTL+time.Minute)); got != unlockExpired {
		t.Errorf("expired token: got %v", got)
	}
}

func TestReviewPageAfterPassword(t *testing.T) {
	var b strings.Builder
	p := page{Title: "Before you continue", Dest: "https://example.com/x", Continue: "/a?go", Token: "123.sig"}
	if err := pageTmpl.Execute(&b, p); err != nil {
		t.Fatal(err)
	}
	html := b.String()
	for _, want := range []string{"https://example.com/x", `name="token"`, `value="123.sig"`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(html, `href="/a?go"`) {
		t.Error("must not link to ?go: that would ask for the password again")
	}
}

func TestDestChecks(t *testing.T) {
	labels := func(cs []check) string {
		var out []string
		for _, c := range cs {
			out = append(out, c.Label)
		}
		return strings.Join(out, "|")
	}
	cases := []struct {
		dest     string
		unlocked bool
		want     string
	}{
		{"https://example.com/", false, "Uses HTTPS|No disguised domain in the address"},
		{"https://example.com/", true, "Password verified|Uses HTTPS|No disguised domain in the address"},
		{"http://example.com/", false, "Not encrypted (no HTTPS)|No disguised domain in the address"},
		{"https://google.com@evil.com/", false, "Uses HTTPS|Text before @ hides the real domain"},
		{"https://xn--pple-43d.com/", false, "Uses HTTPS|Domain may imitate another site"},
	}
	for _, c := range cases {
		if got := labels(destChecks(c.dest, c.unlocked)); got != c.want {
			t.Errorf("%s: got %q, want %q", c.dest, got, c.want)
		}
	}
}
