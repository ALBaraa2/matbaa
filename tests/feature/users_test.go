package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/models"
	"app/tests"
)

func TestAdminsCanAddEmployees(t *testing.T) {
	client := tests.New(t)
	admin := staff(client, models.Admin)

	client.ActingAs(&admin).From("/users").Post("/users", url.Values{
		"name":     {"ليلى حسن"},
		"username": {"Layla"},
		"role":     {"operator"},
		"password": {"printing-2026"},
	}).AssertRedirect("/users").AssertFlash("toast", "تمت إضافة الموظف ليلى حسن")

	client.AssertDatabaseHas("users", db.Values{"username": "layla", "role": "operator", "is_active": true})
	client.NewBrowser().Post("/login", login("layla", "printing-2026")).AssertRedirect("/printing")
}

func TestNewEmployeesNeedAFreeUsernameAndAProperPassword(t *testing.T) {
	client := tests.New(t)
	admin := staff(client, models.Admin)
	taken := staff(client, models.Delivery)

	client.ActingAs(&admin).From("/users").Post("/users", url.Values{
		"name":     {"موظف"},
		"username": {taken.Username},
		"role":     {"manager"},
		"password": {"123"},
	}).AssertRedirectBackWithErrors("username", "role", "password")
}

func TestAdminsCanChangeARoleAndDeactivateAnAccount(t *testing.T) {
	client := tests.New(t)
	admin := staff(client, models.Admin)
	rana := staff(client, models.Receptionist)

	employee := client.NewBrowser()
	employee.Post("/login", login(rana.Username, "password")).AssertAuthenticated()

	client.ActingAs(&admin).From("/users").Patch(fmt.Sprintf("/users/%d", rana.ID), url.Values{
		"name":      {rana.Name},
		"role":      {"delivery"},
		"is_active": {"0"},
	}).AssertRedirect("/users")

	client.AssertDatabaseHas("users", db.Values{"id": rana.ID, "role": "delivery", "is_active": false})
	employee.Get("/reception").AssertRedirect("/login")
}

func TestAdminsCannotLockThemselvesOut(t *testing.T) {
	client := tests.New(t)
	admin := staff(client, models.Admin)

	client.ActingAs(&admin).From("/users").Patch(fmt.Sprintf("/users/%d", admin.ID), url.Values{
		"name":      {admin.Name},
		"role":      {"admin"},
		"is_active": {"0"},
	}).AssertRedirectBackWithErrors("role")

	client.ActingAs(&admin).From("/users").Patch(fmt.Sprintf("/users/%d", admin.ID), url.Values{
		"name":      {admin.Name},
		"role":      {"operator"},
		"is_active": {"1"},
	}).AssertRedirectBackWithErrors("role")

	client.AssertDatabaseHas("users", db.Values{"id": admin.ID, "role": "admin", "is_active": true})
}

func TestAdminsCanSetANewPasswordForAnEmployee(t *testing.T) {
	client := tests.New(t)
	admin := staff(client, models.Admin)
	sami := staff(client, models.Operator)

	laptop := client.NewBrowser()
	laptop.Post("/login", login(sami.Username, "password")).AssertAuthenticated()

	client.ActingAs(&admin).From("/users").
		Post(fmt.Sprintf("/users/%d/password-reset", sami.ID), url.Values{"password": {"fresh-pass-1"}}).
		AssertRedirect("/users")

	laptop.Get("/printing").AssertRedirect("/login")
	client.NewBrowser().Post("/login", login(sami.Username, "password")).AssertGuest()
	client.NewBrowser().Post("/login", login(sami.Username, "fresh-pass-1")).AssertAuthenticated()
}

func TestOnlyAdminsManageUsers(t *testing.T) {
	client := tests.New(t)
	rana := staff(client, models.Receptionist)
	sami := staff(client, models.Operator)

	client.ActingAs(&rana).Get("/users").AssertRedirect("/reception")
	client.ActingAs(&rana).Post("/users", url.Values{"name": {"x"}}).AssertForbidden()
	client.ActingAs(&rana).Post(fmt.Sprintf("/users/%d/password-reset", sami.ID), url.Values{"password": {"hacked-123"}}).
		AssertForbidden()
}
