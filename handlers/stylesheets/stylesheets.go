package stylesheets

import (
	"net/http"
	"strings"

	"go.laravel.com/web"

	"app/actions"
)

func Show(r *web.Request) *web.Response {
	palette, ok := actions.ComposePalette(r.PathValue("code"))
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	return web.Attachment("pigment-"+palette.Code+".css", strings.NewReader(palette.Stylesheet()))
}
