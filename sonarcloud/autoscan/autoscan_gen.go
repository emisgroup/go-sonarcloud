package autoscan

// AUTOMATICALLY GENERATED, DO NOT EDIT BY HAND!

// ActivationRequest Enable or disable Automatic Analysis for a project, or set the default of an organization. Exactly one of 'projectKey' or 'organizationKey' must be provided.<br/>With 'projectKey': requires 'Administer' permission on the project or on its organization. Enabling checks the repository and may start an analysis of the main branch, also when Automatic Analysis is already enabled. With 'organizationKey': only for organizations on the Enterprise plan, requires 'Administer' permission on the organization. Sets whether Automatic Analysis is enabled automatically for the projects of the organization that have no setting of their own yet.
type ActivationRequest struct {
	Enable          string `form:"enable,omitempty"`          // Whether to enable or disable Automatic Analysis
	OrganizationKey string `form:"organizationKey,omitempty"` // Key of the organization. Cannot be used together with 'projectKey'.
	ProjectKey      string `form:"projectKey,omitempty"`      // Key of the project. Cannot be used together with 'organizationKey'.
}
