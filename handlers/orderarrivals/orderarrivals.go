package orderarrivals

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/orderflow"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	return orderflow.Run(r, actions.RecordExternalArrival, func(order models.Order) string {
		return "تم تسجيل وصول مطبوعات الطلب " + order.Number
	})
}
