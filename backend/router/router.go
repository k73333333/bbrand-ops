package router

import (
	"bbrand-backend/api"
	"bbrand-backend/middleware"
	"github.com/gogf/gf/v2/net/ghttp"
)

func Register(s *ghttp.Server) {
	s.Group("/api", func(group *ghttp.RouterGroup) {
		group.Middleware(middleware.CORS)
		
		group.Group("/auth", func(group *ghttp.RouterGroup) {
			group.POST("/login", api.Auth.Login)
			group.POST("/register", api.Auth.Register)
			group.POST("/logout", api.Auth.Logout)
			group.POST("/refresh", api.Auth.RefreshToken)
		})
		
		group.Group("/admin", func(group *ghttp.RouterGroup) {
			group.Middleware(middleware.JWTAuth)
			
			group.Group("/user", func(group *ghttp.RouterGroup) {
				group.GET("/list", api.User.List)
				group.GET("/info/:id", api.User.Info)
				group.POST("/create", api.User.Create)
				group.PUT("/update/:id", api.User.Update)
				group.DELETE("/delete/:id", api.User.Delete)
				group.POST("/role/:id", api.User.AssignRole)
			})
			
			group.Group("/role", func(group *ghttp.RouterGroup) {
				group.GET("/list", api.Role.List)
				group.GET("/info/:id", api.Role.Info)
				group.POST("/create", api.Role.Create)
				group.PUT("/update/:id", api.Role.Update)
				group.DELETE("/delete/:id", api.Role.Delete)
			})
			
			group.Group("/menu", func(group *ghttp.RouterGroup) {
				group.GET("/tree", api.Menu.Tree)
				group.GET("/list", api.Menu.List)
				group.GET("/info/:id", api.Menu.Info)
				group.POST("/create", api.Menu.Create)
				group.PUT("/update/:id", api.Menu.Update)
				group.DELETE("/delete/:id", api.Menu.Delete)
			})
			
			group.Group("/stats", func(group *ghttp.RouterGroup) {
				group.GET("/overview", api.Stats.Overview)
				group.GET("/user", api.Stats.UserStats)
				group.GET("/access", api.Stats.AccessStats)
			})
		})
		
		group.Group("/log", func(group *ghttp.RouterGroup) {
			group.POST("/record", api.Log.Record)
		})
	})
}
