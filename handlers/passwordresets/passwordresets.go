package passwordresets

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

type ResetPassword struct {
	Password string `json:"password"`
}

func (f *ResetPassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Password,
			rule.Required.Message("أدخل كلمة المرور الجديدة"),
			rule.Min(8).Message("يجب ألا تقل كلمة المرور عن :min أحرف"),
			hash.Password.Message("كلمة المرور طويلة جداً"),
		),
	)
}

// Store sets a new password chosen by the admin. A new hash ends every session the
// employee had open, so they log in again with the new password...
func Store(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ResetPassword]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &user, db.Values{"password": hashed}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "تم تعيين كلمة مرور جديدة لـ "+user.Name)

	return web.Back()
}
