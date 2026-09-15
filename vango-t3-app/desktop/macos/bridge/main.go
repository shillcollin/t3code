package bridge

import (
	"github.com/pingdotgg/t3code-vango/app/routes"
	"github.com/vango-go/vango"
)

func Boot() (*vango.App, error) {
	app, err := vango.New(vango.Config{
		DevMode: false,
	})
	if err != nil {
		return nil, err
	}

	routes.Register(app)
	return app, nil
}
