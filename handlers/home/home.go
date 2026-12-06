package home

import (
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	return web.RedirectRoute(models.CurrentUser(r).Role.Home())
}
