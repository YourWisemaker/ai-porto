package routes

import (
	"github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/http/middleware"

	"goravel/app/facades"
	"goravel/app/http/controllers"
)

func Web() {
	cvController := controllers.NewCVController()
	facades.Route().Get("/", cvController.Page)
	facades.Route().Get("/cv.md", cvController.Markdown)

	facades.Route().Static("public", "./public")

	// Health check for deploys: confirms the app can reach the database.
	facades.Route().Get("/up", func(ctx http.Context) http.Response {
		db, err := facades.Orm().DB()
		if err == nil {
			err = db.PingContext(ctx.Context())
		}
		if err != nil {
			facades.Log().Error("up: database unreachable: ", err)
			return ctx.Response().Json(http.StatusServiceUnavailable, http.Json{"db": "down"})
		}

		return ctx.Response().Success().Json(http.Json{"db": "ok"})
	})

	facades.Route().Middleware(middleware.Throttle("chat")).Post("/api/chat", controllers.NewChatController().Store)
}
