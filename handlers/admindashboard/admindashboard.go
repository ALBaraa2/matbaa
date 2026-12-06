package admindashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

const performanceDays = 30

func Show(r *web.Request) *web.Response {
	overview, err := actions.OrderOverview(r)
	if err != nil {
		return web.Fail(err)
	}

	// Recent work says more about the shop today than all of history, and keeps the
	// dashboard as fast in year five as in week one...
	since := actions.StartOfToday(r).AddDate(0, 0, -performanceDays)
	performance, err := actions.OrderPerformance(r, actions.Period{From: &since})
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
		"overview":        overview,
		"performance":     performance,
		"performanceDays": performanceDays,
		"activity":        activity,
		"latest":          latest,
	})
}
