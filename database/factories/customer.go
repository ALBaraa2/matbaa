package factories

import (
	"fmt"

	"go.laravel.com/factory"

	"app/models"
)

var Customer = factory.New(func(fake *factory.Faker) models.Customer {
	return models.Customer{
		Name:  fake.Name(),
		Phone: fmt.Sprintf("059%07d", fake.Unique().Number(0, 9999999)),
	}
})
