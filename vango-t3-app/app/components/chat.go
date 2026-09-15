package components

import (
	"context"

	"github.com/pingdotgg/t3code-vango/internal/domain"
	"github.com/pingdotgg/t3code-vango/internal/orchestration"
	"github.com/vango-go/vango"
	. "github.com/vango-go/vango/el"
	"github.com/vango-go/vango/setup"
)

type ChatProps struct {
	Thread *domain.OrchestrationThread
}

func ChatArea(p ChatProps) vango.Component {
	return vango.Setup(p, func(s vango.SetupCtx[ChatProps]) vango.RenderFn {
		props := s.Props()
		composerInput := setup.Signal(&s, "")

		submitAction := setup.Action(&s,
			func(ctx context.Context, text string) (struct{}, error) {
				if text == "" {
					return struct{}{}, nil
				}
				orch, err := orchestration.GetSharedOrchestrator()
				if err != nil {
					return struct{}{}, err
				}

				thread := props.Peek().Thread
				if thread == nil {
					return struct{}{}, nil
				}

				cmd := domain.ClientThreadTurnStartCommand{
					Type:      "thread.turn.start",
					CommandId: domain.CommandId(orchestration.GenerateId("cmd_")),
					ThreadId:  thread.ID,
					Message: domain.ClientThreadTurnStartCommandMessage{
						MessageId:   domain.MessageId(orchestration.GenerateId("msg_")),
						Role:        "user",
						Text:        text,
						Attachments: []interface{}{},
					},
				}

				return struct{}{}, orch.DispatchCommand(ctx, cmd)
			},
			vango.DropWhileRunning(),
		)

		s.Effect(func() vango.Cleanup {
			if submitAction.IsSuccess() {
				composerInput.Set("")
				submitAction.Reset()
			}
			return nil
		})

		return func() *vango.VNode {
			pr := props.Get()
			if pr.Thread == nil {
				return Div(
					Class("flex-1 flex items-center justify-center text-gray-400"),
					Text("Select a thread to start chatting"),
				)
			}

			return Div(
				Class("flex-1 flex flex-col bg-white"),
				Header(
					Class("border-b px-6 py-4 flex items-center justify-between"),
					H2(Class("text-lg font-semibold"), Text(pr.Thread.Title)),
					Span(Class("text-sm text-gray-500"), Text(string(pr.Thread.ModelSelection))),
				),
				Div(
					Class("flex-1 overflow-y-auto p-6 space-y-4"),
					RangeKeyed(pr.Thread.Messages,
						func(msg domain.OrchestrationMessage) any { return string(msg.ID) },
						func(msg domain.OrchestrationMessage) *vango.VNode {
							bgClass := "bg-gray-50 border border-gray-100"
							if msg.Role == "user" {
								bgClass = "bg-blue-50 border border-blue-100 ml-8"
							} else {
								bgClass = "bg-gray-50 border border-gray-100 mr-8"
							}
							return Div(
								Class("p-4 rounded-lg " + bgClass),
								P(Class("text-sm text-gray-500 capitalize"), Text(string(msg.Role))),
								P(Class("mt-1 text-gray-800 whitespace-pre-wrap"), Text(msg.Text)),
							)
						},
					),
				),
				Div(
					Class("p-4 border-t bg-gray-50"),
					Div(
						Class("max-w-4xl mx-auto relative"),
						Textarea(
							Class("w-full resize-none rounded-lg border border-gray-300 p-4 pr-24 focus:ring-2 focus:ring-blue-500 focus:border-transparent outline-none"),
							Placeholder("Ask T3 Code anything..."),
							Value(composerInput.Get()),
							OnInput(composerInput.Set),
						),
						Button(
							Class("absolute right-2 bottom-2 px-4 py-2 bg-blue-500 text-white rounded-md hover:bg-blue-600 disabled:opacity-50"),
							Disabled(submitAction.IsRunning()),
							OnClick(func() {
								submitAction.Run(composerInput.Get())
							}),
							Text("Send"),
						),
					),
				),
			)
		}
	})
}
