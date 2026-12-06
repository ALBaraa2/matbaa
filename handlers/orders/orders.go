package orders

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Filters struct {
	Search        string `json:"q"`
	Status        string `json:"status"`
	Priority      string `json:"priority"`
	PrintLocation string `json:"print_location"`
	AccountStatus string `json:"account_status"`
}

type NewOrder struct {
	Phone         string               `json:"phone"`
	CustomerName  string               `json:"customer_name"`
	Description   string               `json:"description"`
	PrintLocation models.PrintLocation `json:"print_location"`
	Priority      models.Priority      `json:"priority"`
	PrintType     models.PrintType     `json:"print_type"`
	PaperType     string               `json:"paper_type"`
	Pages         int64                `json:"pages"`
	Copies        int64                `json:"copies"`
	Specs         string               `json:"specs"`
	Notes         string               `json:"notes"`
	Attachment    *web.Upload          `json:"attachment"`
}

func (f *NewOrder) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Phone,
			rule.Required.Message("أدخل رقم التواصل"),
			rule.Regex(`^0(7[789]|5[96])\d{7}$`).Message("أدخل رقماً من 10 خانات يبدأ بـ 077 أو 078 أو 079 أو 059 أو 056"),
		),
		rule.Field(&f.CustomerName, rule.Required.Message("أدخل اسم الزبون"), rule.Max(255).Message("الاسم طويل جداً")),
		rule.Field(&f.Description, rule.Required.Message("أدخل وصف الطباعة"), rule.Max(500).Message("الوصف طويل جداً")),
		rule.Field(&f.PrintLocation, rule.Required.Message("اختر مكان تنفيذ الطباعة"), rule.In(models.Internal, models.External)),
		rule.Field(&f.Priority, rule.Required.Message("اختر أولوية الطلب"), rule.In(models.Normal, models.Urgent)),
		rule.Field(&f.PrintType,
			rule.Required.Message("اختر نوع الطباعة"),
			rule.In(models.BlackAndWhite, models.Color, models.Binding, models.OtherPrint),
		),
		rule.Field(&f.PaperType, rule.Required.Message("اختر نوع الورق"), rule.Max(100)),
		rule.Field(&f.Pages, rule.Required.Message("أدخل عدد الصفحات"), rule.Min(1).Message("أدخل عدد صفحات صحيحاً")).
			Invalid("أدخل عدد صفحات صحيحاً"),
		rule.Field(&f.Copies, rule.Required.Message("أدخل عدد النسخ"), rule.Min(1).Message("أدخل عدد نسخ صحيحاً")).
			Invalid("أدخل عدد نسخ صحيحاً"),
		rule.Field(&f.Specs, rule.Max(2000).Message("المواصفات طويلة جداً")),
		rule.Field(&f.Notes, rule.Max(2000).Message("الملاحظات طويلة جداً")),
		rule.Field(&f.Attachment, rule.Max(50*1024).Message("حجم الملف أكبر من 50 م.ب")),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	var filters Filters
	r.QueryInto(&filters)

	query, err := filtered(r, models.OrdersVisibleTo(user), filters, user)
	if err != nil {
		return web.Fail(err)
	}

	page, err := query.With("customer").Latest("created_at").OrderByDesc("id").Paginate(r, r.Page(25))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Orders/Index", inertia.Props{
		"orders": page.WithQueryString().Map(func(order models.Order) models.Order {
			order.HideAccountFrom(user)
			return order
		}),
		"filters": filters,
	})
}

func Create(r *web.Request) *web.Response {
	number, err := actions.NextOrderNumber(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Orders/Create", inertia.Props{"nextNumber": number})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewOrder]()
	if err != nil {
		return web.Fail(err)
	}

	order, err := actions.CreateOrder(r, models.CurrentUser(r), actions.NewOrder{
		CustomerName:  form.CustomerName,
		Phone:         form.Phone,
		Description:   form.Description,
		Priority:      form.Priority,
		PrintLocation: form.PrintLocation,
		PrintType:     form.PrintType,
		PaperType:     form.PaperType,
		Pages:         form.Pages,
		Copies:        form.Copies,
		Specs:         form.Specs,
		Notes:         form.Notes,
		Attachment:    form.Attachment,
	})
	if err != nil {
		return web.Fail(err)
	}

	message := "تم إنشاء الطلب " + order.Number + " وإرساله إلى قسم التنفيذ"
	if order.PrintLocation == models.External {
		message = "تم إنشاء الطلب " + order.Number + " وإرساله إلى قسم التسليم لمتابعة وصوله"
	}
	inertia.Flash(r, "toast", message)

	return web.RedirectRoute("orders.show", "order", order.Number)
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	order, err := model.Query[models.Order]().
		With("customer", "creator", "operator", "receiver", "deliverer", "events.user", "attachment").
		FromRoute(r, "order")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewOrder(&order)); err != nil {
		return web.Fail(err)
	}

	order.HideAccountFrom(user)
	order.SortEvents()

	return inertia.Render("Orders/Show", inertia.Props{
		"order":     order,
		"durations": order.Durations(),
		"canCancel": actions.CanCancel(user, &order),
		"canSettle": user.CanViewAccount() && actions.IsAwaitingSettlement(&order),
	})
}

func filtered(r *web.Request, query *model.Builder[models.Order], f Filters, user *models.User) (*model.Builder[models.Order], error) {
	if f.Status != "" {
		query = query.WhereEq("status", f.Status)
	}
	if f.Priority != "" {
		query = query.WhereEq("priority", f.Priority)
	}
	if f.PrintLocation != "" {
		query = query.WhereEq("print_location", f.PrintLocation)
	}
	if f.AccountStatus != "" && user.CanViewAccount() {
		if f.AccountStatus == "unsettled" {
			query = models.AwaitingSettlement(query)
		} else {
			query = query.WhereEq("account_status", f.AccountStatus)
		}
	}
	if f.Search == "" {
		return query, nil
	}

	pattern := "%" + f.Search + "%"

	// Matching customers first lets every part of the search use an index; a
	// sub-query inside the OR would make PostgreSQL read every order...
	customerIDs, err := model.Query[models.Customer]().
		WhereLike("name", pattern, false).
		OrWhereLike("phone", pattern, false).
		Pluck[int64](r, "id")
	if err != nil {
		return nil, err
	}

	return query.WhereGroup(func(q *model.Builder[models.Order]) *model.Builder[models.Order] {
		q = q.WhereLike("number", pattern, false).OrWhereLike("description", pattern, false)
		if len(customerIDs) > 0 {
			q = q.OrWhereRaw("customer_id = any(?)", customerIDs)
		}
		return q
	}), nil
}
