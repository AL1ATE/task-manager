package entity

import "time"

// одноразовый код авторизации (короткоживущий)
type AuthCode struct {
	Code        string
	UserID      string
	ClientID    string
	RedirectURI string
	ExpiresAt   time.Time
	Used        bool

	CodeChallenge       string
	CodeChallengeMethod string
}

func (ac *AuthCode) IsExpired() bool {
	return time.Now().After(ac.ExpiresAt)
}

func (ac *AuthCode) ValidateRedirectURI(uri string) bool {
	return ac.RedirectURI == uri
}
