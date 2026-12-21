package platformprovider_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/UnlockedLabs/unlocked-contracts/permissions"
	"github.com/UnlockedLabs/unlocked-contracts/platformprovider"
)

const (
	systemAdmin = platformprovider.SystemAdmin
	anyUser     = platformprovider.AnyUser
	view        = permissions.View
	add         = permissions.Add
	edit        = permissions.Edit
	del         = permissions.Delete
)

func route(pattern string, access platformprovider.Access) platformprovider.Route {
	return platformprovider.Route{Pattern: pattern, Access: access}
}

func enrollmentRoute(pattern string, action permissions.Action) platformprovider.Route {
	return platformprovider.Route{Pattern: pattern, Access: platformprovider.Admin, Screen: permissions.LearningPlatforms, Action: action}
}

// TestRoutes pins every route, so a change in who may call one shows as a
// diff.
func TestRoutes(t *testing.T) {
	want := []platformprovider.Route{
		route("/api/platform-provider/", systemAdmin),
		route("GET /api/platform-provider/status", anyUser),
		route("GET /api/platform-provider/my-learning", anyUser),
		route("GET /api/platform-provider/providers/{id}/courses/{course}/launch", anyUser),
		route("GET /api/platform-provider/providers/{id}/courses/{course}/progress", anyUser),
		route("GET /api/platform-provider/saml/sso", anyUser),
		enrollmentRoute("GET /api/platform-provider/institution", view),
		enrollmentRoute("GET /api/platform-provider/providers/{id}/access", view),
		enrollmentRoute("POST /api/platform-provider/providers/{id}/access/enable", edit),
		enrollmentRoute("POST /api/platform-provider/providers/{id}/access/review", view),
		enrollmentRoute("PUT /api/platform-provider/providers/{id}/accounts/{account}/link", edit),
		enrollmentRoute("PUT /api/platform-provider/providers/{id}/accounts/{account}/not-resident", edit),
		enrollmentRoute("DELETE /api/platform-provider/providers/{id}/accounts/{account}/not-resident", edit),
		enrollmentRoute("POST /api/platform-provider/providers/{id}/courses", view),
		enrollmentRoute("PATCH /api/platform-provider/providers/{id}/courses/{course}/approval", edit),
		enrollmentRoute("POST /api/platform-provider/providers/{id}/courses/{course}/resume/{user}", edit),
		enrollmentRoute("POST /api/platform-provider/providers/{id}/enroll", add),
		enrollmentRoute("POST /api/platform-provider/providers/{id}/operations/{operation}/retry", edit),
		enrollmentRoute("POST /api/platform-provider/providers/{id}/operations/{operation}/dismiss", edit),
		enrollmentRoute("POST /api/platform-provider/providers/{id}/residents/{user}/end-access", del),
	}
	got := platformprovider.Routes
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
// pattern it can't parse or one that is registered twice, and checks each
// route's prefix, screen and action.
func TestRoutesParse(t *testing.T) {
	mux := http.NewServeMux()
	for _, r := range platformprovider.Routes {
		mux.HandleFunc(r.Pattern, func(http.ResponseWriter, *http.Request) {})
		path := r.Pattern
		if _, after, ok := strings.Cut(path, " "); ok {
			path = after
		}
		if !strings.HasPrefix(path, platformprovider.Prefix) {
			t.Errorf("%s: not under %s", r.Pattern, platformprovider.Prefix)
		}
		// Core panics at startup on a screen outside an admin route.
		if r.Screen != "" && !slices.Contains(permissions.All, r.Screen) {
			t.Errorf("%s: screen %q is not in permissions.All", r.Pattern, r.Screen)
		}
		if (r.Screen == "") != (r.Action == "") {
			t.Errorf("%s: screen %q and action %q must be set together", r.Pattern, r.Screen, r.Action)
		}
		if r.Screen != "" && r.Access != platformprovider.Admin {
			t.Errorf("%s: a screen works only on admin routes", r.Pattern)
		}
		if r.Access == platformprovider.Admin && r.Screen == "" {
			t.Errorf("%s: an admin route needs a screen", r.Pattern)
		}
	}
}
