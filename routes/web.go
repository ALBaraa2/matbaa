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
	"app/handlers/externalpickups"
	"app/handlers/home"
	"app/handlers/orderarrivals"
	"app/handlers/orderattachments"
	"app/handlers/ordercancellations"
	"app/handlers/ordercompletions"
	"app/handlers/orderdeliveries"
	"app/handlers/orderpickups"
	"app/handlers/orders"
	"app/handlers/ordersettlements"
	"app/handlers/orderstarts"
	"app/handlers/passwordresets"
	"app/handlers/passwords"
	"app/handlers/printingdashboard"
	"app/handlers/receptiondashboard"
	"app/handlers/reportexports"
	"app/handlers/reports"
	"app/handlers/sessions"
	"app/handlers/users"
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
		route.Middleware(middleware.Only(models.Operator)).Group(func(route *routing.Router) {
			route.Post("/orders/{order}/start", orderstarts.Store).Name("orders.start")
			route.Post("/orders/{order}/completion", ordercompletions.Store).Name("orders.complete")
		})
		route.Middleware(middleware.Only(models.Delivery)).Group(func(route *routing.Router) {
			route.Post("/orders/{order}/pickup", orderpickups.Store).Name("orders.pickup")
			route.Post("/orders/{order}/arrival", orderarrivals.Store).Name("orders.arrival")
			route.Post("/orders/{order}/external-pickup", externalpickups.Store).Name("orders.externalPickup")
			route.Post("/orders/{order}/delivery", orderdeliveries.Store).Name("orders.deliver")
		})
		route.Middleware(middleware.Only(models.Delivery, models.Admin)).
			Post("/orders/{order}/settlement", ordersettlements.Store).Name("orders.settle")
		route.Middleware(middleware.Only(models.Receptionist, models.Admin)).
			Post("/orders/{order}/cancellation", ordercancellations.Store).Name("orders.cancel")

		route.Middleware(middleware.Only(models.Admin)).Group(func(route *routing.Router) {
			route.Get("/users", users.Index).Name("users.index")
			route.Post("/users", users.Store).Name("users.store")
			route.Patch("/users/{user}", users.Update).Name("users.update")
			route.Post("/users/{user}/password-reset", passwordresets.Store).Name("users.passwordReset")
			route.Get("/reports", reports.Index).Name("reports.index")
			route.Get("/reports/export", reportexports.Show).Name("reports.export")
		})

		route.Get("/orders", orders.Index).Name("orders.index")
		route.Get("/orders/{order}", orders.Show).Name("orders.show")
		route.Get("/orders/{order}/attachment", orderattachments.Show).Name("orders.attachment")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
