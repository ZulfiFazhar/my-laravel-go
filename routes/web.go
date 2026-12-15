package routes

import (
	"net/http"

	laravelauth "go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"laravel-go/internal/handlers/auth"
	"laravel-go/internal/handlers/blog"
	"laravel-go/internal/handlers/dashboard"
	"laravel-go/internal/handlers/locale"
	"laravel-go/internal/handlers/posts"
	"laravel-go/internal/handlers/profile"
	"laravel-go/internal/handlers/seo"
	"laravel-go/internal/handlers/users"
	"laravel-go/internal/handlers/welcome"
	"laravel-go/internal/models"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)
	route.Get("/blog/{slug}", blog.Show).Name("blog.show")
	route.Get("/sitemap.xml", seo.Sitemap).Name("seo.sitemap")
	route.Get("/robots.txt", seo.Robots).Name("seo.robots")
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

		route.Prefix("/dashboard").Middleware(web.MiddlewareFunc(requireDashboardAccess)).Group(func(route *routing.Router) {
			route.Get("/", dashboard.Show).Name("dashboard")
			route.Get("/posts", posts.Index).Name("dashboard.posts.index")
			route.Get("/posts/create", posts.Create).Name("dashboard.posts.create")
			route.Post("/posts", posts.Store).Name("dashboard.posts.store")
			route.Get("/posts/{id}/edit", posts.Edit).Name("dashboard.posts.edit")
			route.Patch("/posts/{id}", posts.Update).Name("dashboard.posts.update")
			route.Delete("/posts/{id}", posts.Destroy).Name("dashboard.posts.destroy")

			route.Middleware(web.MiddlewareFunc(requireManageUsers)).Group(func(route *routing.Router) {
				route.Get("/users", users.Index).Name("dashboard.users.index")
				route.Patch("/users/{id}", users.Update).Name("dashboard.users.update")
			})
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}

func requireDashboardAccess(r *web.Request, next web.Next) *web.Response {
	if err := laravelauth.Authorize(r, models.AccessDashboard()); err != nil {
		return web.Fail(err)
	}
	return next(r)
}

func requireManageUsers(r *web.Request, next web.Next) *web.Response {
	if err := laravelauth.Authorize(r, models.ManageUsers()); err != nil {
		return web.Fail(err)
	}
	return next(r)
}
