package feature_test

import (
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestReportsCoverTheChosenPeriod(t *testing.T) {
	client := tests.New(t)
	admin := staff(client, models.Admin)
	paid := models.Paid

	recent := client.Create(factories.Order, withStatus(models.Delivered), func(o *models.Order) { o.AccountStatus = &paid })
	client.Create(factories.Order.State(factories.External))
	old := client.Create(factories.Order)
	backdate(t, client, &old, db.Values{"created_at": time.Now().AddDate(0, 0, -60)})

	client.ActingAs(&admin).Get("/reports").
		AssertInertia("Reports/Index").
		AssertProp("totals.total", 2).
		AssertProp("totals.delivered", 1).
		AssertProp("totals.paid", 1).
		AssertProp("orders.total", 2)

	client.ActingAs(&admin).Get("/reports?print_location=internal").
		AssertProp("totals.total", 1).
		AssertProp("orders.data.0.number", recent.Number)

	from := time.Now().AddDate(0, 0, -90).Format("2006-01-02")
	client.ActingAs(&admin).Get("/reports?from="+from).
		AssertProp("filters.from", from).
		AssertProp("totals.total", 3)
}

func TestReportsDefaultToTheLastThirtyDays(t *testing.T) {
	client := tests.New(t)
	admin := staff(client, models.Admin)
	gaza, _ := time.LoadLocation("Asia/Gaza")
	today := time.Now().In(gaza)

	client.ActingAs(&admin).Get("/reports").
		AssertProp("filters.to", today.Format("2006-01-02")).
		AssertProp("filters.from", today.AddDate(0, 0, -30).Format("2006-01-02"))
}

func TestReportsExportToExcel(t *testing.T) {
	client := tests.New(t)
	admin := staff(client, models.Admin)
	cash := models.Cash
	paid := models.Paid
	order := client.Create(factories.Order, withStatus(models.Delivered), func(o *models.Order) {
		o.AccountStatus = &paid
		o.PaymentMethod = &cash
	})

	res := client.ActingAs(&admin).Get("/reports/export").AssertOK()
	if !strings.Contains(res.Header.Get("Content-Type"), "spreadsheetml") {
		t.Fatalf("content type = %q", res.Header.Get("Content-Type"))
	}

	book, err := excelize.OpenReader(strings.NewReader(res.Body))
	if err != nil {
		t.Fatal(err)
	}
	rows, err := book.GetRows("الطلبات")
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0][0] != "رقم الطلب" || rows[1][0] != order.Number {
		t.Fatalf("rows = %v", rows)
	}
	if rows[1][6] != "تم التسليم" || rows[1][7] != "تم الدفع" || rows[1][8] != "كاش (Cash)" {
		t.Fatalf("status columns = %v", rows[1][6:9])
	}
}

func TestOnlyAdminsSeeReports(t *testing.T) {
	client := tests.New(t)
	heba := staff(client, models.Delivery)

	client.ActingAs(&heba).Get("/reports").AssertRedirect("/delivery")
	client.ActingAs(&heba).Get("/reports/export").AssertRedirect("/delivery")
}
