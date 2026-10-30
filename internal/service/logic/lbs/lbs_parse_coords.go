package lbs

import (
	"context"
	"fmt"
	"time"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/sdk/lbs"
	"saas-dd-business/internal/service/dto"
)

// ParseCoords 位置服务解析坐标
//
// 参数:
//   - ctx: 上下文
//   - in.Longitude: 经度
//   - in.Latitude: 纬度
//
// 返回:
//   - out.AdCode: 行政区划编码
//   - out.Address: 地址
//   - err: 错误
func (l *LBS) ParseCoords(ctx context.Context, in *dto.LBSParseCoordsIn) (out *dto.LBSParseCoordsOut, err error) {
	key := fmt.Sprintf("%s:%.5f:%.5f", constant.LbsParseCoordsKey, in.Longitude, in.Latitude)
	cache := model.Cache[po.Region](ctx, dao.Region)

	data, err := cache.GetOrSetFuncLock(ctx, key, func(ctx context.Context) (value any, err error) {
		instance, err := lbs.Instance()
		if err != nil {
			return
		}
		return instance.ParseCoords(ctx, &lbs.ParseCoordsReq{
			Longitude: in.Longitude,
			Latitude:  in.Latitude,
		})
	}, time.Hour)
	if err != nil {
		return
	}
	if data == nil || data.IsNil() {
		err = errcode.New(errcode.ErrValidationFailed, "位置解析失败")
		return
	}

	res := &lbs.ParseCoordsRes{}
	if err = data.Scan(res); err != nil {
		return
	}

	return &dto.LBSParseCoordsOut{
		AdCode:  res.AdCode,
		Address: res.Address,
	}, nil
}
