package ordercompletions

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/orderflow"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	return orderflow.Run(r, actions.CompletePrinting, func(order models.Order) string {
		return "انتهى تنفيذ الطلب " + order.Number + " وانتقل إلى قسم التسليم"
	})
}
