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

// DirectionCycling 骑行路线规划
//
// 参数:
//   - ctx: 上下文
//   - in.OriginLongitude: 出发地经度
//   - in.OriginLatitude: 出发地纬度
//   - in.DestinationLongitude: 目的地经度
//   - in.DestinationLatitude: 目的地纬度
//
// 返回:
//   - out.Distance: 距离；单位：公里
//   - out.Duration: 时长；单位：分钟
//   - out.Steps: 路段
//   - err: 错误
func (l *LBS) DirectionCycling(ctx context.Context, in *dto.LBSDirectionCyclingIn) (out *dto.LBSDirectionCyclingOut, err error) {
	key := fmt.Sprintf("%s:%s:%.5f,%.5f;%.5f,%.5f", g.Server().GetName(), constant.LbsDirectionCyclingKey, in.OriginLongitude, in.OriginLatitude, in.DestinationLongitude, in.DestinationLatitude)

	value, err := model.Cache[po.Cache](ctx, dao.Cache).GetOrSetFuncLock(ctx, key, func(ctx context.Context) (value any, err error) {
		instance, err := lbs.Instance()
		if err != nil {
			return
		}

		result, err := instance.DirectionCycling(ctx, &lbs.DirectionCyclingParam{
			OriginLongitude:      in.OriginLongitude,
			OriginLatitude:       in.OriginLatitude,
			DestinationLongitude: in.DestinationLongitude,
			DestinationLatitude:  in.DestinationLatitude,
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
		err = errcode.New(errcode.ErrBusinessFailed, "骑行路线规划失败")
		return
	}

	route := &lbs.DirectionCyclingRoute{}
	if err = value.Scan(route); err != nil {
		return
	}
	steps := make([]*dto.LBSDirectionCyclingStep, len(route.Steps))

	for i, step := range route.Steps {
		polyline := make([]*dto.LBSDirectionCyclingPoint, len(step.Polyline))
		for j, point := range step.Polyline {
			polyline[j] = &dto.LBSDirectionCyclingPoint{
				Longitude: point.Longitude,
				Latitude:  point.Latitude,
			}
		}
		steps[i] = &dto.LBSDirectionCyclingStep{
			Distance: step.Distance,
			Polyline: polyline,
		}
	}

	return &dto.LBSDirectionCyclingOut{
		Distance: route.Distance,
		Duration: route.Duration,
		Steps:    steps,
	}, nil
}
