package orderstarts

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/orderflow"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	return orderflow.Run(r, actions.StartPrinting, func(order models.Order) string {
		return "تم استلام الطلب " + order.Number + " وبدء تنفيذه"
	})
}
