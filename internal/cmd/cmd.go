package cmd

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcmd"

	"github.com/lowe21/lxv/common"
	"github.com/lowe21/lxv/middleware"
	"github.com/lowe21/lxv/pkg/jwt"

	_ "saas-dd-business/internal/imports"
)

var Main = gcmd.Command{
	Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
		server := g.Server()
		server.Use(ghttp.MiddlewareCORS, middleware.APIRequest(
			func(ctx context.Context, token string, leeway bool) (payload *jwt.Payload, err error) {
				return
			},
			func(ctx context.Context, payload *jwt.Payload, permission string, rootOnly bool) (err error) {
				return
			},
			func(ctx context.Context, req *common.APIReq) (err error) {
				return
			},
		), middleware.APIResponse)
		server.Run()

		return
	},
}
