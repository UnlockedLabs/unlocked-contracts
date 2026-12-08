package providerplatforms

import (
	"github.com/UnlockedLabs/unlocked-contracts/features"
	"github.com/UnlockedLabs/unlocked-contracts/permissions"
)

// Access is who may call a route.
type Access string

const (
	// Admin is any admin: facility, department or system.
	Admin Access = "admin"
	// AnyUser is any logged-in user.
	AnyUser Access = "any_user"
)

// Route is one HTTP route Provider Platforms serves under core's /api.
type Route struct {
	// Pattern is a Go 1.22 mux pattern, such as "GET /api/courses/{id}".
	Pattern string
	Access  Access
	// UserParam names the path value that holds the user the route is about,
	// or is empty. Only a caller who may see that user (an admin, and with
	// AnyUser the user themself) may call the route.
	UserParam string
	// Feature must be enabled at the caller's facility.
	Feature features.Access
	// Screen and Action, when set, are what the caller's groups must allow.
	Screen permissions.Screen
	Action permissions.Action
}

func route(pattern string, access Access, userParam string) Route {
	return Route{Pattern: pattern, Access: access, UserParam: userParam, Feature: features.ProviderPlatforms}
}

// platformRoute is an admin route of the Learning Platforms screen.
func platformRoute(pattern, userParam string, action permissions.Action) Route {
	r := route(pattern, Admin, userParam)
	r.Screen, r.Action = permissions.LearningPlatforms, action
	return r
}

// Routes is every route core had for Provider Platforms (EN-193). Core's proxy
// enforces Access, UserParam, Feature and Screen before it forwards a request
// to the service. The OAuth callback needs only View: it finishes a sign-in
// that a create or refresh started.
var Routes = []Route{
	platformRoute("GET /api/provider-platforms", "", permissions.View),
	platformRoute("GET /api/provider-platforms/{id}", "", permissions.View),
	platformRoute("POST /api/provider-platforms", "", permissions.Add),
	platformRoute("GET /api/provider-platforms/callback", "", permissions.View),
	platformRoute("GET /api/provider-platforms/{id}/refresh", "", permissions.Edit),
	platformRoute("PATCH /api/provider-platforms/{id}", "", permissions.Edit),
	platformRoute("DELETE /api/provider-platforms/{id}", "", permissions.Delete),
	platformRoute("POST /api/provider-platforms/{id}/map-user/{user_id}", "user_id", permissions.Add),
	platformRoute("POST /api/provider-platforms/{id}/users/import", "", permissions.Add),
	platformRoute("POST /api/provider-platforms/{id}/create-user/{user_id}", "user_id", permissions.Add),
	platformRoute("GET /api/users/{id}/logins", "id", permissions.View),
	platformRoute("POST /api/users/{id}/logins", "id", permissions.Add),
	platformRoute("POST /api/provider-platforms/{id}/user-accounts/{user_id}", "user_id", permissions.Add),
	platformRoute("DELETE /api/users/{userId}/logins/{providerId}", "userId", permissions.Delete),
	platformRoute("GET /api/provider-platforms/{id}/mapped-users", "", permissions.View),
	platformRoute("GET /api/actions/provider-platforms/{id}/get-users", "", permissions.View),
	platformRoute("POST /api/actions/provider-platforms/{id}/import-users", "", permissions.Add),
	platformRoute("GET /api/actions/provider-platforms/{id}/match-users", "", permissions.View),
	platformRoute("POST /api/actions/provider-platforms/{id}/apply-matches", "", permissions.Add),
	platformRoute("GET /api/oidc/clients", "", permissions.View),
	platformRoute("POST /api/oidc/clients", "", permissions.Add),
	platformRoute("GET /api/oidc/clients/{id}", "", permissions.View),
	platformRoute("POST /api/oidc/clients/{id}/recreate", "", permissions.Edit),
	route("GET /api/courses", Admin, ""),
	route("GET /api/courses/{id}", AnyUser, ""),
	route("GET /api/courses/{id}/activity", Admin, ""),
	route("GET /api/users/{id}/outcomes", AnyUser, "id"),
	route("GET /api/users/{id}/daily-activity", AnyUser, "id"),
	route("GET /api/users/{id}/catalog", AnyUser, "id"),
	route("GET /api/users/{id}/courses", AnyUser, "id"),
}
