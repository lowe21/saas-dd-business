package driver

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/errcode"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// GetLocation 获取司机定位
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//
// 返回:
//   - out.Longitude: 经度
//   - out.Latitude: 纬度
//   - err: 错误
func (d *Driver) GetLocation(ctx context.Context, in *dto.DriverGetLocationIn) (out *dto.DriverGetLocationOut, err error) {
	driverGetLocationOut, err := service.Driver().GetLocationOrNil(ctx, in)
	if err != nil {
		return
	}
	if driverGetLocationOut == nil {
		err = errcode.New(errcode.ErrValidationFailed, "司机定位不存在")
		return
	}

	return driverGetLocationOut, nil
}

// GetLocationOrNil 获取司机定位，不存在则返回nil
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//
// 返回:
//   - out.Longitude: 经度
//   - out.Latitude: 纬度
//   - err: 错误
func (d *Driver) GetLocationOrNil(ctx context.Context, in *dto.DriverGetLocationIn) (out *dto.DriverGetLocationOut, err error) {
	key := constant.DriverLocationKey + ":" + in.DriverID

	values, err := g.Redis().HMGet(ctx, key, "longitude", "latitude")
	if err != nil || len(values) != 2 || values[0].IsNil() || values[1].IsNil() {
		return
	}

	return &dto.DriverGetLocationOut{
		Longitude: values[0].Float64(),
		Latitude:  values[1].Float64(),
	}, nil
}
