package printingdashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	operator := models.CurrentUser(r)

	waiting, err := jobs().WhereEq("status", models.Pending).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	inProgress, err := jobs().With("operator").WhereEq("status", models.InProgress).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	mine, others := []models.Order{}, []models.Order{}
	for _, order := range inProgress {
		if order.OperatorID != nil && *order.OperatorID == operator.ID {
			mine = append(mine, order)
		} else {
			others = append(others, order)
		}
	}

	doneToday, err := model.Query[models.Order]().
		WhereEq("print_location", models.Internal).
		WhereGe("completed_at", actions.StartOfToday(r)).
		Latest("completed_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Printing/Dashboard", inertia.Props{
		"waiting":   waiting,
		"mine":      mine,
		"others":    others,
		"doneToday": doneToday,
	})
}

// jobs lists internal orders the way the printing staff work through them: urgent
// first, then oldest first...
func jobs() *model.Builder[models.Order] {
	return model.Query[models.Order]().
		With("customer", "attachment").
		WhereEq("print_location", models.Internal).
		OrderByRaw("priority = 'urgent' desc").
		OrderBy("created_at")
}
