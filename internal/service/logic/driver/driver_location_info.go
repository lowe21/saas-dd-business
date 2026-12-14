package driver

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/errcode"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// LocationInfo 司机位置信息
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//
// 返回:
//   - out.Longitude: 经度
//   - out.Latitude: 纬度
//   - err: 错误
func (d *Driver) LocationInfo(ctx context.Context, in *dto.DriverLocationInfoIn) (out *dto.DriverLocationInfoOut, err error) {
	out, err = service.Driver().LocationInfoOrNil(ctx, in)
	if err != nil {
		return
	}
	if out == nil {
		err = errcode.New(errcode.ErrNotFound, "司机位置不存在")
	}

	return
}

// LocationInfoOrNil 司机位置信息，不存在则返回nil
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//
// 返回:
//   - out.Longitude: 经度
//   - out.Latitude: 纬度
//   - err: 错误
func (d *Driver) LocationInfoOrNil(ctx context.Context, in *dto.DriverLocationInfoIn) (out *dto.DriverLocationInfoOut, err error) {
	luaLocationInfoOut, err := service.Lua().LocationInfo(ctx, &dto.LuaLocationInfoIn{
		Key: fmt.Sprintf(constant.DriverLocationKeyFormat, g.Server().GetName(), in.DriverID),
	})
	if err != nil {
		if errcode.Is(err, errcode.ErrNotFound) {
			err = nil
		}
		return
	}

	return &dto.DriverLocationInfoOut{
		Longitude: luaLocationInfoOut.Longitude,
		Latitude:  luaLocationInfoOut.Latitude,
	}, nil
}
