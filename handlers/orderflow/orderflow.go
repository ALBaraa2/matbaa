package orderflow

import (
	"context"
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Step func(ctx context.Context, user *models.User, orderID int64) (models.Order, error)

// Run performs one workflow step on the route's order and answers the way every step
// does: back to the same page with a toast, or with an error toast when the order has
// already moved on, for example because a colleague acted first...
func Run(r *web.Request, step Step, success func(order models.Order) string) *web.Response {
	order, err := model.FromRoute[models.Order](r, "order")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewOrder(&order)); err != nil {
		return web.Fail(err)
	}

	updated, err := step(r, models.CurrentUser(r), order.ID)
	if refused, ok := errors.AsType[*actions.StepError](err); ok {
		inertia.Flash(r, "error", refused.Message)
		return web.Back()
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", success(updated))

	return web.Back()
}
