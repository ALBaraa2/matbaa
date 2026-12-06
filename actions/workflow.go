package actions

import (
	"context"
	"fmt"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// StepError is a workflow step the order's current stage doesn't allow, such as
// starting an order another operator already took. Its message is shown to the user...
type StepError struct {
	Message string
}

func (e *StepError) Error() string { return e.Message }

func refuse(message string) error { return &StepError{Message: message} }

func StartPrinting(ctx context.Context, operator *models.User, orderID int64) (models.Order, error) {
	return step(ctx, orderID, func(ctx context.Context, order *models.Order) error {
		if order.Status != models.Pending || order.PrintLocation != models.Internal {
			return refuse("استلم موظف آخر هذا الطلب بالفعل")
		}

		now := date.Now(ctx)
		if err := model.Update(ctx, order, db.Values{
			"status": models.InProgress, "operator_id": operator.ID, "started_at": now,
		}); err != nil {
			return err
		}

		return recordEventAt(ctx, order, operator, models.Started, now, nil)
	})
}

func CompletePrinting(ctx context.Context, operator *models.User, orderID int64) (models.Order, error) {
	return step(ctx, orderID, func(ctx context.Context, order *models.Order) error {
		if order.Status != models.InProgress || order.OperatorID == nil || *order.OperatorID != operator.ID {
			return refuse("يمكن للموظف الذي استلم الطلب فقط إنهاء تنفيذه")
		}

		now := date.Now(ctx)
		if err := model.Update(ctx, order, db.Values{"status": models.Ready, "completed_at": now}); err != nil {
			return err
		}

		return recordEventAt(ctx, order, operator, models.Completed, now, nil)
	})
}

func ReceiveForDelivery(ctx context.Context, clerk *models.User, orderID int64) (models.Order, error) {
	return step(ctx, orderID, func(ctx context.Context, order *models.Order) error {
		if order.Status != models.Ready || order.PrintLocation != models.Internal || order.ReceivedForDeliveryBy != nil {
			return refuse("استلم موظف آخر هذه المطبوعات بالفعل")
		}

		now := date.Now(ctx)
		if err := model.Update(ctx, order, db.Values{
			"received_for_delivery_by": clerk.ID, "received_for_delivery_at": now,
		}); err != nil {
			return err
		}

		return recordEventAt(ctx, order, clerk, models.ReceivedForDelivery, now, nil)
	})
}

func RecordExternalArrival(ctx context.Context, clerk *models.User, orderID int64) (models.Order, error) {
	return step(ctx, orderID, func(ctx context.Context, order *models.Order) error {
		if order.Status != models.ExternalWaiting {
			return refuse("سُجّل وصول هذه المطبوعات بالفعل")
		}

		now := date.Now(ctx)
		if err := model.Update(ctx, order, db.Values{
			"status": models.ExternalArrived, "external_arrived_by": clerk.ID, "external_arrived_at": now,
		}); err != nil {
			return err
		}

		return recordEventAt(ctx, order, clerk, models.ArrivedExternally, now, nil)
	})
}

func ReceiveExternal(ctx context.Context, clerk *models.User, orderID int64) (models.Order, error) {
	return step(ctx, orderID, func(ctx context.Context, order *models.Order) error {
		if order.Status != models.ExternalArrived {
			return refuse("يجب تسجيل وصول المطبوعات أولاً")
		}

		now := date.Now(ctx)
		if err := model.Update(ctx, order, db.Values{
			"status": models.Ready, "received_for_delivery_by": clerk.ID, "received_for_delivery_at": now,
		}); err != nil {
			return err
		}
		if err := recordEventAt(ctx, order, clerk, models.ReceivedExternally, now, nil); err != nil {
			return err
		}

		return recordEventAt(ctx, order, clerk, models.ReadyExternally, now, nil)
	})
}

// Delivery records how the customer settled at the counter. A payment method goes
// with a paid order only; an order charged to the account has none...
type Delivery struct {
	AccountStatus models.AccountStatus
	PaymentMethod *models.PaymentMethod
}

func Deliver(ctx context.Context, clerk *models.User, orderID int64, delivery Delivery) (models.Order, error) {
	return step(ctx, orderID, func(ctx context.Context, order *models.Order) error {
		if order.Status != models.Ready || order.ReceivedForDeliveryBy == nil || *order.ReceivedForDeliveryBy != clerk.ID {
			return refuse("يجب أن يستلم موظف التسليم المطبوعات أولاً")
		}

		method := delivery.PaymentMethod
		if delivery.AccountStatus != models.Paid {
			method = nil
		}

		now := date.Now(ctx)
		if err := model.Update(ctx, order, db.Values{
			"status":         models.Delivered,
			"delivered_by":   clerk.ID,
			"delivered_at":   now,
			"account_status": delivery.AccountStatus,
			"payment_method": method,
		}); err != nil {
			return err
		}
		if err := recordEventAt(ctx, order, clerk, models.DeliveredToCustomer, now, nil); err != nil {
			return err
		}

		return recordEventAt(ctx, order, clerk, models.AccountRecorded, now, &models.EventDetails{
			AccountStatus: &delivery.AccountStatus,
			PaymentMethod: method,
		})
	})
}

// SettleAccount records that the customer paid for an order that was charged to
// their account at delivery...
func SettleAccount(ctx context.Context, user *models.User, orderID int64, method models.PaymentMethod) (models.Order, error) {
	return step(ctx, orderID, func(ctx context.Context, order *models.Order) error {
		if !IsAwaitingSettlement(order) {
			return refuse("لا يوجد حساب مرحّل بانتظار التسوية لهذا الطلب")
		}

		now := date.Now(ctx)
		if err := model.Update(ctx, order, db.Values{
			"settled_at": now, "settled_by": user.ID, "settlement_method": method,
		}); err != nil {
			return err
		}

		return recordEventAt(ctx, order, user, models.AccountSettled, now, &models.EventDetails{PaymentMethod: &method})
	})
}

func IsAwaitingSettlement(order *models.Order) bool {
	return order.Status == models.Delivered &&
		order.AccountStatus != nil && *order.AccountStatus == models.OnAccount &&
		order.SettledAt == nil
}

// Reception may cancel an order nobody has started; once work has begun only an admin may...
func CancelOrder(ctx context.Context, user *models.User, orderID int64) (models.Order, error) {
	return step(ctx, orderID, func(ctx context.Context, order *models.Order) error {
		if !CanCancel(user, order) {
			return refuse("لا يمكن إلغاء الطلب في هذه المرحلة")
		}

		now := date.Now(ctx)
		if err := model.Update(ctx, order, db.Values{
			"status": models.Cancelled, "cancelled_by": user.ID, "cancelled_at": now,
		}); err != nil {
			return err
		}

		return recordEventAt(ctx, order, user, models.CancelledByStaff, now, nil)
	})
}

func CanCancel(user *models.User, order *models.Order) bool {
	notStarted := []models.OrderStatus{models.Pending, models.ExternalWaiting}
	underway := []models.OrderStatus{models.InProgress, models.ExternalArrived}

	switch user.Role {
	case models.Admin:
		return slices.Contains(notStarted, order.Status) || slices.Contains(underway, order.Status)
	case models.Receptionist:
		return slices.Contains(notStarted, order.Status)
	default:
		return false
	}
}

// step loads the order with its row locked for the rest of the transaction, so a
// second employee acting on the same order waits, then sees the first one's change...
func step(ctx context.Context, orderID int64, apply func(ctx context.Context, order *models.Order) error) (models.Order, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Order, error) {
		order, err := model.Query[models.Order]().WhereEq("id", orderID).LockForUpdate().First(ctx)
		if err != nil {
			return order, fmt.Errorf("lock order %d: %w", orderID, err)
		}

		return order, apply(ctx, &order)
	})
}

func recordEventAt(ctx context.Context, order *models.Order, user *models.User, kind models.EventType, at time.Time, details *models.EventDetails) error {
	event := models.OrderEvent{OrderID: order.ID, Type: kind, UserID: user.ID, At: at}
	if details != nil {
		event.Details = new(db.NewJSON(*details))
	}
	if err := model.Create(ctx, &event); err != nil {
		return fmt.Errorf("record %s event: %w", kind, err)
	}

	return nil
}
