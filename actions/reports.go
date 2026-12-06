package actions

import (
	"cmp"
	"context"
	"fmt"
	"io"
	"time"

	"github.com/xuri/excelize/v2"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
	"app/support"
)

const dateLayout = "2006-01-02"

// ReportPeriod reads the report's date inputs as whole days in the shop's timezone. A
// missing or malformed start falls back to 30 days ago, and a missing end to today...
func ReportPeriod(ctx context.Context, from, to string, location models.PrintLocation) (Period, string, string) {
	tz := services.From(ctx).Timezone
	today := date.Now(ctx).In(tz)

	start, err := time.ParseInLocation(dateLayout, from, tz)
	if err != nil {
		start = time.Date(today.Year(), today.Month(), today.Day()-30, 0, 0, 0, 0, tz)
	}
	end, err := time.ParseInLocation(dateLayout, to, tz)
	if err != nil {
		end = time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, tz)
	}
	if end.Before(start) {
		start, end = end, start
	}

	fromUTC, toUTC := start.UTC(), end.AddDate(0, 0, 1).UTC()
	if location != models.Internal && location != models.External {
		location = ""
	}

	return Period{From: &fromUTC, To: &toUTC, PrintLocation: location}, start.Format(dateLayout), end.Format(dateLayout)
}

// Totals are the report's headline counts for a period.
type Totals struct {
	Total     int64 `json:"total"`
	Delivered int64 `json:"delivered"`
	Paid      int64 `json:"paid"`
	OnAccount int64 `json:"on_account"`
}

func PeriodTotals(ctx context.Context, period Period) (Totals, error) {
	where, args := period.clause("o")
	totals, err := db.SelectOne[Totals](ctx, `
		select
			count(*) as total,
			count(*) filter (where o.status = 'delivered') as delivered,
			count(*) filter (where o.account_status = 'paid') as paid,
			count(*) filter (where o.account_status = 'on_account' and o.settled_at is null) as on_account
		from orders o where true`+where, args...)
	if err != nil {
		return totals, fmt.Errorf("report totals: %w", err)
	}

	return totals, nil
}

// PeriodOrders queries the period's orders, newest first, with everyone who handled them.
func PeriodOrders(period Period) *model.Builder[models.Order] {
	query := model.Query[models.Order]().
		With("customer", "creator", "operator", "receiver", "deliverer").
		Latest("created_at").
		OrderByDesc("id")
	if period.From != nil {
		query = query.WhereGe("created_at", *period.From)
	}
	if period.To != nil {
		query = query.WhereLt("created_at", *period.To)
	}
	if period.PrintLocation != "" {
		query = query.WhereEq("print_location", period.PrintLocation)
	}

	return query
}

// WriteOrdersWorkbook writes the period's orders as an Excel sheet laid out right to left,
// with the same columns as the report page. Orders that printed longer than thresholdMs
// are marked...
func WriteOrdersWorkbook(ctx context.Context, w io.Writer, orders []models.Order, thresholdMs *float64) error {
	tz := services.From(ctx).Timezone
	book := excelize.NewFile()
	defer book.Close()

	const sheet = "الطلبات"
	if err := book.SetSheetName("Sheet1", sheet); err != nil {
		return err
	}
	rtl := true
	if err := book.SetSheetView(sheet, 0, &excelize.ViewOptions{RightToLeft: &rtl}); err != nil {
		return err
	}

	headers := []any{
		"رقم الطلب", "الأولوية", "مكان الطباعة", "الزبون", "رقم التواصل", "تاريخ التسجيل", "حالة الطلب",
		"حالة الحساب", "طريقة الدفع", "التسوية", "موظف الاستقبال", "موظف الطباعة", "موظف التسليم", "مدة التنفيذ",
		"أطول من المعتاد", "الإجمالي حتى التسليم", "تاريخ ووقت التسليم",
	}
	if err := book.SetSheetRow(sheet, "A1", &headers); err != nil {
		return err
	}
	bold, err := book.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}})
	if err != nil {
		return err
	}
	if err := book.SetRowStyle(sheet, 1, 1, bold); err != nil {
		return err
	}

	for i, order := range orders {
		durations := order.Durations()
		row := []any{
			order.Number,
			order.Priority.Label(),
			order.PrintLocation.Label(),
			nameOrDash(order.Customer, func(c *models.Customer) string { return c.Name }),
			nameOrDash(order.Customer, func(c *models.Customer) string { return c.Phone }),
			order.CreatedAt.In(tz).Format("2006-01-02 15:04"),
			order.Status.Label(),
			accountLabel(order),
			labelOrDash(order.PaymentMethod),
			settlement(order, tz),
			staffName(order.Creator),
			printedBy(order),
			staffName(cmp.Or(order.Deliverer, order.Receiver)),
			durationOrDash(durations.Printing),
			slowMark(durations.Printing, thresholdMs),
			durationOrDash(durations.Total),
			timeOrDash(order.DeliveredAt, tz),
		}
		cell, err := excelize.CoordinatesToCellName(1, i+2)
		if err != nil {
			return err
		}
		if err := book.SetSheetRow(sheet, cell, &row); err != nil {
			return err
		}
	}

	if err := book.SetColWidth(sheet, "A", "Q", 18); err != nil {
		return err
	}

	_, err = book.WriteTo(w)

	return err
}

func accountLabel(order models.Order) string {
	if order.AccountStatus != nil && *order.AccountStatus == models.OnAccount && order.SettledAt != nil {
		return "مرحّل — تمت التسوية"
	}

	return labelOrDash(order.AccountStatus)
}

func settlement(order models.Order, tz *time.Location) string {
	if order.SettledAt == nil {
		return "—"
	}

	return labelOrDash(order.SettlementMethod) + " · " + order.SettledAt.In(tz).Format("2006-01-02 15:04")
}

func printedBy(order models.Order) string {
	if order.PrintLocation == models.External {
		return "جهة خارجية"
	}

	return staffName(order.Operator)
}

func staffName(user *models.User) string {
	if user == nil {
		return "—"
	}

	return user.Name
}

func nameOrDash[T any](value *T, read func(*T) string) string {
	if value == nil {
		return "—"
	}

	return read(value)
}

func labelOrDash[T interface{ Label() string }](value *T) string {
	if value == nil {
		return "—"
	}

	return (*value).Label()
}

func durationOrDash(ms *int64) string {
	if ms == nil {
		return "—"
	}

	return support.FormatDuration(time.Duration(*ms) * time.Millisecond)
}

func slowMark(printingMs *int64, thresholdMs *float64) string {
	if printingMs != nil && thresholdMs != nil && float64(*printingMs) > *thresholdMs {
		return "نعم"
	}

	return ""
}

func timeOrDash(t *time.Time, tz *time.Location) string {
	if t == nil {
		return "—"
	}

	return t.In(tz).Format("2006-01-02 15:04")
}
