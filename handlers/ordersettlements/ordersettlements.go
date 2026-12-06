package ordersettlements

import (
	"context"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/orderflow"
	"app/models"
)

type Settlement struct {
	PaymentMethod models.PaymentMethod `json:"payment_method"`
}

func (f *Settlement) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PaymentMethod,
			rule.Required.Message("اختر طريقة الدفع"),
			rule.In(models.Bank, models.PalPay, models.Jawwal, models.Cash).Message("اختر طريقة الدفع"),
		),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Settlement]()
	if err != nil {
		return web.Fail(err)
	}

	settle := func(ctx context.Context, user *models.User, orderID int64) (models.Order, error) {
		return actions.SettleAccount(ctx, user, orderID, form.PaymentMethod)
	}

	return orderflow.Run(r, settle, func(order models.Order) string {
		return "تمت تسوية حساب الطلب " + order.Number
	})
}
