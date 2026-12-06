package middleware

import (
	"net/http"
	"slices"

	"go.laravel.com/web"

	"app/models"
)

// Role lets through only users with one of the given roles. Others browsing to a page
// are sent to their own dashboard, and other requests are refused...
type Role struct {
	Roles []models.Role
}

func Only(roles ...models.Role) Role {
	return Role{Roles: roles}
}

func (m Role) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user != nil && slices.Contains(m.Roles, user.Role) {
		return next(r)
	}

	if user != nil && r.Method == http.MethodGet {
		return web.RedirectRoute(user.Role.Home())
	}

	return web.Abort(http.StatusForbidden)
}
