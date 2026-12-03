package routes

import (
	"net/http"

	laravelauth "go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/auth"
	"app/handlers/locale"
	"app/handlers/profile"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)
	route.Post("/locale", locale.Update).Name("locale.update")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", auth.ShowLogin).Name("login")
		route.Post("/login", auth.Login)
		route.Get("/register", auth.ShowRegister).Name("register")
		route.Post("/register", auth.Register)
		route.Get("/forgot-password", auth.ShowForgotPassword).Name("password.request")
		route.Post("/forgot-password", auth.SendResetCode).Name("password.email")
		route.Get("/reset-password", auth.ShowResetPassword).Name("password.reset.form")
		route.Post("/reset-password", auth.ResetPassword).Name("password.update")
	})

	route.Middleware(laravelauth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", auth.Logout).Name("logout")
		route.Get("/profile", profile.Edit).Name("profile.edit")
		route.Patch("/profile", profile.Update).Name("profile.update")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
