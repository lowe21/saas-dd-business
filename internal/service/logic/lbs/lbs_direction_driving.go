package lbs

import (
	"context"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/sdk/lbs"
	"saas-dd-business/internal/service/dto"
)

// DirectionDriving 驾车路线规划
//
// 参数:
//   - ctx: 上下文
//   - in.OriginLongitude: 出发地经度
//   - in.OriginLatitude: 出发地纬度
//   - in.DestinationLongitude: 目的地经度
//   - in.DestinationLatitude: 目的地纬度
//   - in.Policy: 策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
//
// 返回:
//   - out.Distance: 距离；单位：公里
//   - out.Duration: 时长；单位：分钟
//   - out.Steps: 路段
//   - err: 错误
func (l *LBS) DirectionDriving(ctx context.Context, in *dto.LBSDirectionDrivingIn) (out *dto.LBSDirectionDrivingOut, err error) {
	key := fmt.Sprintf("%s:%s:%.5f,%.5f;%.5f,%.5f#%s", g.Server().GetName(), constant.LbsDirectionDrivingKey, in.OriginLongitude, in.OriginLatitude, in.DestinationLongitude, in.DestinationLatitude, in.Policy)

	value, err := model.Cache[po.Cache](ctx, dao.Cache).GetOrSetFuncLock(ctx, key, func(ctx context.Context) (value any, err error) {
		instance, err := lbs.Instance()
		if err != nil {
			return
		}

		result, err := instance.DirectionDriving(ctx, &lbs.DirectionDrivingParam{
			OriginLongitude:      in.OriginLongitude,
			OriginLatitude:       in.OriginLatitude,
			DestinationLongitude: in.DestinationLongitude,
			DestinationLatitude:  in.DestinationLatitude,
			Policy:               in.Policy,
		})
		if err != nil || len(result.Routes) == 0 {
			return
		}

		return result.Routes[0], nil
	}, time.Minute)
	if err != nil {
		return
	}
	if value == nil || value.IsEmpty() {
		err = errcode.New(errcode.ErrBusinessFailed, "驾车路线规划失败")
		return
	}

	route := &lbs.DirectionDrivingRoute{}
	if err = value.Scan(route); err != nil {
		return
	}
	steps := make([]*dto.LBSDirectionDrivingStep, len(route.Steps))

	for i, step := range route.Steps {
		polyline := make([]*dto.LBSDirectionDrivingPoint, len(step.Polyline))
		for j, point := range step.Polyline {
			polyline[j] = &dto.LBSDirectionDrivingPoint{
				Longitude: point.Longitude,
				Latitude:  point.Latitude,
			}
		}
		steps[i] = &dto.LBSDirectionDrivingStep{
			Distance: step.Distance,
			Duration: step.Duration,
			Polyline: polyline,
		}
	}

	return &dto.LBSDirectionDrivingOut{
		Distance: route.Distance,
		Duration: route.Duration,
		Steps:    steps,
	}, nil
}
