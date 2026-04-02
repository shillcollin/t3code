package routes

import (
	"github.com/vango-go/vango"
	"github.com/pingdotgg/t3code-vango/app/components"
	"github.com/vango-go/vango/el"
)

func IndexPage(ctx vango.Ctx) *vango.VNode {
	return el.Fragment(components.App(vango.NoProps{}))
}
