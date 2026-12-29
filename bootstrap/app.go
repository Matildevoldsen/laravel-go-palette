package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/inertia"

	"app/resources"
	"app/routes"
)

func Options() laravel.Options {
	return laravel.Options{
		Head: head.Config{Defaults: head.Head{Title: "Pigment · Laravel Go"}},
		Routes: laravel.Routes{
			Web:    routes.Web,
			Health: "/up",
		},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(inertia.Middleware{})
		},
		Views: resources.Views,
	}
}
