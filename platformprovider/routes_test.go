package platformprovider_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/UnlockedLabs/unlocked-contracts/platformprovider"
)

const (
	systemAdmin = platformprovider.SystemAdmin
	admin       = platformprovider.Admin
	anyUser     = platformprovider.AnyUser
)

// TestRoutes pins every route, so a change in who may call one shows as a
// diff.
func TestRoutes(t *testing.T) {
	want := []platformprovider.Route{
		{"/api/platform-provider/", systemAdmin},
		{"GET /api/platform-provider/status", anyUser},
		{"GET /api/platform-provider/my-learning", anyUser},
		{"GET /api/platform-provider/providers/{id}/courses/{course}/launch", anyUser},
		{"GET /api/platform-provider/providers/{id}/courses/{course}/progress", anyUser},
		{"GET /api/platform-provider/saml/sso", anyUser},
		{"GET /api/platform-provider/institution", admin},
		{"GET /api/platform-provider/providers/{id}/access", admin},
		{"POST /api/platform-provider/providers/{id}/access/enable", admin},
		{"POST /api/platform-provider/providers/{id}/access/review", admin},
		{"PUT /api/platform-provider/providers/{id}/accounts/{account}/link", admin},
		{"PUT /api/platform-provider/providers/{id}/accounts/{account}/not-resident", admin},
		{"DELETE /api/platform-provider/providers/{id}/accounts/{account}/not-resident", admin},
		{"POST /api/platform-provider/providers/{id}/courses", admin},
		{"PATCH /api/platform-provider/providers/{id}/courses/{course}/approval", admin},
		{"POST /api/platform-provider/providers/{id}/courses/{course}/resume/{user}", admin},
		{"POST /api/platform-provider/providers/{id}/enroll", admin},
		{"POST /api/platform-provider/providers/{id}/operations/{operation}/retry", admin},
		{"POST /api/platform-provider/providers/{id}/operations/{operation}/dismiss", admin},
		{"POST /api/platform-provider/providers/{id}/residents/{user}/end-access", admin},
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
// pattern it can't parse or one that is registered twice.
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
	}
}
