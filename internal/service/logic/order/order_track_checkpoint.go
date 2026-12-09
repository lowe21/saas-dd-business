package order

import (
	"context"

	"github.com/redis/go-redis/v9"

	"github.com/gogf/gf/v2/frame/g"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/service/dto"
)

var orderTrackCheckpointScript = redis.NewScript(`
local checkpoint = KEYS[1]
local timestamp = tonumber(ARGV[4])
local prevTimestamp = tonumber(redis.call('HGET', checkpoint, 'last_timestamp') or '0')
if timestamp > prevTimestamp then
    redis.call('HSET', checkpoint, 'driving_mileage', ARGV[1], 'last_longitude', ARGV[2], 'last_latitude', ARGV[3], 'last_timestamp', ARGV[4])
end
redis.call('EXPIRE', checkpoint, tonumber(ARGV[5]))
return 1
`)

// TrackCheckpoint 订单轨迹检查点
//
// 参数:
//   - ctx: 上下文
//   - in.OrderID: 订单编号
//   - in.DrivingMileage: 行驶里程；单位：米
//   - in.Longitude: 经度
//   - in.Latitude: 纬度
//   - in.Timestamp: 时间戳；单位：毫秒
//
// 返回:
//   - out: 无
//   - err: 错误
func (o *Order) TrackCheckpoint(ctx context.Context, in *dto.OrderTrackCheckpointIn) (out *dto.OrderTrackCheckpointOut, err error) {
	key := g.Server().GetName() + ":" + constant.OrderTrackKey + ":{" + in.OrderID + "}:checkpoint"

	if err = orderTrackCheckpointScript.Run(ctx, g.Redis().GetAdapter().Client().(redis.UniversalClient), []string{key},
		in.DrivingMileage,
		in.Longitude,
		in.Latitude,
		in.Timestamp,
		int64(constant.OrderTrackTTL.Seconds()),
	).Err(); err != nil {
		return
	}

	return &dto.OrderTrackCheckpointOut{}, nil
}
