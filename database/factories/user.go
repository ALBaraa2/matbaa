package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Name:     fake.Name(),
		Username: fake.Unique().UserName(),
		Password: fake.Password(),
		Role:     models.Receptionist,
		IsActive: true,
	}
})

func Inactive(_ *factory.Faker, user *models.User) {
	user.IsActive = false
}
