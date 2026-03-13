package harbor

import (
	"aidoc-backend/internal/app"
)

func init() {
	app.RegisterFactory(func(ctx *app.Context) app.Module {
		return NewModule(ctx)
	})
}
