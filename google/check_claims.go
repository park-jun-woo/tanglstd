//ff:func feature=google type=util control=sequence
//ff:what checkClaims — aud=클라이언트 ID, iss=accounts.google.com, 만료 전, email_verified="true", sub·email 있음을 검사하고 신원을 만든다
package google

import (
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// checkClaims validates tokeninfo claims against clientID (empty: reject
// everything, fail closed): aud equals clientID, iss is accounts.google.com
// with or without https://, exp (Unix seconds) is in the future,
// email_verified is exactly "true", sub is non-blank and email has a local
// part and a domain, both at most 255 bytes. It returns sub, the lower-cased
// email and display-name (name trimmed, or the email's local part, cut to 100
// runes).
func checkClaims(info map[string]any, clientID string) (map[string]any, error) {
	if clientID == "" {
		return nil, errors.New("google: client id is not configured")
	}
	if claim(info, "aud") != clientID {
		return nil, errors.New("google: audience mismatch")
	}
	if iss := claim(info, "iss"); iss != "accounts.google.com" && iss != "https://accounts.google.com" {
		return nil, errors.New("google: unexpected issuer")
	}
	exp, err := strconv.ParseInt(strings.TrimSpace(claim(info, "exp")), 10, 64)
	if err != nil {
		return nil, errors.New("google: invalid exp")
	}
	if time.Now().Unix() >= exp {
		return nil, errors.New("google: token expired")
	}
	if claim(info, "email-verified") != "true" {
		return nil, errors.New("google: email not verified")
	}
	sub := strings.TrimSpace(claim(info, "sub"))
	email := strings.ToLower(strings.TrimSpace(claim(info, "email")))
	at := strings.LastIndex(email, "@")
	if sub == "" || at <= 0 || at == len(email)-1 || len(email) > 255 || len(sub) > 255 {
		return nil, errors.New("google: missing subject or email")
	}
	name := strings.TrimSpace(claim(info, "name"))
	if name == "" {
		name = email[:at]
	}
	if utf8.RuneCountInString(name) > 100 {
		name = string([]rune(name)[:100])
	}
	return map[string]any{"sub": sub, "email": email, "display-name": name}, nil
}
