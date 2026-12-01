package driver

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/service/dto"
)

const setLocationScript = `
local timestamp = redis.call('HGET', KEYS[1], 'timestamp')
if timestamp and tonumber(ARGV[3]) <= tonumber(timestamp) then
    return 0
end
redis.call('HSET', KEYS[1], 'longitude', ARGV[1], 'latitude', ARGV[2], 'timestamp', ARGV[3])
redis.call('EXPIRE', KEYS[1], ARGV[4])
return 1
`

// SetLocation 设置司机定位
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//   - in.Longitude: 经度
//   - in.Latitude: 纬度
//   - in.Timestamp: 时间戳；单位：毫秒
//
// 返回:
//   - out: 无
//   - err: 错误
func (d *Driver) SetLocation(ctx context.Context, in *dto.DriverSetLocationIn) (out *dto.DriverSetLocationOut, err error) {
	key := g.Server().GetName() + ":" + constant.DriverLocationKey + ":" + in.DriverID

	if _, err = g.Redis().Eval(ctx, setLocationScript, 1, []string{key}, []any{
		in.Longitude,
		in.Latitude,
		in.Timestamp,
		int64(constant.DriverLocationTTL.Seconds()),
	}); err != nil {
		return
	}

	return &dto.DriverSetLocationOut{}, nil
}
