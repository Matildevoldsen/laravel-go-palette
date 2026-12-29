package palettes

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
)

func Index(*web.Request) *web.Response {
	return page("00000")
}

func Show(r *web.Request) *web.Response {
	return page(r.PathValue("code"))
}

func page(code string) *web.Response {
	palette, ok := actions.ComposePalette(code)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	return inertia.Render("Palette", inertia.Props{
		"palette": palette,
		"next":    palette.NextCollection(),
	})
}
