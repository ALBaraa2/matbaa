package passwords

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type UpdatePassword struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

func (f *UpdatePassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword,
			rule.Required.Message("أدخل كلمة المرور الحالية"),
			auth.CurrentPassword.Message("كلمة المرور الحالية غير صحيحة"),
		),
		rule.Field(&f.Password,
			rule.Required.Message("أدخل كلمة المرور الجديدة"),
			rule.Min(8).Message("يجب ألا تقل كلمة المرور عن :min أحرف"),
			hash.Password.Message("كلمة المرور طويلة جداً"),
			rule.Confirmed.Message("تأكيد كلمة المرور غير مطابق"),
		),
	)
}

func Edit(r *web.Request) *web.Response {
	return inertia.Render("Account/Password")
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdatePassword]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "تم تغيير كلمة المرور، وسُجّل خروجك من الأجهزة الأخرى")

	return web.Back()
}
