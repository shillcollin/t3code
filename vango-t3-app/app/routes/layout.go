package routes

import (
	"github.com/vango-go/vango"
	"github.com/vango-go/vango/el"
)

func Layout(ctx vango.Ctx, children vango.Slot) *vango.VNode {
	return el.Html(
		el.Lang("en"),
		el.Head(
			el.Meta(el.Charset("utf-8")),
			el.Meta(el.Name("viewport"), el.Content("width=device-width, initial-scale=1")),
			el.TitleEl(el.Text("T3 Code")),
			el.LinkEl(el.Rel("stylesheet"), el.Href(ctx.Asset("styles.css"))),
		),
		el.Body(
			children,
			vango.RuntimeScripts(ctx),
		),
	)
}
