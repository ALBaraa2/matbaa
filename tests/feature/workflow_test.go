package feature_test

import (
	"net/url"
	"slices"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func act(client *laraveltest.Client, user *models.User, order models.Order, step string, form url.Values) *webtest.Response {
	page := "/orders/" + order.Number
	return client.ActingAs(user).From(page).Post(page+"/"+step, form)
}

func reload(t *testing.T, client *laraveltest.Client, order models.Order) models.Order {
	t.Helper()
	fresh, err := model.Query[models.Order]().With("events").Find(client.Context(), order.ID)
	if err != nil {
		t.Fatal(err)
	}
	fresh.SortEvents()

	return fresh
}

func eventTypes(order models.Order) []models.EventType {
	types := make([]models.EventType, len(order.Events))
	for i, e := range order.Events {
		types[i] = e.Type
	}

	return types
}

func TestAnInternalOrderGoesFromPrintingToDelivery(t *testing.T) {
	client := tests.New(t)
	sami := staff(client, models.Operator)
	heba := staff(client, models.Delivery)
	order := client.Create(factories.Order)

	act(client, &sami, order, "start", nil).
		AssertRedirect("/orders/"+order.Number).
		AssertFlash("toast", "تم استلام الطلب "+order.Number+" وبدء تنفيذه").
		AssertProp("order.status", "in_progress")

	act(client, &sami, order, "completion", nil).AssertProp("order.status", "ready")
	act(client, &heba, order, "pickup", nil).AssertProp("order.received_for_delivery_by", float64(heba.ID))
	act(client, &heba, order, "delivery", url.Values{"account_status": {"paid"}, "payment_method": {"cash"}}).
		AssertFlash("toast", "تم تسليم الطلب "+order.Number).
		AssertProp("order.status", "delivered").
		AssertProp("order.account_status", "paid").
		AssertProp("order.payment_method", "cash")

	done := reload(t, client, order)
	if *done.OperatorID != sami.ID || *done.DeliveredBy != heba.ID || done.StartedAt == nil || done.CompletedAt == nil {
		t.Fatalf("stage columns not recorded: %+v", done)
	}
	want := []models.EventType{models.Started, models.Completed, models.ReceivedForDelivery, models.DeliveredToCustomer, models.AccountRecorded}
	if got := eventTypes(done); !slices.Equal(got, want) {
		t.Fatalf("events = %v, want %v", got, want)
	}
}

func TestAnExternalOrderIsTrackedByDelivery(t *testing.T) {
	client := tests.New(t)
	heba := staff(client, models.Delivery)
	order := client.Create(factories.Order.State(factories.External))

	act(client, &heba, order, "arrival", nil).AssertProp("order.status", "external_arrived")
	act(client, &heba, order, "arrival", nil).AssertFlash("error", "سُجّل وصول هذه المطبوعات بالفعل")
	act(client, &heba, order, "external-pickup", nil).AssertProp("order.status", "ready")
	act(client, &heba, order, "delivery", url.Values{"account_status": {"on_account"}, "payment_method": {"bank"}}).
		AssertProp("order.status", "delivered").
		AssertProp("order.account_status", "on_account").
		AssertProp("order.payment_method", nil)

	want := []models.EventType{models.ArrivedExternally, models.ReceivedExternally, models.ReadyExternally, models.DeliveredToCustomer, models.AccountRecorded}
	if got := eventTypes(reload(t, client, order)); !slices.Equal(got, want) {
		t.Fatalf("events = %v, want %v", got, want)
	}
}

func TestTwoOperatorsCannotTakeTheSameOrder(t *testing.T) {
	client := tests.New(t)
	sami := staff(client, models.Operator)
	khaled := staff(client, models.Operator)
	order := client.Create(factories.Order)

	act(client, &sami, order, "start", nil).AssertProp("order.status", "in_progress")
	act(client, &khaled, order, "start", nil).AssertFlash("error", "استلم موظف آخر هذا الطلب بالفعل")
	act(client, &khaled, order, "completion", nil).AssertFlash("error", "يمكن للموظف الذي استلم الطلب فقط إنهاء تنفيذه")

	if got := reload(t, client, order); *got.OperatorID != sami.ID || got.Status != models.InProgress {
		t.Fatalf("order changed hands: %+v", got)
	}
}

func TestOnlyTheClerkHoldingThePrintsCanDeliverThem(t *testing.T) {
	client := tests.New(t)
	heba := staff(client, models.Delivery)
	nada := staff(client, models.Delivery)
	order := client.Create(factories.Order, func(o *models.Order) { o.Status = models.Ready })

	act(client, &heba, order, "pickup", nil)
	act(client, &nada, order, "pickup", nil).AssertFlash("error", "استلم موظف آخر هذه المطبوعات بالفعل")
	act(client, &nada, order, "delivery", url.Values{"account_status": {"paid"}, "payment_method": {"cash"}}).
		AssertFlash("error", "يجب أن يستلم موظف التسليم المطبوعات أولاً")

	if got := reload(t, client, order); got.Status != models.Ready {
		t.Fatalf("status = %s", got.Status)
	}
}

func TestAPaidDeliveryNeedsAPaymentMethod(t *testing.T) {
	client := tests.New(t)
	heba := staff(client, models.Delivery)
	order := client.Create(factories.Order, func(o *models.Order) { o.Status = models.Ready })
	act(client, &heba, order, "pickup", nil)

	act(client, &heba, order, "delivery", url.Values{"account_status": {"paid"}}).
		AssertRedirectBackWithErrors("payment_method")
	act(client, &heba, order, "delivery", nil).AssertRedirectBackWithErrors("account_status")

	if got := reload(t, client, order); got.Status != models.Ready {
		t.Fatalf("status = %s", got.Status)
	}
}

func TestStepsCannotBeSkipped(t *testing.T) {
	client := tests.New(t)
	sami := staff(client, models.Operator)
	heba := staff(client, models.Delivery)
	order := client.Create(factories.Order)

	act(client, &sami, order, "completion", nil).AssertFlash("error", "يمكن للموظف الذي استلم الطلب فقط إنهاء تنفيذه")
	act(client, &heba, order, "pickup", nil).AssertFlash("error", "استلم موظف آخر هذه المطبوعات بالفعل")
	act(client, &heba, order, "external-pickup", nil).AssertFlash("error", "يجب تسجيل وصول المطبوعات أولاً")

	if got := reload(t, client, order); got.Status != models.Pending {
		t.Fatalf("status = %s", got.Status)
	}
}

func TestEachStepBelongsToItsRole(t *testing.T) {
	client := tests.New(t)
	rana := staff(client, models.Receptionist)
	sami := staff(client, models.Operator)
	heba := staff(client, models.Delivery)
	internal := client.Create(factories.Order)
	external := client.Create(factories.Order.State(factories.External))

	act(client, &heba, internal, "start", nil).AssertForbidden()
	act(client, &rana, internal, "start", nil).AssertForbidden()
	act(client, &sami, internal, "pickup", nil).AssertForbidden()
	act(client, &rana, internal, "delivery", url.Values{"account_status": {"on_account"}}).AssertForbidden()
	act(client, &sami, external, "start", nil).AssertNotFound()
	act(client, &sami, internal, "cancellation", nil).AssertForbidden()
}

func TestReceptionCancelsOnlyOrdersNobodyStarted(t *testing.T) {
	client := tests.New(t)
	rana := staff(client, models.Receptionist)
	waiting := client.Create(factories.Order)
	started := client.Create(factories.Order, func(o *models.Order) { o.Status = models.InProgress })

	act(client, &rana, waiting, "cancellation", nil).
		AssertFlash("toast", "تم إلغاء الطلب "+waiting.Number).
		AssertProp("order.status", "cancelled")
	act(client, &rana, started, "cancellation", nil).AssertFlash("error", "لا يمكن إلغاء الطلب في هذه المرحلة")

	if got := reload(t, client, started); got.Status != models.InProgress {
		t.Fatalf("status = %s", got.Status)
	}
}

func TestAdminsCanCancelUnderwayOrdersButNotFinishedOnes(t *testing.T) {
	client := tests.New(t)
	admin := staff(client, models.Admin)
	started := client.Create(factories.Order, func(o *models.Order) { o.Status = models.InProgress })
	delivered := client.Create(factories.Order, func(o *models.Order) { o.Status = models.Delivered })

	act(client, &admin, started, "cancellation", nil).AssertProp("order.status", "cancelled")
	act(client, &admin, delivered, "cancellation", nil).AssertFlash("error", "لا يمكن إلغاء الطلب في هذه المرحلة")
}

func TestTheDetailsPageSaysWhoMayCancel(t *testing.T) {
	client := tests.New(t)
	rana := staff(client, models.Receptionist)
	sami := staff(client, models.Operator)
	order := client.Create(factories.Order)

	client.ActingAs(&rana).Get("/orders/"+order.Number).AssertProp("canCancel", true)
	client.ActingAs(&sami).Get("/orders/"+order.Number).AssertProp("canCancel", false)
}
