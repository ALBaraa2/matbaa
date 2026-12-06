package orderdeliveries

import (
	"context"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/orderflow"
	"app/models"
)

type ConfirmDelivery struct {
	AccountStatus models.AccountStatus  `json:"account_status"`
	PaymentMethod *models.PaymentMethod `json:"payment_method"`
}

func (f *ConfirmDelivery) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.AccountStatus,
			rule.Required.Message("حدد وضع الحساب"),
			rule.In(models.Paid, models.OnAccount).Message("حدد وضع الحساب"),
		),
		rule.Field(&f.PaymentMethod,
			rule.When(f.AccountStatus == models.Paid, rule.Required.Message("اختر طريقة الدفع")),
			rule.In(models.Bank, models.PalPay, models.Jawwal, models.Cash).Message("اختر طريقة الدفع"),
		),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ConfirmDelivery]()
	if err != nil {
		return web.Fail(err)
	}

	deliver := func(ctx context.Context, clerk *models.User, orderID int64) (models.Order, error) {
		return actions.Deliver(ctx, clerk, orderID, actions.Delivery{
			AccountStatus: form.AccountStatus,
			PaymentMethod: form.PaymentMethod,
		})
	}

	return orderflow.Run(r, deliver, func(order models.Order) string {
		return "تم تسليم الطلب " + order.Number
	})
}
