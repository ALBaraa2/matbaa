package reportexports

import (
	"io"

	"go.laravel.com/web"

	"app/actions"
	"app/handlers/reports"
)

// Show downloads the report's orders for the chosen period as an Excel file.
func Show(r *web.Request) *web.Response {
	var filters reports.Filters
	r.QueryInto(&filters)
	period, from, to := actions.ReportPeriod(r, filters.From, filters.To, filters.PrintLocation)

	performance, err := actions.OrderPerformance(r, period)
	if err != nil {
		return web.Fail(err)
	}

	orders, err := actions.PeriodOrders(period).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.StreamDownload("تقرير-الطلبات-"+from+"-"+to+".xlsx", func(w io.Writer) error {
		return actions.WriteOrdersWorkbook(r, w, orders, performance.ThresholdMs)
	})
}
