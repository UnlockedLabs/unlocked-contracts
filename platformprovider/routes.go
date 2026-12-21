// Package platformprovider is who core lets reach each route of the
// unlocked-platform-provider service (Learning Platforms) before the service
// checks again.
package platformprovider

import "github.com/UnlockedLabs/unlocked-contracts/permissions"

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
	// Screen and Action, when set, are what the caller's groups must allow.
	// They're set only on admin routes.
	Screen permissions.Screen
	Action permissions.Action
}

func route(pattern string, access Access) Route {
	return Route{Pattern: pattern, Access: access}
}

// enrollmentRoute is an admin route of Resident Enrollment, a Learning
// Platforms page.
func enrollmentRoute(pattern string, action permissions.Action) Route {
	return Route{Pattern: pattern, Access: Admin, Screen: permissions.LearningPlatforms, Action: action}
}

// Routes is every route core forwards to the service. The first, Prefix
// itself, sends anything not listed to system admins only, so a route added
// to the service is closed until it's listed here. Residents reach only their
// own pages, and admins only Resident Enrollment's, as their groups allow on
// the Learning Platforms screen. Listing courses and building the review
// change nothing, so they need only View; ending a resident's access ends
// all their courses on the platform, so it needs Delete.
var Routes = []Route{
	route(Prefix, SystemAdmin),

	route("GET "+Prefix+"status", AnyUser),
	route("GET "+Prefix+"my-learning", AnyUser),
	route("GET "+Prefix+"providers/{id}/courses/{course}/launch", AnyUser),
	route("GET "+Prefix+"providers/{id}/courses/{course}/progress", AnyUser),
	route("GET "+Prefix+"saml/sso", AnyUser),

	enrollmentRoute("GET "+Prefix+"institution", permissions.View),
	enrollmentRoute("GET "+Prefix+"providers/{id}/access", permissions.View),
	enrollmentRoute("POST "+Prefix+"providers/{id}/access/enable", permissions.Edit),
	enrollmentRoute("POST "+Prefix+"providers/{id}/access/review", permissions.View),
	enrollmentRoute("PUT "+Prefix+"providers/{id}/accounts/{account}/link", permissions.Edit),
	enrollmentRoute("PUT "+Prefix+"providers/{id}/accounts/{account}/not-resident", permissions.Edit),
	enrollmentRoute("DELETE "+Prefix+"providers/{id}/accounts/{account}/not-resident", permissions.Edit),
	enrollmentRoute("POST "+Prefix+"providers/{id}/courses", permissions.View),
	enrollmentRoute("PATCH "+Prefix+"providers/{id}/courses/{course}/approval", permissions.Edit),
	enrollmentRoute("POST "+Prefix+"providers/{id}/courses/{course}/resume/{user}", permissions.Edit),
	enrollmentRoute("POST "+Prefix+"providers/{id}/enroll", permissions.Add),
	enrollmentRoute("POST "+Prefix+"providers/{id}/operations/{operation}/retry", permissions.Edit),
	enrollmentRoute("POST "+Prefix+"providers/{id}/operations/{operation}/dismiss", permissions.Edit),
	enrollmentRoute("POST "+Prefix+"providers/{id}/residents/{user}/end-access", permissions.Delete),
}
