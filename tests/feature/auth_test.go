package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func login(username, password string) url.Values {
	return url.Values{"username": {username}, "password": {password}}
}

func TestGuestsAreSentToTheLoginPage(t *testing.T) {
	client := tests.New(t)

	client.Get("/reception").AssertRedirect("/login").AssertInertia("Auth/Login")
}

func TestEachRoleLandsOnItsOwnDashboard(t *testing.T) {
	cases := []struct {
		role models.Role
		home string
		page string
	}{
		{models.Receptionist, "/reception", "Reception/Dashboard"},
		{models.Operator, "/printing", "Printing/Dashboard"},
		{models.Delivery, "/delivery", "Delivery/Dashboard"},
		{models.Admin, "/admin", "Admin/Dashboard"},
	}

	for _, c := range cases {
		t.Run(string(c.role), func(t *testing.T) {
			client := tests.New(t)
			user := client.Create(factories.User, func(u *models.User) { u.Role = c.role })

			client.Post("/login", login(user.Username, "password")).
				AssertRedirect(c.home).
				AssertInertia(c.page).
				AssertProp("auth.user.role", string(c.role)).
				AssertAuthenticatedAs(&user)
		})
	}
}

func TestUsernamesAreNotCaseSensitive(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.Username = "rana" })

	client.Post("/login", login("RANA", "password")).AssertAuthenticatedAs(&user)
}

func TestAWrongPasswordIsRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/login").Post("/login", login(user.Username, "wrong-password")).
		AssertRedirectBackWithErrors("username").
		AssertGuest()
}

func TestADeactivatedAccountCannotLogIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Inactive))

	client.From("/login").Post("/login", login(user.Username, "password")).
		AssertRedirectBackWithErrors("username").
		AssertGuest()
}

func TestDeactivatingAUserLogsThemOutOnTheirNextRequest(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", login(user.Username, "password")).AssertAuthenticated()

	if err := model.Update(client.Context(), &user, db.Values{"is_active": false}); err != nil {
		t.Fatal(err)
	}

	client.Get("/reception").AssertRedirect("/login")
}

func TestRepeatedFailedLoginsAreThrottled(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for range 5 {
		client.Post("/login", login(user.Username, "wrong-password"))
	}

	client.Post("/login", login(user.Username, "password")).AssertGuest()
}

func TestSuccessfulLoginsRecordTheTime(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", login(user.Username, "password"))

	refreshed, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if refreshed.LastLoginAt == nil {
		t.Fatal("last_login_at was not recorded")
	}
}

func TestUsersCanLogOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", login(user.Username, "password")).AssertAuthenticated()

	client.Post("/logout", nil).AssertRedirect("/login").AssertGuest()
}

func TestRolesCannotOpenOtherRolesDashboards(t *testing.T) {
	client := tests.New(t)
	operator := client.Create(factories.User, func(u *models.User) { u.Role = models.Operator })

	client.ActingAs(&operator).Get("/admin").AssertRedirect("/printing")
	client.ActingAs(&operator).Get("/reception").AssertRedirect("/printing")
}

func TestTheHomePageSendsUsersToTheirDashboard(t *testing.T) {
	client := tests.New(t)
	clerk := client.Create(factories.User, func(u *models.User) { u.Role = models.Delivery })

	client.ActingAs(&clerk).Get("/").AssertRedirect("/delivery")
}

func TestUsersCanChangeTheirPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", login(user.Username, "password")).AssertAuthenticated()

	client.From("/password").Put("/password", url.Values{
		"current_password":      {"password"},
		"password":              {"new-secret-1"},
		"password_confirmation": {"new-secret-1"},
	}).AssertRedirect("/password").AssertFlash("toast", "تم تغيير كلمة المرور، وسُجّل خروجك من الأجهزة الأخرى")

	client.Post("/logout", nil)
	client.Post("/login", login(user.Username, "new-secret-1")).AssertAuthenticatedAs(&user)
}

func TestChangingAPasswordNeedsTheCurrentOne(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/password").Put("/password", url.Values{
		"current_password":      {"not-my-password"},
		"password":              {"new-secret-1"},
		"password_confirmation": {"new-secret-1"},
	}).AssertRedirectBackWithErrors("current_password")
}

func TestChangingAPasswordLogsOutOtherDevices(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	laptop := client.NewBrowser()
	phone := client.NewBrowser()
	laptop.Post("/login", login(user.Username, "password")).AssertAuthenticated()
	phone.Post("/login", login(user.Username, "password")).AssertAuthenticated()

	laptop.From("/password").Put("/password", url.Values{
		"current_password":      {"password"},
		"password":              {"new-secret-1"},
		"password_confirmation": {"new-secret-1"},
	})

	laptop.Get("/reception").AssertOK()
	phone.Get("/reception").AssertRedirect("/login")
}
