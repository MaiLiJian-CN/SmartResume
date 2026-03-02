package services

import "regexp"

var emailRe = regexp.MustCompile(`^[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}$`)

func IsValidEmail(s string) bool {
	return emailRe.MatchString(s)
}
