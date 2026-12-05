package seeders

import (
	"context"
	"errors"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

var All = []laravel.Seeder{
	{Name: "admin", Run: admin},
	{Name: "staff", Run: staff},
}

func admin(ctx context.Context) error {
	password := services.From(ctx).AdminPassword
	if password == "" {
		return errors.New("set ADMIN_PASSWORD in .env before seeding the first administrator")
	}

	return createUser(ctx, models.User{Name: "مدير النظام", Username: "admin", Role: models.Admin}, password)
}

// staff adds the prototype's demo employees, on a developer's machine only...
func staff(ctx context.Context) error {
	if config.From(ctx).App.Env != "local" {
		return nil
	}

	employees := []models.User{
		{Name: "رنا الخطيب", Username: "rana", Role: models.Receptionist},
		{Name: "سامي العمري", Username: "sami", Role: models.Operator},
		{Name: "خالد النسور", Username: "khaled", Role: models.Operator},
		{Name: "هبة القاضي", Username: "heba", Role: models.Delivery},
		{Name: "ندى الشوبكي", Username: "nada", Role: models.Delivery},
		{Name: "محمود الحياري", Username: "mahmoud", Role: models.Admin},
	}
	for _, employee := range employees {
		if err := createUser(ctx, employee, "password"); err != nil {
			return err
		}
	}

	return nil
}

func createUser(ctx context.Context, user models.User, password string) error {
	exists, err := model.Query[models.User]().WhereEq("username", user.Username).Exists(ctx)
	if err != nil || exists {
		return err
	}

	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}

	user.Password = hashed
	user.IsActive = true

	return model.Create(ctx, &user)
}
