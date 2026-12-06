package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func onAccountOrder(client *laraveltest.Client) models.Order {
	onAccount := models.OnAccount
	delivered := time.Now().Add(-48 * time.Hour)

	return client.Create(factories.Order, withStatus(models.Delivered), func(o *models.Order) {
		o.AccountStatus = &onAccount
		o.DeliveredAt = &delivered
	})
}

func TestDeliveryStaffSettleAnAccountOrder(t *testing.T) {
	client := tests.New(t)
	heba := staff(client, models.Delivery)
	order := onAccountOrder(client)

	client.ActingAs(&heba).Get("/orders/"+order.Number).AssertProp("canSettle", true)

	act(client, &heba, order, "settlement", url.Values{"payment_method": {"jawwal"}}).
		AssertFlash("toast", "تمت تسوية حساب الطلب "+order.Number).
		AssertProp("order.settlement_method", "jawwal").
		AssertProp("order.account_status", "on_account").
		AssertProp("canSettle", false)

	settled := reload(t, client, order)
	if settled.SettledAt == nil || *settled.SettledBy != heba.ID {
		t.Fatalf("settlement not recorded: %+v", settled)
	}
	last := settled.Events[len(settled.Events)-1]
	if last.Type != models.AccountSettled || *last.Details.V.PaymentMethod != models.Jawwal {
		t.Fatalf("last event = %+v", last)
	}
}

func TestAnAccountIsSettledOnlyOnce(t *testing.T) {
	client := tests.New(t)
	heba := staff(client, models.Delivery)
	admin := staff(client, models.Admin)
	order := onAccountOrder(client)

	act(client, &admin, order, "settlement", url.Values{"payment_method": {"cash"}}).AssertProp("order.settlement_method", "cash")
	act(client, &heba, order, "settlement", url.Values{"payment_method": {"bank"}}).
		AssertFlash("error", "لا يوجد حساب مرحّل بانتظار التسوية لهذا الطلب")

	if got := reload(t, client, order); *got.SettlementMethod != models.Cash {
		t.Fatalf("settlement changed to %s", *got.SettlementMethod)
	}
}

func TestOnlyUnpaidAccountOrdersCanBeSettled(t *testing.T) {
	client := tests.New(t)
	heba := staff(client, models.Delivery)
	paid := models.Paid
	paidOrder := client.Create(factories.Order, withStatus(models.Delivered), func(o *models.Order) { o.AccountStatus = &paid })
	ready := client.Create(factories.Order, withStatus(models.Ready))

	act(client, &heba, paidOrder, "settlement", url.Values{"payment_method": {"cash"}}).
		AssertFlash("error", "لا يوجد حساب مرحّل بانتظار التسوية لهذا الطلب")
	act(client, &heba, ready, "settlement", url.Values{"payment_method": {"cash"}}).
		AssertFlash("error", "لا يوجد حساب مرحّل بانتظار التسوية لهذا الطلب")
}

func TestASettlementNeedsAPaymentMethod(t *testing.T) {
	client := tests.New(t)
	heba := staff(client, models.Delivery)
	order := onAccountOrder(client)

	act(client, &heba, order, "settlement", nil).AssertRedirectBackWithErrors("payment_method")
	act(client, &heba, order, "settlement", url.Values{"payment_method": {"cheque"}}).AssertRedirectBackWithErrors("payment_method")
}

func TestReceptionAndPrintingCannotSettleOrSeeSettlements(t *testing.T) {
	client := tests.New(t)
	rana := staff(client, models.Receptionist)
	sami := staff(client, models.Operator)
	order := onAccountOrder(client)

	act(client, &rana, order, "settlement", url.Values{"payment_method": {"cash"}}).AssertForbidden()
	act(client, &sami, order, "settlement", url.Values{"payment_method": {"cash"}}).AssertForbidden()

	client.ActingAs(&rana).Get("/orders/"+order.Number).
		AssertProp("canSettle", false).
		AssertProp("order.settlement_method", nil)
}

func TestTheDeliveryDashboardListsAccountsAwaitingSettlement(t *testing.T) {
	client := tests.New(t)
	heba := staff(client, models.Delivery)
	waiting := onAccountOrder(client)
	settledOrder := onAccountOrder(client)
	act(client, &heba, settledOrder, "settlement", url.Values{"payment_method": {"cash"}})

	client.ActingAs(&heba).Get("/delivery").
		AssertProp("awaitingSettlement.0.number", waiting.Number).
		AssertPropMissing("awaitingSettlement.1").
		AssertProp("stats.on_account", 1)
}

func TestTheExcelExportShowsSettledAccounts(t *testing.T) {
	client := tests.New(t)
	admin := staff(client, models.Admin)
	order := onAccountOrder(client)
	act(client, &admin, order, "settlement", url.Values{"payment_method": {"palpay"}})

	res := client.ActingAs(&admin).Get("/reports/export").AssertOK()
	book, err := excelize.OpenReader(strings.NewReader(res.Body))
	if err != nil {
		t.Fatal(err)
	}
	rows, err := book.GetRows("الطلبات")
	if err != nil {
		t.Fatal(err)
	}
	if rows[1][7] != "مرحّل — تمت التسوية" || !strings.HasPrefix(rows[1][9], "بال بي (PalPay) · ") {
		t.Fatalf("account columns = %v", rows[1][7:10])
	}
}

func TestTheDeliveryDashboardShowsTheOldestFiftyUnsettledAccounts(t *testing.T) {
	client := tests.New(t)
	heba := staff(client, models.Delivery)
	oldest := onAccountOrder(client)
	backdate(t, client, &oldest, db.Values{"delivered_at": time.Now().AddDate(0, 0, -90)})
	for range 51 {
		onAccountOrder(client)
	}

	client.ActingAs(&heba).Get("/delivery").
		AssertProp("stats.on_account", 52).
		AssertProp("settlementListSize", 50).
		AssertProp("awaitingSettlement.0.number", oldest.Number).
		AssertPropMissing("awaitingSettlement.50")
}

func TestOrdersCanBeFilteredToUnsettledAccounts(t *testing.T) {
	client := tests.New(t)
	heba := staff(client, models.Delivery)
	waiting := onAccountOrder(client)
	settled := onAccountOrder(client)
	act(client, &heba, settled, "settlement", url.Values{"payment_method": {"cash"}})

	client.ActingAs(&heba).Get("/orders?account_status=unsettled").
		AssertProp("orders.total", 1).
		AssertProp("orders.data.0.number", waiting.Number)
	client.ActingAs(&heba).Get("/orders?account_status=on_account").AssertProp("orders.total", 2)
}
