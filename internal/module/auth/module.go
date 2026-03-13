package auth

import (
	"aidoc-backend/internal/app"
	authhandler "aidoc-backend/internal/transport/http/handler/v1/auth"

	"github.com/gin-gonic/gin"
)

type Module struct{ handler *authhandler.AuthHandler }

func newModule(ctx *app.Context) app.Module {
	h := authhandler.NewAuthHandler(ctx.Auth)
	return &Module{handler: h}
}

func (m *Module) Register(engine *gin.Engine, api *gin.RouterGroup, ctx *app.Context) {
	g := api.Group("/auth")
	g.POST("/login", m.handler.Login)
	g.POST("/logout", m.handler.Logout)
	g.POST("/refresh", m.handler.Refresh)
	g.GET("/me", m.handler.Me)
	g.GET("/userinfo", m.handler.UserInfo)
	g.POST("/users", m.handler.UsersCreate)
	g.PUT("/users/:id", m.handler.UsersUpdate)
	g.DELETE("/users/:id", m.handler.UsersDelete)
	g.GET("/users", m.handler.UsersList)
}

func init() {
	app.RegisterFactory(newModule)
}
