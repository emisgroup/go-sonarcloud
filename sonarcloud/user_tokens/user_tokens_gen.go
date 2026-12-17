package user_tokens

// AUTOMATICALLY GENERATED, DO NOT EDIT BY HAND!

// GenerateRequest Generate a user access token. <br />Please keep your tokens secret. They enable to authenticate and analyze projects.<br />The endpoint generates a token for the logged in user.
type GenerateRequest struct {
	ExpirationDate string `form:"expirationDate,omitempty"` // Optional expiration date.
	Login          string `form:"login,omitempty"`          // Deprecated and ignored. Tokens are always generated for the authenticated user.
	Name           string `form:"name,omitempty"`           // Token name
}

// GenerateResponse is the response for GenerateRequest
type GenerateResponse struct {
	CreatedAt      string `json:"createdAt,omitempty"`
	ExpirationDate string `json:"expirationDate,omitempty"`
	Login          string `json:"login,omitempty"`
	Name           string `json:"name,omitempty"`
	Token          string `json:"token,omitempty"`
	Type           string `json:"type,omitempty"`
}

// RevokeRequest Revoke an access token of the authenticated user.
type RevokeRequest struct {
	Login string `form:"login,omitempty"` // Deprecated and ignored. Tokens are always revoked for the authenticated user.
	Name  string `form:"name,omitempty"`  // Token name
}

// SearchRequest List the access tokens of the authenticated user.<br>Field 'lastConnectionDate' is only updated every hour, so it may not be accurate, for instance when a user is using a token many times in less than one hour.
type SearchRequest struct {
	Login string `form:"login,omitempty"` // Deprecated and ignored. Tokens are always listed for the authenticated user.
	Type  string `form:"type,omitempty"`  // Filter tokens by type. If omitted, all tokens are returned.
}

// SearchResponse is the response for SearchRequest
type SearchResponse struct {
	Login      string `json:"login,omitempty"`
	UserTokens []struct {
		CreatedAt      string `json:"createdAt,omitempty"`
		Name           string `json:"name,omitempty"`
		Type           string `json:"type,omitempty"`
		ExpirationDate string `json:"expirationDate,omitempty"`
	} `json:"userTokens,omitempty"`
}
