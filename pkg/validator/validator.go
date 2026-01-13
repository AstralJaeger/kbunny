package validator

import (
	"fmt"
	"regexp"
)

var (
	slugRegex    = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,30}[a-z0-9]$`)
	dns1123Regex = regexp.MustCompile(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`)
)

func ValidateSlug(s string) error {
	if !slugRegex.MatchString(s) {
		return fmt.Errorf("invalid slug %q: must match ^[a-z0-9][a-z0-9-]{1,30}[a-z0-9]$", s)
	}
	return nil
}

func ValidateNamespace(ns string) error {
	if !dns1123Regex.MatchString(ns) {
		return fmt.Errorf("invalid namespace %q: must be a valid DNS-1123 label", ns)
	}
	return nil
}

func ValidateTier(t string) error {
	switch t {
	case "0", "1", "2":
		return nil
	default:
		return fmt.Errorf("invalid tier %q: must be 0, 1, or 2", t)
	}
}

func ValidateRequired(name, val string) error {
	if val == "" {
		return fmt.Errorf("%s is required", name)
	}
	return nil
}

func ValidateOneOf(name, val string, allowed []string) error {
	for _, a := range allowed {
		if val == a {
			return nil
		}
	}
	return fmt.Errorf("invalid %s %q: must be one of %v", name, val, allowed)
}
