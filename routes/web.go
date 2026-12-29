package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/palettes"
	"app/handlers/stylesheets"
)

func Web(route *routing.Router, _ *config.Config) {
	route.Get("/", palettes.Index)
	palettesByCode := route.Prefix("/p/{code}").Where("code", routing.Matches(`[0-9a-f]{5}`))
	palettesByCode.Get("/", palettes.Show)
	palettesByCode.Get("/palette.css", stylesheets.Show)
}
