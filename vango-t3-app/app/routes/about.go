package routes

import (
	"github.com/vango-go/vango"
	el "github.com/vango-go/vango/el"
)

func AboutPage(ctx vango.Ctx) *vango.VNode {
	return el.Div(el.Class("space-y-4"),
		el.H1(el.Class("text-3xl font-bold"), el.Text("About")),
		el.P(el.Class("text-gray-600 dark:text-gray-400"), el.Text("This is a Vango app scaffolded by vango create.")),
	)
}
