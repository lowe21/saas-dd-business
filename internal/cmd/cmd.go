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
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

var Main = gcmd.Command{
	Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
		// coords := [][]float64{
		// 	{125.31311801768265, 43.90878505500616},
		// 	{125.34111457618917, 43.90938416085218},
		// 	{125.35137073916053, 43.907786530846145},
		// 	{125.35552864243891, 43.901395595714646},
		// 	{125.36384445111094, 43.89640219981785},
		// 	{125.366339192655, 43.89200766283041},
		// 	{125.36523041816531, 43.88062031316123},
		// 	{125.36467603726601, 43.857839081731065},
		// 	{125.36523041816531, 43.84244682966801},
		// 	{125.36467603726601, 43.83344952679666},
		// 	{125.34915319018114, 43.83264969722256},
		// 	{125.33030402280042, 43.83264969722256},
		// 	{125.30923730644031, 43.832849654095234},
		// 	{125.28151794631538, 43.83224977841565},
		// 	{125.27569687284176, 43.83564899217264},
		// 	{125.27015300885444, 43.840847410144086},
		// 	{125.26294597255685, 43.84924390182455},
		// 	{125.26183719806727, 43.852442252344325},
		// 	{125.26765826308008, 43.857839081731065},
		// 	{125.2726477503985, 43.86183641879829},
		// 	{125.28290391336975, 43.86943062089125},
		// 	{125.28567584959376, 43.87462609646189},
		// 	{125.2901109475522, 43.8810199057864},
		// 	{125.29482323807542, 43.88821212351605},
		// 	{125.30230746693792, 43.89800013078644},
		// 	{125.30701975851866, 43.903592556816726},
		// 	{125.31311801768265, 43.90878505500616},
		// 	{125.31311801768265, 43.90878505500616},
		// }

		// g.Dump(model.InsertOne[po.Region](ctx, dao.Region, &do.Region{
		// 	RegionId:    util.Unique(),
		// 	RegionCode:  "220100",
		// 	RegionName:  "长春市",
		// 	RegionFence: model.PolygonRaw(coords),
		// 	Status:      true,
		// }))
		// g.Dump(model.UpdateOne[po.Region](ctx, dao.Region, &do.Region{
		// 	RegionFence: model.PolygonRaw(coords),
		// }, model.WithUK(
		// 	dao.Region.RegionId, "263021358434207106",
		// )))

		// g.Dump(model.FindOne[po.Region](ctx, dao.Region, model.WithUK(
		// 	dao.Region.RegionId, "263021358434207106",
		// )))

		// g.Dump(service.Region().Location(ctx, &dto.RegionLocationIn{
		// 	Longitude: 125.323624,
		// 	Latitude:  43.816954,
		// 	// Longitude: 125.308966,
		// 	// Latitude:  43.853685,
		// }))

		// g.Dump(service.Geo().SetIdleDriver(ctx, &dto.GeoSetIdleDriverIn{
		// 	Longitude: 125.321900,
		// 	Latitude:  43.820370,
		// 	DriverID:  "123456789",
		// }))

		g.Dump(service.Billing().Estimate(ctx, &dto.BillingEstimateIn{
			OriginAddress:        "长春市人民政府",
			OriginLongitude:      125.323664,
			OriginLatitude:       43.816985,
			DestinationAddress:   "长春龙嘉国际机场",
			DestinationLongitude: 125.695422,
			DestinationLatitude:  43.997282,
		}))

		// g.Dump(service.API().PublicNearbyDriver(ctx, &dto.APIPublicNearbyDriverIn{
		// 	Longitude: 125.32357,
		// 	Latitude:  43.81602,
		// }))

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
