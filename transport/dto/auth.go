package dto

type TokenRequest struct {
	GrantType   string `form:"grant_type"`
	Code        string `form:"code"`
	RedirectURI string `form:"redirect_uri"`
	ClientID    string `form:"client_id"`
}

type AuthTokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

type LoginTemplateData struct {
	ClientID      string
	RedirectURI   string
	State         string
	CodeChallenge string
	Error         string
}
