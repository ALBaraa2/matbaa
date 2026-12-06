package deliverydashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

const settlementListSize = 50

func Show(r *web.Request) *web.Response {
	clerk := models.CurrentUser(r)

	ready, err := model.Query[models.Order]().
		With("customer", "operator", "receiver").
		WhereEq("status", models.Ready).
		OrderByRaw("priority = 'urgent' desc").
		OrderBy("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	awaitingPickup, mine, others := []models.Order{}, []models.Order{}, []models.Order{}
	for _, order := range ready {
		switch {
		case order.ReceivedForDeliveryBy == nil:
			awaitingPickup = append(awaitingPickup, order)
		case *order.ReceivedForDeliveryBy == clerk.ID:
			mine = append(mine, order)
		default:
			others = append(others, order)
		}
	}

	external, err := model.Query[models.Order]().
		With("customer").
		WhereIn("status", []models.OrderStatus{models.ExternalWaiting, models.ExternalArrived}).
		OrderByRaw("priority = 'urgent' desc").
		OrderBy("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	completed, err := model.Query[models.Order]().
		With("customer", "deliverer").
		WhereEq("status", models.Delivered).
		Latest("delivered_at").
		Limit(20).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	// Unpaid accounts pile up over months, so the dashboard shows the oldest few and
	// links to the full list...
	awaitingSettlement, err := models.AwaitingSettlement(model.Query[models.Order]()).With("customer", "deliverer").OrderBy("delivered_at").Limit(settlementListSize).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	overview, err := actions.OrderOverview(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Delivery/Dashboard", inertia.Props{
		"awaitingPickup":     awaitingPickup,
		"external":           external,
		"mine":               mine,
		"others":             others,
		"completed":          completed,
		"awaitingSettlement": awaitingSettlement,
		"stats": map[string]int64{
			"delivered_today": overview.DeliveredToday,
			"on_account":      overview.OnAccount,
		},
		"settlementListSize": settlementListSize,
	})
}
