package components

import (
	"context"

	"github.com/pingdotgg/t3code-vango/internal/client"
	"github.com/pingdotgg/t3code-vango/internal/domain"
	"github.com/vango-go/vango"
	. "github.com/vango-go/vango/el"
	"github.com/vango-go/vango/setup"
)

func App(p vango.NoProps) vango.Component {
	return vango.Setup(p, func(s vango.SetupCtx[vango.NoProps]) vango.RenderFn {
		threads := setup.Signal(&s, []domain.OrchestrationThread{})
		selectedThread := setup.Signal(&s, domain.ThreadId(""))

		snapshotResource := setup.Resource(&s, func(loadCtx context.Context) (*domain.OrchestrationReadModel, error) {
			ws, err := client.GetSharedClientCtx(loadCtx)
			if err != nil {
				return nil, err
			}
			return ws.GetSnapshot(loadCtx)
		})

		s.Effect(func() vango.Cleanup {
			if !snapshotResource.IsReady() {
				return nil
			}
			data := snapshotResource.Data()
			if data != nil {
				threads.Set(data.Threads)
				if len(data.Threads) > 0 {
					selectedThread.Set(data.Threads[0].ID)
				}
			}
			return nil
		})

		s.OnMount(func() vango.Cleanup {
			ws, err := client.GetSharedClient()
			if err != nil || ws == nil {
				return nil
			}

			stream, err := ws.SubscribeEvents(context.Background())
			if err != nil {
				return nil
			}

			return vango.Subscribe(stream, func(evt domain.OrchestrationEvent) {
				if evt.Type == domain.EventTypeThreadMessageSent && evt.Message != nil {
					threads.Update(func(cur []domain.OrchestrationThread) []domain.OrchestrationThread {
						next := append([]domain.OrchestrationThread(nil), cur...)
						for i, t := range next {
							if t.ID == evt.ThreadId {
								next[i].Messages = append(next[i].Messages, *evt.Message)
							}
						}
						return next
					})
				}
			})
		})

		return func() *vango.VNode {
			return snapshotResource.Match(
				vango.OnLoadingOrPending(func() *vango.VNode {
					return Div(Class("p-8"), Text("Loading UI state from Node backend..."))
				}),
				vango.OnError(func(err error) *vango.VNode {
					return Div(Class("p-8 text-red-500"), Text("Error: "+err.Error()))
				}),
				vango.OnReady(func(_ *domain.OrchestrationReadModel) *vango.VNode {
					thrs := threads.Get()
					selTh := selectedThread.Get()
					var th *domain.OrchestrationThread
					for _, t := range thrs {
						if t.ID == selTh {
							tCopy := t
							th = &tCopy
							break
						}
					}

					return Div(
						Class("h-screen w-full flex overflow-hidden bg-white text-gray-900 font-sans"),
						Sidebar(SidebarProps{
							Threads:          thrs,
							SelectedThreadId: selTh,
							OnSelect:         selectedThread.Set,
						}),
						Div(
							Class("flex-1 flex flex-col min-w-0 bg-white shadow-[-4px_0_12px_rgba(0,0,0,0.03)]"),
							ChatArea(ChatProps{
								Thread: th,
							}),
						),
					)
				}),
			)
		}
	})
}
