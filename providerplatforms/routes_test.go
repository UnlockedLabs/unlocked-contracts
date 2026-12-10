package providerplatforms_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/UnlockedLabs/unlocked-contracts/features"
	"github.com/UnlockedLabs/unlocked-contracts/permissions"
	"github.com/UnlockedLabs/unlocked-contracts/providerplatforms"
)

const (
	admin   = providerplatforms.Admin
	anyUser = providerplatforms.AnyUser
	view    = permissions.View
	add     = permissions.Add
	edit    = permissions.Edit
	del     = permissions.Delete
)

func route(pattern string, access providerplatforms.Access, userParam string) providerplatforms.Route {
	return providerplatforms.Route{Pattern: pattern, Access: access, UserParam: userParam, Feature: features.ProviderPlatforms}
}

func platformRoute(pattern, userParam string, action permissions.Action) providerplatforms.Route {
	r := route(pattern, admin, userParam)
	r.Screen, r.Action = permissions.LearningPlatforms, action
	return r
}

// TestRoutes pins every route core's module had, so a change shows as a diff.
func TestRoutes(t *testing.T) {
	want := []providerplatforms.Route{
		platformRoute("GET /api/provider-platforms", "", view),
		platformRoute("GET /api/provider-platforms/{id}", "", view),
		platformRoute("POST /api/provider-platforms", "", add),
		platformRoute("GET /api/provider-platforms/callback", "", view),
		platformRoute("GET /api/provider-platforms/{id}/refresh", "", edit),
		platformRoute("PATCH /api/provider-platforms/{id}", "", edit),
		platformRoute("DELETE /api/provider-platforms/{id}", "", del),
		platformRoute("POST /api/provider-platforms/{id}/map-user/{user_id}", "user_id", add),
		platformRoute("POST /api/provider-platforms/{id}/users/import", "", add),
		platformRoute("POST /api/provider-platforms/{id}/create-user/{user_id}", "user_id", add),
		platformRoute("GET /api/users/{id}/logins", "id", view),
		platformRoute("POST /api/users/{id}/logins", "id", add),
		platformRoute("POST /api/provider-platforms/{id}/user-accounts/{user_id}", "user_id", add),
		platformRoute("DELETE /api/users/{userId}/logins/{providerId}", "userId", del),
		platformRoute("GET /api/provider-platforms/{id}/mapped-users", "", view),
		platformRoute("GET /api/actions/provider-platforms/{id}/get-users", "", view),
		platformRoute("POST /api/actions/provider-platforms/{id}/import-users", "", add),
		platformRoute("GET /api/actions/provider-platforms/{id}/match-users", "", view),
		platformRoute("POST /api/actions/provider-platforms/{id}/apply-matches", "", add),
		platformRoute("GET /api/oidc/clients", "", view),
		platformRoute("POST /api/oidc/clients", "", add),
		platformRoute("GET /api/oidc/clients/{id}", "", view),
		platformRoute("POST /api/oidc/clients/{id}/recreate", "", edit),
		route("GET /api/courses", admin, ""),
		route("GET /api/courses/{id}", anyUser, ""),
		route("GET /api/courses/{id}/activity", admin, ""),
		route("GET /api/users/{id}/outcomes", anyUser, "id"),
		route("GET /api/users/{id}/daily-activity", anyUser, "id"),
		route("GET /api/users/{id}/catalog", anyUser, "id"),
		route("GET /api/users/{id}/courses", anyUser, "id"),
	}
	got := providerplatforms.Routes
	if len(got) != len(want) {
		t.Fatalf("%d routes, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("route %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

// TestRoutesParse registers every pattern on one mux, which panics on a
// pattern it can't parse or one that is registered twice.
func TestRoutesParse(t *testing.T) {
	mux := http.NewServeMux()
	for _, r := range providerplatforms.Routes {
		mux.HandleFunc(r.Pattern, func(http.ResponseWriter, *http.Request) {})
		if r.UserParam != "" && !strings.Contains(r.Pattern, "{"+r.UserParam+"}") {
			t.Errorf("%s: user param %q is not in the pattern", r.Pattern, r.UserParam)
		}
		if r.Screen != "" && !slices.Contains(permissions.All, r.Screen) {
			t.Errorf("%s: screen %q is not in permissions.All", r.Pattern, r.Screen)
		}
		if (r.Screen == "") != (r.Action == "") {
			t.Errorf("%s: screen %q and action %q must be set together", r.Pattern, r.Screen, r.Action)
		}
	}
}
