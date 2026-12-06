package customerlookups

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type Lookup struct {
	Phone string `json:"phone"`
}

// Show finds a returning customer by phone, so the new-order form can fill in their name.
func Show(r *web.Request) *web.Response {
	var lookup Lookup
	r.QueryInto(&lookup)

	customer, err := model.Query[models.Customer]().WhereEq("phone", lookup.Phone).First(r)
	if db.IsNotFound(err) {
		return web.JSON(map[string]any{"customer": nil})
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"customer": customer})
}
