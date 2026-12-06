package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func withStatus(status models.OrderStatus) func(*models.Order) {
	return func(o *models.Order) { o.Status = status }
}

func backdate(t *testing.T, client *laraveltest.Client, order *models.Order, values db.Values) {
	t.Helper()
	if err := model.Update(client.Context(), order, values); err != nil {
		t.Fatal(err)
	}
}

func TestTheReceptionDashboardCountsOrdersByStage(t *testing.T) {
	client := tests.New(t)
	rana := staff(client, models.Receptionist)
	client.Create(factories.Order)
	client.Create(factories.Order)
	client.Create(factories.Order, withStatus(models.InProgress))
	client.Create(factories.Order.State(factories.External))
	old := client.Create(factories.Order, withStatus(models.Ready))
	backdate(t, client, &old, db.Values{"created_at": time.Now().Add(-72 * time.Hour)})

	client.ActingAs(&rana).Get("/reception").
		AssertInertia("Reception/Dashboard").
		AssertProp("stats.today", 4).
		AssertProp("stats.pending", 2).
		AssertProp("stats.in_progress", 1).
		AssertProp("stats.external_waiting", 1).
		AssertProp("stats.ready", 1).
		AssertProp("latest.0.account_status", nil)
}

func TestThePrintingDashboardPutsUrgentWorkFirst(t *testing.T) {
	client := tests.New(t)
	sami := staff(client, models.Operator)
	khaled := staff(client, models.Operator)

	older := client.Create(factories.Order)
	backdate(t, client, &older, db.Values{"created_at": time.Now().Add(-2 * time.Hour)})
	urgent := client.Create(factories.Order, func(o *models.Order) { o.Priority = models.Urgent })
	client.Create(factories.Order.State(factories.External))
	client.Create(factories.Order, withStatus(models.InProgress), func(o *models.Order) { o.OperatorID = &sami.ID })
	client.Create(factories.Order, withStatus(models.InProgress), func(o *models.Order) { o.OperatorID = &khaled.ID })

	client.ActingAs(&sami).Get("/printing").
		AssertInertia("Printing/Dashboard").
		AssertProp("waiting.0.number", urgent.Number).
		AssertProp("waiting.1.number", older.Number).
		AssertPropMissing("waiting.2").
		AssertPropMissing("mine.1").
		AssertProp("mine.0.operator_id", float64(sami.ID)).
		AssertProp("others.0.operator.name", khaled.Name)
}

func TestThePrintingDashboardListsWhatFinishedToday(t *testing.T) {
	client := tests.New(t)
	sami := staff(client, models.Operator)
	now := time.Now()
	yesterday := now.Add(-30 * time.Hour)
	today := client.Create(factories.Order, withStatus(models.Ready), func(o *models.Order) { o.CompletedAt = &now })
	client.Create(factories.Order, withStatus(models.Ready), func(o *models.Order) { o.CompletedAt = &yesterday })

	client.ActingAs(&sami).Get("/printing").
		AssertProp("doneToday.0.number", today.Number).
		AssertPropMissing("doneToday.1")
}

func TestTheDeliveryDashboardSplitsReadyOrdersByWhoHoldsThem(t *testing.T) {
	client := tests.New(t)
	heba := staff(client, models.Delivery)
	nada := staff(client, models.Delivery)
	free := client.Create(factories.Order, withStatus(models.Ready))
	held := client.Create(factories.Order, withStatus(models.Ready), func(o *models.Order) { o.ReceivedForDeliveryBy = &heba.ID })
	withNada := client.Create(factories.Order, withStatus(models.Ready), func(o *models.Order) { o.ReceivedForDeliveryBy = &nada.ID })
	arriving := client.Create(factories.Order.State(factories.External))

	client.ActingAs(&heba).Get("/delivery").
		AssertInertia("Delivery/Dashboard").
		AssertProp("awaitingPickup.0.number", free.Number).
		AssertProp("mine.0.number", held.Number).
		AssertProp("others.0.number", withNada.Number).
		AssertProp("others.0.receiver.name", nada.Name).
		AssertProp("external.0.number", arriving.Number)
}

func TestTheDeliveryDashboardCountsUnsettledAccountOrders(t *testing.T) {
	client := tests.New(t)
	heba := staff(client, models.Delivery)
	onAccount := models.OnAccount
	now := time.Now()
	client.Create(factories.Order, withStatus(models.Delivered), func(o *models.Order) {
		o.AccountStatus = &onAccount
		o.DeliveredAt = &now
	})
	client.Create(factories.Order, withStatus(models.Delivered), func(o *models.Order) {
		o.AccountStatus = &onAccount
		o.SettledAt = &now
	})

	client.ActingAs(&heba).Get("/delivery").
		AssertProp("stats.on_account", 1).
		AssertProp("stats.delivered_today", 1).
		AssertProp("completed.0.account_status", "on_account")
}

func TestTheAdminDashboardMeasuresPrintTimes(t *testing.T) {
	client := tests.New(t)
	admin := staff(client, models.Admin)
	sami := staff(client, models.Operator)
	start := time.Now().Add(-10 * time.Hour)

	for _, hours := range []time.Duration{1, 1, 1, 5} {
		started, completed := start, start.Add(hours*time.Hour)
		client.Create(factories.Order, withStatus(models.Ready), func(o *models.Order) {
			o.OperatorID = &sami.ID
			o.StartedAt = &started
			o.CompletedAt = &completed
		})
	}

	// Average is 2 hours, so only the 5-hour job is above 1.5x (3 hours)...
	client.ActingAs(&admin).Get("/admin").
		AssertInertia("Admin/Dashboard").
		AssertProp("overview.total", 4).
		AssertProp("overview.ready", 4).
		AssertProp("performance.average_ms", float64(2*time.Hour/time.Millisecond)).
		AssertProp("performance.slow.0.printing_ms", float64(5*time.Hour/time.Millisecond)).
		AssertPropMissing("performance.slow.1").
		AssertProp("performance.operators.0.name", sami.Name).
		AssertProp("performance.operators.0.count", 4)
}

func TestEachRoleSeesOnlyItsOwnDashboard(t *testing.T) {
	client := tests.New(t)
	heba := staff(client, models.Delivery)

	client.ActingAs(&heba).Get("/admin").AssertRedirect("/delivery")
	client.ActingAs(&heba).Get("/printing").AssertRedirect("/delivery")
}

func TestTheAdminDashboardMeasuresOnlyTheLastThirtyDays(t *testing.T) {
	client := tests.New(t)
	admin := staff(client, models.Admin)
	sami := staff(client, models.Operator)
	started := time.Now().AddDate(0, 0, -40)
	completed := started.Add(time.Hour)
	old := client.Create(factories.Order, withStatus(models.Ready), func(o *models.Order) {
		o.OperatorID = &sami.ID
		o.StartedAt = &started
		o.CompletedAt = &completed
	})
	backdate(t, client, &old, db.Values{"created_at": started})

	client.ActingAs(&admin).Get("/admin").
		AssertProp("performanceDays", 30).
		AssertProp("performance.average_ms", nil).
		AssertProp("performance.operators.0.count", 0).
		AssertProp("overview.total", 1)
}
