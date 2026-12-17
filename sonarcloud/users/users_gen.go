package users

import paging "github.com/emisgroup/go-sonarcloud/sonarcloud/paging"

// AUTOMATICALLY GENERATED, DO NOT EDIT BY HAND!

// GroupsRequest Lists the groups a user belongs to. <br/>Requires the permission 'Administer' on the organization.
type GroupsRequest struct {
	Login        string `form:"login,omitempty"`        // A user login
	Organization string `form:"organization,omitempty"` // Organization key
	Q            string `form:"q,omitempty"`            // Limit search to group names that contain the supplied string.
	Selected     string `form:"selected,omitempty"`     // Depending on the value, show only selected items (selected=selected), deselected items (selected=deselected), or all items with their selection status (selected=all).
}

// GroupsResponse is the response for GroupsRequest
type GroupsResponse struct {
	Groups []struct {
		Default     bool    `json:"default,omitempty"`
		Description string  `json:"description,omitempty"`
		Id          float64 `json:"id,omitempty"`
		Name        string  `json:"name,omitempty"`
		Selected    bool    `json:"selected,omitempty"`
	} `json:"groups,omitempty"`
	Paging paging.Paging `json:"paging,omitempty"`
}

// GetPaging extracts the paging from GroupsResponse
func (r *GroupsResponse) GetPaging() *paging.Paging {
	return &r.Paging
}

// GroupsResponseAll is the collection for GroupsRequest
type GroupsResponseAll struct {
	Groups []struct {
		Default     bool    `json:"default,omitempty"`
		Description string  `json:"description,omitempty"`
		Id          float64 `json:"id,omitempty"`
		Name        string  `json:"name,omitempty"`
		Selected    bool    `json:"selected,omitempty"`
	} `json:"groups,omitempty"`
}
