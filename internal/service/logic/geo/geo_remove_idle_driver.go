package geo

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/frame/g"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/service/dto"
)

// RemoveIdleDriver 移除空闲司机
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//   - in.RegionID: 区域编号
//
// 返回:
//   - out: 无
//   - err: 错误
func (*Geo) RemoveIdleDriver(ctx context.Context, in *dto.GeoRemoveIdleDriverIn) (out *dto.GeoRemoveIdleDriverOut, err error) {
	key := fmt.Sprintf(constant.GeoIdleDriverKeyFormat, g.Server().GetName(), in.RegionID)

	if _, err = g.Redis().GetAdapter().GroupSortedSet().ZRem(ctx, key, in.DriverID); err != nil {
		return
	}

	return &dto.GeoRemoveIdleDriverOut{}, nil
}
