package components

import (
	"github.com/pingdotgg/t3code-vango/internal/domain"
	"github.com/vango-go/vango"
	. "github.com/vango-go/vango/el"
)

type SidebarProps struct {
	Threads          []domain.OrchestrationThread
	SelectedThreadId domain.ThreadId
	OnSelect         func(domain.ThreadId)
}

func Sidebar(p SidebarProps) vango.Component {
	return vango.Setup(p, func(s vango.SetupCtx[SidebarProps]) vango.RenderFn {
		props := s.Props()

		return func() *vango.VNode {
			pr := props.Get()

			return Aside(
				Class("w-64 border-r bg-gray-50 flex flex-col h-full"),
				Div(
					Class("p-4 border-b"),
					H2(Class("text-sm font-semibold text-gray-500 uppercase tracking-wider"), Text("Recent Chats")),
				),
				Nav(
					Class("flex-1 overflow-y-auto py-2"),
					RangeKeyed(pr.Threads,
						func(t domain.OrchestrationThread) any { return string(t.ID) },
						func(t domain.OrchestrationThread) *vango.VNode {
							isActive := t.ID == pr.SelectedThreadId
							activeClass := ""
							if isActive {
								activeClass = "bg-blue-50 text-blue-700"
							} else {
								activeClass = "text-gray-700 hover:bg-gray-100"
							}

							return Button(
								Class("w-full text-left px-4 py-2 text-sm truncate flex items-center gap-2 cursor-pointer transition-colors "+activeClass),
								OnClick(func() { pr.OnSelect(t.ID) }),
								Span(Class("truncate"), Text(t.Title)),
							)
						},
					),
				),
				Div(
					Class("p-4 border-t mt-auto"),
					Button(
						Class("w-full flex items-center justify-center gap-2 border border-gray-300 rounded px-4 py-2 hover:bg-gray-100"),
						Text("Settings"),
					),
				),
			)
		}
	})
}
