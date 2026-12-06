package actions

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
	"app/services"
)

// SlowFactor marks a print job as longer than usual above this multiple of the average.
const SlowFactor = 1.5

// StartOfToday is midnight in the shop's timezone, as the UTC moment the database stores...
func StartOfToday(ctx context.Context) time.Time {
	tz := services.From(ctx).Timezone
	y, m, d := date.Now(ctx).In(tz).Date()

	return time.Date(y, m, d, 0, 0, 0, 0, tz).UTC()
}

// Overview counts orders by stage and by account status for the dashboards.
type Overview struct {
	Total           int64 `json:"total"`
	Today           int64 `json:"today"`
	Pending         int64 `json:"pending"`
	InProgress      int64 `json:"in_progress"`
	ExternalWaiting int64 `json:"external_waiting"`
	ExternalArrived int64 `json:"external_arrived"`
	Ready           int64 `json:"ready"`
	Delivered       int64 `json:"delivered"`
	DeliveredToday  int64 `json:"delivered_today"`
	Cancelled       int64 `json:"cancelled"`
	Paid            int64 `json:"paid"`
	OnAccount       int64 `json:"on_account"`
}

func OrderOverview(ctx context.Context) (Overview, error) {
	today := StartOfToday(ctx)
	overview, err := db.SelectOne[Overview](ctx, `
		select
			count(*) as total,
			count(*) filter (where created_at >= ?) as today,
			count(*) filter (where status = 'pending') as pending,
			count(*) filter (where status = 'in_progress') as in_progress,
			count(*) filter (where status = 'external_waiting') as external_waiting,
			count(*) filter (where status = 'external_arrived') as external_arrived,
			count(*) filter (where status = 'ready') as ready,
			count(*) filter (where status = 'delivered') as delivered,
			count(*) filter (where delivered_at >= ?) as delivered_today,
			count(*) filter (where status = 'cancelled') as cancelled,
			count(*) filter (where account_status = 'paid') as paid,
			count(*) filter (where account_status = 'on_account' and settled_at is null) as on_account
		from orders`, today, today)
	if err != nil {
		return overview, fmt.Errorf("count orders: %w", err)
	}

	return overview, nil
}

// Period narrows statistics to orders registered between From (inclusive) and To
// (exclusive), and optionally to one print location. Zero values mean no limit...
type Period struct {
	From          *time.Time
	To            *time.Time
	PrintLocation models.PrintLocation
}

type SlowOrder struct {
	Number     string `json:"number"`
	PrintingMs int64  `json:"printing_ms"`
}

type StaffCount struct {
	ID        int64    `json:"id"`
	Name      string   `json:"name"`
	Count     int64    `json:"count"`
	AverageMs *float64 `json:"average_ms"`
}

// Performance is how long printing takes and how much each employee finished.
type Performance struct {
	AverageMs   *float64     `json:"average_ms"`
	ThresholdMs *float64     `json:"threshold_ms"`
	Slow        []SlowOrder  `json:"slow"`
	Operators   []StaffCount `json:"operators"`
	Clerks      []StaffCount `json:"clerks"`
}

const printingMs = "extract(epoch from (o.completed_at - o.started_at)) * 1000"

func OrderPerformance(ctx context.Context, period Period) (Performance, error) {
	var perf Performance
	where, args := period.clause("o")

	average, err := db.SelectOne[*float64](ctx,
		"select avg("+printingMs+") from orders o where o.started_at is not null and o.completed_at is not null"+where, args...)
	if err != nil {
		return perf, fmt.Errorf("average printing time: %w", err)
	}
	perf.AverageMs = average
	perf.Slow = []SlowOrder{}

	if average != nil {
		threshold := *average * SlowFactor
		perf.ThresholdMs = &threshold
		perf.Slow, err = db.Select[SlowOrder](ctx, `
			select o.number, (`+printingMs+`)::bigint as printing_ms
			from orders o
			where o.started_at is not null and o.completed_at is not null and `+printingMs+` > ?`+where+`
			order by printing_ms desc limit 10`, append([]any{threshold}, args...)...)
		if err != nil {
			return perf, fmt.Errorf("slow orders: %w", err)
		}
	}

	perf.Operators, err = staffCounts(ctx, models.Operator, "o.operator_id = u.id and o.completed_at is not null", where, args)
	if err != nil {
		return perf, err
	}
	perf.Clerks, err = staffCounts(ctx, models.Delivery, "o.delivered_by = u.id", where, args)

	return perf, err
}

// staffCounts lists every active employee of a role, plus inactive ones who still have
// work in the period, with how many orders they handled...
func staffCounts(ctx context.Context, role models.Role, join, where string, args []any) ([]StaffCount, error) {
	counts, err := db.Select[StaffCount](ctx, `
		select u.id, u.name, count(o.id) as count, avg(`+printingMs+`) as average_ms
		from users u
		left join orders o on `+join+where+`
		where u.role = ?
		group by u.id, u.name, u.is_active
		having u.is_active or count(o.id) > 0
		order by count(o.id) desc, u.name`, slices.Concat(args, []any{role})...)
	if err != nil {
		return nil, fmt.Errorf("count %s orders: %w", role, err)
	}

	return counts, nil
}

func (p Period) clause(alias string) (string, []any) {
	var conditions []string
	var args []any
	if p.From != nil {
		conditions = append(conditions, alias+".created_at >= ?")
		args = append(args, *p.From)
	}
	if p.To != nil {
		conditions = append(conditions, alias+".created_at < ?")
		args = append(args, *p.To)
	}
	if p.PrintLocation != "" {
		conditions = append(conditions, alias+".print_location = ?")
		args = append(args, p.PrintLocation)
	}
	if len(conditions) == 0 {
		return "", nil
	}

	return " and " + strings.Join(conditions, " and "), args
}
