package domain

type ProviderRequest struct {
	Provider    string `json:"provider"` // "youtube", "twitch", etc.
	SearchQuery string `json:"searchQuery"`
	ChannelID   string `json:"channelId,omitempty"`
	MaxResults  int    `json:"maxResults,omitempty"`
	Features    []string
	UserID      string
}
