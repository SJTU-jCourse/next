package identity

import (
	"encoding/hex"
	"strings"

	"jcourse/pkg/apperr"

	"golang.org/x/crypto/blake2b"
)

var ErrEmailNotAllowed = apperr.ErrEmailNotAllowed

const (
	EmailDomainSJTU       = "@sjtu.edu.cn"
	EmailDomainAlumniSJTU = "@alumni.sjtu.edu.cn"
)

func DefaultEmailDomains() []string {
	return []string{EmailDomainSJTU, EmailDomainAlumniSJTU}
}

type EmailWhitelist struct {
	entries []string
}

type UsernameDeriver interface {
	UsernameFromEmail(email string) (string, error)
}

type UsernameDeriverConfig struct {
	Salt string
}

type BLAKE2bUsernameDeriver struct {
	salt string
}

func NewBLAKE2bUsernameDeriver(config UsernameDeriverConfig) *BLAKE2bUsernameDeriver {
	return &BLAKE2bUsernameDeriver{salt: config.Salt}
}

func NewEmailWhitelist(entries []string) EmailWhitelist {
	normalized := make([]string, 0, len(entries))
	for _, entry := range entries {
		entry = strings.ToLower(strings.TrimSpace(entry))
		if entry != "" {
			normalized = append(normalized, entry)
		}
	}
	return EmailWhitelist{entries: normalized}
}

func splitEmail(email string) (localPart, domain string, ok bool) {
	email = strings.TrimSpace(email)
	if email == "" || strings.ContainsAny(email, " \t\r\n") {
		return "", "", false
	}
	localPart, domain, ok = strings.Cut(email, "@")
	if !ok || localPart == "" || domain == "" || strings.Contains(domain, "@") {
		return "", "", false
	}
	return localPart, domain, true
}

func (d *BLAKE2bUsernameDeriver) UsernameFromEmail(email string) (string, error) {
	localPart, _, ok := splitEmail(email)
	if !ok {
		return "", ErrEmailNotAllowed
	}

	h, err := blake2b.New(16, nil)
	if err != nil {
		return "", err
	}
	_, _ = h.Write([]byte(strings.ToLower(localPart) + d.salt))
	return hex.EncodeToString(h.Sum(nil)), nil
}

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func ValidateEmailDomain(email string, allowedDomains []string) error {
	_, domain, ok := splitEmail(email)
	if !ok {
		return ErrEmailNotAllowed
	}
	if len(allowedDomains) == 0 {
		return nil
	}
	domain = strings.ToLower(domain)
	for _, allowed := range allowedDomains {
		allowed = strings.ToLower(strings.TrimSpace(allowed))
		allowed = strings.TrimPrefix(allowed, "@")
		if allowed != "" && domain == allowed {
			return nil
		}
	}
	return ErrEmailNotAllowed
}

func (w EmailWhitelist) Allows(email string) bool {
	if len(w.entries) == 0 {
		return false
	}
	email = strings.ToLower(strings.TrimSpace(email))
	_, domain, ok := splitEmail(email)
	if !ok {
		return false
	}
	for _, entry := range w.entries {
		switch {
		case entry == "*":
			return true
		case strings.HasPrefix(entry, "@") && domain == entry[1:]:
			return true
		case email == entry:
			return true
		}
	}
	return false
}
