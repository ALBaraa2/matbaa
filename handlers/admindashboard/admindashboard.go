package admindashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	overview, err := actions.OrderOverview(r)
	if err != nil {
		return web.Fail(err)
	}

	performance, err := actions.OrderPerformance(r, actions.Period{})
	if err != nil {
		return web.Fail(err)
	}

	activity, err := model.Query[models.OrderEvent]().With("user", "order").Latest("at").OrderByDesc("id").Limit(6).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	latest, err := model.Query[models.Order]().With("customer").Latest("created_at").OrderByDesc("id").Limit(6).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Dashboard", inertia.Props{
		"overview":    overview,
		"performance": performance,
		"activity":    activity,
		"latest":      latest,
	})
}
