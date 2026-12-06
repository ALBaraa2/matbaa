package factories

import (
	"fmt"

	"go.laravel.com/factory"

	"app/models"
)

var Order = factory.New(func(fake *factory.Faker) models.Order {
	return models.Order{
		Number:        fmt.Sprintf("PR-2026-%05d", fake.Unique().Number(1, 99999)),
		Description:   fake.Sentence(),
		Priority:      models.Normal,
		PrintLocation: models.Internal,
		PrintType:     fake.Pick[models.PrintType](models.BlackAndWhite, models.Color, models.Binding),
		PaperType:     "A4 عادي 80 غم",
		Pages:         int64(fake.Number(1, 40)),
		Copies:        int64(fake.Number(1, 200)),
		Status:        models.Pending,
	}
}).For("customer", Customer).For("creator", User)

func External(_ *factory.Faker, order *models.Order) {
	order.PrintLocation = models.External
	order.Status = models.ExternalWaiting
}
