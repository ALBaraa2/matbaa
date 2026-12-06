package reports

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Filters struct {
	From          string               `json:"from"`
	To            string               `json:"to"`
	PrintLocation models.PrintLocation `json:"print_location"`
}

// Row is one order in the report, with the durations the table shows.
type Row struct {
	models.Order
	PrintingMs *int64 `json:"printing_ms"`
	TotalMs    *int64 `json:"total_ms"`
	Slow       bool   `json:"slow"`
}

func Index(r *web.Request) *web.Response {
	var filters Filters
	r.QueryInto(&filters)
	period, from, to := actions.ReportPeriod(r, filters.From, filters.To, filters.PrintLocation)
	filters.From, filters.To, filters.PrintLocation = from, to, period.PrintLocation

	totals, err := actions.PeriodTotals(r, period)
	if err != nil {
		return web.Fail(err)
	}

	performance, err := actions.OrderPerformance(r, period)
	if err != nil {
		return web.Fail(err)
	}

	page, err := actions.PeriodOrders(period).Paginate(r, r.Page(50))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Reports/Index", inertia.Props{
		"filters":     filters,
		"totals":      totals,
		"performance": performance,
		"orders": page.WithQueryString().Map(func(order models.Order) Row {
			durations := order.Durations()
			slow := durations.Printing != nil && performance.ThresholdMs != nil && float64(*durations.Printing) > *performance.ThresholdMs
			return Row{Order: order, PrintingMs: durations.Printing, TotalMs: durations.Total, Slow: slow}
		}),
	})
}
