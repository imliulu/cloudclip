package cmd

import (
	"cloudclip/internal/controller/room"
	"cloudclip/internal/middleware"
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcmd"
)

var (
	Main = gcmd.Command{
		Name:  "main",
		Usage: "main",
		Brief: "start http server",
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			s := g.Server()

			s.Group("/", func(group *ghttp.RouterGroup) {
				group.Middleware(ghttp.MiddlewareHandlerResponse)
				group.Middleware(middleware.CORSAll)
				//group.Middleware(middleware.CORS)
				//group.Bind(
				////hello.NewV1(),
				//
				//)
				group.Group("/api/v1", func(group *ghttp.RouterGroup) {
					group.Group("/room", func(group *ghttp.RouterGroup) {
						group.Bind(
							room.NewV1())
					})
				})
			})
			s.Run()
			return nil
		},
	}
)
