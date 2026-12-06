package externalpickups

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/orderflow"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	return orderflow.Run(r, actions.ReceiveExternal, func(order models.Order) string {
		return "تم استلام مطبوعات الطلب " + order.Number + " وأصبح جاهزاً للتسليم"
	})
}
