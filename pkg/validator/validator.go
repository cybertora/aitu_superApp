// Package validator provides a singleton *validator.Validate enriched with
// AITU-specific rules (e.g. @astanait.edu.kz email domain check).
package validator

import (
	"os"
	"regexp"
	"strings"
	"sync"

	v10 "github.com/go-playground/validator/v10"
)

var (
	once     sync.Once
	instance *v10.Validate
	emailRE  = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@astanait\.edu\.kz$`)
	pwdRE    = regexp.MustCompile(`^.{8,}$`)
	upperRE  = regexp.MustCompile(`[A-Z]`)
	lowerRE  = regexp.MustCompile(`[a-z]`)
	digitRE  = regexp.MustCompile(`[0-9]`)
)

// Get returns the configured validator instance (thread-safe lazy init).
func Get() *v10.Validate {
	once.Do(func() {
		instance = v10.New(v10.WithRequiredStructEnabled())
		_ = instance.RegisterValidation("aitu_email", aituEmail)
		_ = instance.RegisterValidation("strong_password", strongPassword)
	})
	return instance
}

func aituEmail(fl v10.FieldLevel) bool {
	email := strings.TrimSpace(fl.Field().String())
	domain := os.Getenv("ALLOWED_EMAIL_DOMAIN")
	if domain != "" && domain != "astanait.edu.kz" {
		// Allow overriding the domain in tests / staging via env.
		re := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@` + regexp.QuoteMeta(domain) + `$`)
		return re.MatchString(email)
	}
	return emailRE.MatchString(email)
}

func strongPassword(fl v10.FieldLevel) bool {
	p := fl.Field().String()
	return pwdRE.MatchString(p) && upperRE.MatchString(p) && lowerRE.MatchString(p) && digitRE.MatchString(p)
}
