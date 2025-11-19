package domain

type ProviderTokens struct {
	AccessToken  string
	RefreshToken string
	ExpiresAt    int64
}
