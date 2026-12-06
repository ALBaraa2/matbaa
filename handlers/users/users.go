package users

import (
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

var roles = []models.Role{models.Receptionist, models.Operator, models.Delivery, models.Admin}

type NewUser struct {
	Name     string      `json:"name"`
	Username string      `json:"username" transform:"lowercase"`
	Role     models.Role `json:"role"`
	Password string      `json:"password"`
}

func (f *NewUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required.Message("أدخل اسم الموظف"), rule.Max(255).Message("الاسم طويل جداً")),
		rule.Field(&f.Username,
			rule.Required.Message("أدخل اسم المستخدم"),
			rule.Regex(`^[A-Za-z0-9._-]{3,50}$`).Message("من 3 إلى 50 حرفاً إنجليزياً أو رقماً أو . _ -"),
			model.Unique[models.User]().Message("اسم المستخدم مستخدم من قبل"),
		),
		rule.Field(&f.Role, rule.Required.Message("اختر الدور"), rule.In(roles...).Message("اختر الدور")),
		rule.Field(&f.Password,
			rule.Required.Message("أدخل كلمة المرور"),
			rule.Min(8).Message("يجب ألا تقل كلمة المرور عن :min أحرف"),
			hash.Password.Message("كلمة المرور طويلة جداً"),
		),
	)
}

type EditUser struct {
	Name     string      `json:"name"`
	Role     models.Role `json:"role"`
	IsActive bool        `json:"is_active"`
}

func (f *EditUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required.Message("أدخل اسم الموظف"), rule.Max(255).Message("الاسم طويل جداً")),
		rule.Field(&f.Role, rule.Required.Message("اختر الدور"), rule.In(roles...).Message("اختر الدور")),
	)
}

func Index(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().
		OrderByRaw("is_active desc").
		OrderByRaw("case role when 'admin' then 0 when 'receptionist' then 1 when 'operator' then 2 else 3 end").
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Users/Index", inertia.Props{"users": users})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewUser]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: form.Name, Username: form.Username, Role: form.Role, Password: hashed, IsActive: true}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "تمت إضافة الموظف "+user.Name)

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[EditUser]()
	if err != nil {
		return web.Fail(err)
	}

	// An admin may not lock themselves out by deactivating or demoting their own account...
	if user.ID == models.CurrentUser(r).ID && (!form.IsActive || form.Role != models.Admin) {
		return web.Invalid("role", "لا يمكنك إيقاف حسابك أو تغيير دورك بنفسك")
	}

	if err := model.Update(r, &user, db.Values{"name": form.Name, "role": form.Role, "is_active": form.IsActive}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "تم حفظ بيانات "+user.Name)

	return web.Back()
}
