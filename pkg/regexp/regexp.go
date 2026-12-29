package regexp

import "regexp"

var loginRe = regexp.MustCompile(`^[A-Za-z0-9]{8,}$`)

func ValidLogin(s string) bool {
	return loginRe.MatchString(s)
}

var (
	reUpper  = regexp.MustCompile(`[A-Z]`)
	reLower  = regexp.MustCompile(`[a-z]`)
	reDigit  = regexp.MustCompile(`[0-9]`)
	reSymbol = regexp.MustCompile(`[^A-Za-z0-9]`)
)

func ValidPassword(s string) bool {
	if len(s) < 8 || len(s) > 72 {
		return false
	}
	return reUpper.MatchString(s) &&
		reLower.MatchString(s) &&
		reDigit.MatchString(s) &&
		reSymbol.MatchString(s)
}
