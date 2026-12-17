// Package platformprovider is who core lets reach each route of the
// unlocked-platform-provider service (Learning Platforms) before the service
// checks again.
package platformprovider

// Prefix is the public path of the service under core's /api.
const Prefix = "/api/platform-provider/"

// Access is who may call a route.
type Access string

const (
	// SystemAdmin is a system admin only.
	SystemAdmin Access = "system_admin"
	// Admin is any admin: facility, department or system.
	Admin Access = "admin"
	// AnyUser is any logged-in user.
	AnyUser Access = "any_user"
)

// Route is one HTTP route core forwards to the service.
type Route struct {
	// Pattern is a Go 1.22 mux pattern, such as "GET /api/platform-provider/status".
	Pattern string
	Access  Access
}

// Routes is every route core forwards to the service. The first, Prefix
// itself, sends anything not listed to system admins only, so a route added
// to the service is closed until it's listed here. Residents reach only their
// own pages, and admins only Resident Enrollment's.
var Routes = []Route{
	{Prefix, SystemAdmin},

	{"GET " + Prefix + "status", AnyUser},
	{"GET " + Prefix + "my-learning", AnyUser},
	{"GET " + Prefix + "providers/{id}/courses/{course}/launch", AnyUser},
	{"GET " + Prefix + "providers/{id}/courses/{course}/progress", AnyUser},
	{"GET " + Prefix + "saml/sso", AnyUser},

	{"GET " + Prefix + "institution", Admin},
	{"GET " + Prefix + "providers/{id}/access", Admin},
	{"POST " + Prefix + "providers/{id}/access/enable", Admin},
	{"POST " + Prefix + "providers/{id}/access/review", Admin},
	{"PUT " + Prefix + "providers/{id}/accounts/{account}/link", Admin},
	{"PUT " + Prefix + "providers/{id}/accounts/{account}/not-resident", Admin},
	{"DELETE " + Prefix + "providers/{id}/accounts/{account}/not-resident", Admin},
	{"POST " + Prefix + "providers/{id}/courses", Admin},
	{"PATCH " + Prefix + "providers/{id}/courses/{course}/approval", Admin},
	{"POST " + Prefix + "providers/{id}/courses/{course}/resume/{user}", Admin},
	{"POST " + Prefix + "providers/{id}/enroll", Admin},
	{"POST " + Prefix + "providers/{id}/operations/{operation}/retry", Admin},
	{"POST " + Prefix + "providers/{id}/operations/{operation}/dismiss", Admin},
	{"POST " + Prefix + "providers/{id}/residents/{user}/end-access", Admin},
}
