package lbs

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/gogf/gf/v2/util/gconv"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/sdk/lbs"
	"saas-dd-business/internal/service/dto"
)

// DirectionCycling 位置服务骑行路线规划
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
	key := fmt.Sprintf("%s:%.5f,%.5f;%.5f,%.5f", constant.LbsDirectionCyclingKey, in.OriginLongitude, in.OriginLatitude, in.DestinationLongitude, in.DestinationLatitude)

	data, err := model.Cache[po.Region](ctx, dao.Region).GetOrSetFuncLock(ctx, key, func(ctx context.Context) (value any, err error) {
		instance, err := lbs.Instance()
		if err != nil {
			return
		}
		res, err := instance.DirectionCycling(ctx, &lbs.DirectionCyclingReq{
			OriginLongitude:      in.OriginLongitude,
			OriginLatitude:       in.OriginLatitude,
			DestinationLongitude: in.DestinationLongitude,
			DestinationLatitude:  in.DestinationLatitude,
		})
		if err != nil || len(res.Routes) == 0 {
			return
		}
		return res.Routes[0], nil
	}, time.Minute)
	if err != nil {
		return
	}
	if data == nil || data.IsNil() {
		err = errcode.New(errcode.ErrBusinessFailed, "骑行路线规划失败")
		return
	}

	route := &lbs.DirectionCyclingRoute{}
	if err = data.Scan(route); err != nil {
		return
	}

	steps := make([]*dto.LBSDirectionCyclingStep, 0, len(route.Steps))
	if err = gconv.Scan(route.Steps, &steps); err != nil {
		return
	}

	return &dto.LBSDirectionCyclingOut{
		Distance: math.Ceil(route.Distance/1000*10) / 10,
		Duration: math.Ceil(route.Duration / time.Minute.Seconds()),
		Steps:    steps,
	}, nil
}
