package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func staff(client *laraveltest.Client, role models.Role) models.User {
	return client.Create(factories.User, func(u *models.User) { u.Role = role })
}

func newOrderForm(overrides map[string]string) url.Values {
	form := url.Values{
		"phone":          {"0591234567"},
		"customer_name":  {"مدرسة النور الخاصة"},
		"description":    {"أوراق امتحانات"},
		"print_location": {"internal"},
		"priority":       {"normal"},
		"print_type":     {"bw"},
		"paper_type":     {"A4 عادي 80 غم"},
		"pages":          {"6"},
		"copies":         {"320"},
	}
	for key, value := range overrides {
		form.Set(key, value)
	}

	return form
}

func orderNumber(n int) string {
	gaza, _ := time.LoadLocation("Asia/Gaza")
	return fmt.Sprintf("PR-%d-%05d", time.Now().In(gaza).Year(), n)
}

func findOrder(t *testing.T, client *laraveltest.Client, number string) models.Order {
	t.Helper()
	order, err := model.Query[models.Order]().WhereEq("number", number).First(client.Context())
	if err != nil {
		t.Fatalf("order %s: %v", number, err)
	}

	return order
}

func TestReceptionCreatesAnInternalOrder(t *testing.T) {
	client := tests.New(t)
	rana := staff(client, models.Receptionist)
	number := orderNumber(1)

	client.ActingAs(&rana).Post("/orders", newOrderForm(nil)).
		AssertRedirect("/orders/"+number).
		AssertInertia("Orders/Show").
		AssertFlash("toast", "تم إنشاء الطلب "+number+" وإرساله إلى قسم التنفيذ").
		AssertProp("order.status", "pending").
		AssertProp("order.customer.name", "مدرسة النور الخاصة").
		AssertProp("order.events.0.type", "created")

	client.AssertDatabaseHas("customers", db.Values{"phone": "0591234567"})
	client.AssertDatabaseHas("orders", db.Values{"number": number, "created_by": rana.ID, "pages": 6, "copies": 320})
}

func TestExternalOrdersGoStraightToDelivery(t *testing.T) {
	client := tests.New(t)
	rana := staff(client, models.Receptionist)

	client.ActingAs(&rana).Post("/orders", newOrderForm(map[string]string{"print_location": "external"})).
		AssertProp("order.status", "external_waiting")
}

func TestReturningCustomersAreReusedAndNumbersIncrease(t *testing.T) {
	client := tests.New(t)
	rana := staff(client, models.Receptionist)

	client.ActingAs(&rana).Post("/orders", newOrderForm(nil))
	client.ActingAs(&rana).Post("/orders", newOrderForm(map[string]string{"customer_name": "مدرسة النور"})).
		AssertRedirect("/orders/" + orderNumber(2))

	customers, err := model.Query[models.Customer]().Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if customers != 1 {
		t.Fatalf("want 1 customer, got %d", customers)
	}
	client.AssertDatabaseHas("customers", db.Values{"phone": "0591234567", "name": "مدرسة النور"})
}

func TestNewOrdersAreValidated(t *testing.T) {
	client := tests.New(t)
	rana := staff(client, models.Receptionist)

	client.ActingAs(&rana).From("/orders/create").
		Post("/orders", newOrderForm(map[string]string{"phone": "12345", "pages": "0", "print_type": "laser"})).
		AssertRedirectBackWithErrors("phone", "pages", "print_type")

	client.AssertDatabaseMissing("orders", db.Values{"description": "أوراق امتحانات"})
}

func TestOnlyReceptionCreatesOrders(t *testing.T) {
	client := tests.New(t)
	sami := staff(client, models.Operator)

	client.ActingAs(&sami).Post("/orders", newOrderForm(nil)).AssertForbidden()
	client.ActingAs(&sami).Get("/orders/create").AssertRedirect("/printing")
}

func TestAttachmentsAreStoredPrivately(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	rana := staff(client, models.Receptionist)

	client.ActingAs(&rana).Upload("/orders", newOrderForm(nil), webtest.File{
		Field:   "attachment",
		Name:    "brochure.pdf",
		Content: []byte("%PDF-1.4\n%test file\n"),
	}).AssertRedirect("/orders/" + orderNumber(1))

	order := findOrder(t, client, orderNumber(1))
	attachment, err := model.Query[models.OrderAttachment]().WhereEq("order_id", order.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if attachment.OriginalName != "brochure.pdf" {
		t.Fatalf("original name = %q", attachment.OriginalName)
	}
	client.Disk("local").AssertExists(attachment.Path)

	client.ActingAs(&rana).Get("/orders/" + order.Number + "/attachment?download=1").AssertOK()
}

func TestOperatorsNeverSeeExternalOrders(t *testing.T) {
	client := tests.New(t)
	sami := staff(client, models.Operator)
	internal := client.Create(factories.Order)
	external := client.Create(factories.Order.State(factories.External))

	client.ActingAs(&sami).Get("/orders").
		AssertProp("orders.total", 1).
		AssertProp("orders.data.0.number", internal.Number)

	client.ActingAs(&sami).Get("/orders/" + external.Number).AssertNotFound()
	client.ActingAs(&sami).Get("/orders/" + external.Number + "/attachment").AssertNotFound()
	client.ActingAs(&sami).Get("/orders/" + internal.Number).AssertOK()
}

func TestAccountDetailsAreHiddenFromReceptionAndPrinting(t *testing.T) {
	client := tests.New(t)
	paid := models.Paid
	cash := models.Cash
	order := client.Create(factories.Order, func(o *models.Order) {
		o.Status = models.Delivered
		o.AccountStatus = &paid
		o.PaymentMethod = &cash
	})

	for _, role := range []models.Role{models.Receptionist, models.Operator} {
		user := staff(client, role)
		client.ActingAs(&user).Get("/orders/"+order.Number).
			AssertProp("order.account_status", nil).
			AssertProp("order.payment_method", nil)
	}

	for _, role := range []models.Role{models.Delivery, models.Admin} {
		user := staff(client, role)
		client.ActingAs(&user).Get("/orders/"+order.Number).
			AssertProp("order.account_status", "paid").
			AssertProp("order.payment_method", "cash")
	}
}

func TestOrdersCanBeSearchedAndFiltered(t *testing.T) {
	client := tests.New(t)
	admin := staff(client, models.Admin)
	school := client.Create(factories.Customer, func(c *models.Customer) { c.Name = "مدرسة النور الخاصة" })
	client.Create(factories.Order.For("customer", school))
	client.Create(factories.Order, func(o *models.Order) { o.Priority = models.Urgent })

	client.ActingAs(&admin).Get("/orders?q=النور").AssertProp("orders.total", 1)
	client.ActingAs(&admin).Get("/orders?q="+school.Phone[3:]).AssertProp("orders.total", 1)
	client.ActingAs(&admin).Get("/orders?priority=urgent").AssertProp("orders.total", 1)
	client.ActingAs(&admin).Get("/orders").AssertProp("orders.total", 2)
}

func TestReceptionCanLookUpACustomerByPhone(t *testing.T) {
	client := tests.New(t)
	rana := staff(client, models.Receptionist)
	customer := client.Create(factories.Customer)

	client.ActingAs(&rana).GetJSON("/customers/lookup?phone="+customer.Phone).
		AssertOK().
		AssertJSONPath("customer.name", customer.Name)
	client.ActingAs(&rana).GetJSON("/customers/lookup?phone=0590000000").AssertJSONPath("customer", nil)
}
