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

// ParseCoordinates 解析坐标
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
func (l *LBS) ParseCoordinates(ctx context.Context, in *dto.LBSParseCoordinatesIn) (out *dto.LBSParseCoordinatesOut, err error) {
	key := fmt.Sprintf("%s:%s:%.5f,%.5f", g.Server().GetName(), constant.LbsParseCoordinatesKey, in.Longitude, in.Latitude)

	value, err := model.Cache[po.Cache](ctx, dao.Cache).GetOrSetFuncLock(ctx, key, func(ctx context.Context) (value any, err error) {
		instance, err := lbs.Instance()
		if err != nil {
			return
		}

		return instance.ParseCoordinates(ctx, &lbs.ParseCoordinatesParam{
			Longitude: in.Longitude,
			Latitude:  in.Latitude,
		})
	}, time.Hour)
	if err != nil {
		return
	}
	if value == nil || value.IsEmpty() {
		err = errcode.New(errcode.ErrBusinessFailed, "解析坐标失败")
		return
	}

	result := &lbs.ParseCoordinatesResult{}
	if err = value.Scan(result); err != nil {
		return
	}

	return &dto.LBSParseCoordinatesOut{
		AdCode:  result.AdCode,
		Address: result.Address,
	}, nil
}
