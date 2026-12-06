package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/admindashboard"
	"app/handlers/customerlookups"
	"app/handlers/deliverydashboard"
	"app/handlers/home"
	"app/handlers/orderattachments"
	"app/handlers/orders"
	"app/handlers/passwords"
	"app/handlers/printingdashboard"
	"app/handlers/receptiondashboard"
	"app/handlers/sessions"
	"app/middleware"
	"app/models"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/", home.Show).Name("home")
		route.Post("/logout", sessions.Destroy).Name("logout")
		route.Get("/password", passwords.Edit).Name("password.edit")
		route.Put("/password", passwords.Update).Name("password.update")

		route.Middleware(middleware.Only(models.Receptionist)).Get("/reception", receptiondashboard.Show).Name("reception")
		route.Middleware(middleware.Only(models.Operator)).Get("/printing", printingdashboard.Show).Name("printing")
		route.Middleware(middleware.Only(models.Delivery)).Get("/delivery", deliverydashboard.Show).Name("delivery")
		route.Middleware(middleware.Only(models.Admin)).Get("/admin", admindashboard.Show).Name("admin")

		route.Middleware(middleware.Only(models.Receptionist)).Group(func(route *routing.Router) {
			route.Get("/orders/create", orders.Create).Name("orders.create")
			route.Post("/orders", orders.Store).Name("orders.store").Limits(web.Limits{Uploads: 60 << 20})
			route.Get("/customers/lookup", customerlookups.Show).Name("customers.lookup")
		})
		route.Get("/orders", orders.Index).Name("orders.index")
		route.Get("/orders/{order}", orders.Show).Name("orders.show")
		route.Get("/orders/{order}/attachment", orderattachments.Show).Name("orders.attachment")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
