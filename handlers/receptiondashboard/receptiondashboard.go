package receptiondashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	overview, err := actions.OrderOverview(r)
	if err != nil {
		return web.Fail(err)
	}

	latest, err := model.Query[models.Order]().With("customer").Latest("created_at").OrderByDesc("id").Limit(7).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for i := range latest {
		latest[i].HideAccountFrom(user)
	}

	return inertia.Render("Reception/Dashboard", inertia.Props{
		"stats": map[string]int64{
			"today":            overview.Today,
			"pending":          overview.Pending,
			"in_progress":      overview.InProgress,
			"external_waiting": overview.ExternalWaiting,
			"ready":            overview.Ready,
		},
		"latest": latest,
	})
}
