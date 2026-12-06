package ordercancellations

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/orderflow"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	return orderflow.Run(r, actions.CancelOrder, func(order models.Order) string {
		return "تم إلغاء الطلب " + order.Number
	})
}
