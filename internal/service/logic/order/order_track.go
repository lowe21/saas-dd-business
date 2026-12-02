package order

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

const orderTrackScript = `
local state = KEYS[1]
local points = KEYS[2]
local longitude = tonumber(ARGV[1])
local latitude = tonumber(ARGV[2])
local timestamp = tonumber(ARGV[3])
local maxGap = tonumber(ARGV[4])
local maxFuture = tonumber(ARGV[5])
local maxSpeed = tonumber(ARGV[6])
local ttl = tonumber(ARGV[7])
local now = redis.call('TIME')
local nowMilliseconds = tonumber(now[1]) * 1000 + math.floor(tonumber(now[2]) / 1000)
if not timestamp or timestamp <= 0 or timestamp > nowMilliseconds + maxFuture then
    return 0
end

if redis.call('EXISTS', state) == 0 then
    if not ARGV[9] then
        return -1
    end
    redis.call('HSET', state, 'driver_id', ARGV[8], 'driving_at', ARGV[9], 'driving_mileage', ARGV[10] or '0', 'last_longitude', ARGV[11] or '0', 'last_latitude', ARGV[12] or '0', 'last_timestamp', ARGV[13] or '0', 'finalized', 0)
    redis.call('EXPIRE', state, ttl)
end
if redis.call('HGET', state, 'driver_id') ~= ARGV[8] then
    return 0
end
if redis.call('HGET', state, 'finalized') == '1' then
    return 1
end
local drivingAt = tonumber(redis.call('HGET', state, 'driving_at'))
if timestamp < drivingAt then
    return 1
end
local prevTimestamp = tonumber(redis.call('HGET', state, 'last_timestamp') or '0')
if timestamp <= prevTimestamp then
    return 1
end

local distance = 0
if prevTimestamp > 0 then
    local seconds = (timestamp - prevTimestamp) / 1000
    if seconds <= maxGap then
        local prevLongitude = tonumber(redis.call('HGET', state, 'last_longitude'))
        local prevLatitude = tonumber(redis.call('HGET', state, 'last_latitude'))
        local radians = math.pi / 180
        local dLon = (longitude - prevLongitude) * radians
        local dLat = (latitude - prevLatitude) * radians
        local a = math.cos(latitude * radians) * math.cos(prevLatitude * radians) * math.sin(dLon / 2) * math.sin(dLon / 2) + math.sin(dLat / 2) * math.sin(dLat / 2)
        distance = 6371000 * 2 * math.asin(math.sqrt(math.min(1, a)))
        if distance / seconds > maxSpeed then
            return 1
        end
    end
end

local mileage = tonumber(redis.call('HGET', state, 'driving_mileage') or '0')
mileage = mileage + distance
local duration = math.max(0, math.floor((nowMilliseconds - drivingAt) / 1000))
redis.call('HSET', state, 'driving_mileage', string.format('%.2f', mileage), 'driving_duration', duration, 'last_longitude', longitude, 'last_latitude', latitude, 'last_timestamp', timestamp)
redis.call('ZADD', points, timestamp, cjson.encode({timestamp = timestamp, longitude = longitude, latitude = latitude}))
redis.call('EXPIRE', state, ttl)
redis.call('EXPIRE', points, ttl)
return 1
`

// Track 订单轨迹
//
// 参数:
//   - ctx: 上下文
//   - in.OrderID: 订单编号
//   - in.DriverID: 司机编号
//   - in.Longitude: 经度
//   - in.Latitude: 纬度
//   - in.Timestamp: 时间戳；单位：毫秒
//
// 返回:
// - out: 无
// - err: 错误
func (o *Order) Track(ctx context.Context, in *dto.OrderTrackIn) (out *dto.OrderTrackOut, err error) {
	defer func() {
		if err == nil && out == nil {
			out = &dto.OrderTrackOut{}
		}
	}()

	stateKey := g.Server().GetName() + ":" + constant.OrderTrackKey + ":{" + in.OrderID + "}:state"
	pointsKey := g.Server().GetName() + ":" + constant.OrderTrackKey + ":{" + in.OrderID + "}:points"

	result, err := g.Redis().Eval(ctx, orderTrackScript, 2, []string{stateKey, pointsKey}, []any{
		in.Longitude, in.Latitude, in.Timestamp,
		constant.OrderTrackMaxGap.Seconds(), constant.OrderTrackMaxFuture.Milliseconds(), constant.OrderTrackMaxSpeed,
		int(constant.OrderTrackTTL.Seconds()),
		in.DriverID,
	})
	if err != nil || result.Int() >= 0 {
		return
	}

	orderInfoOut, err := service.Order().Info(ctx, &dto.OrderInfoIn{
		OrderID: in.OrderID,
	})
	if err != nil || orderInfoOut.DriverID != in.DriverID || orderInfoOut.Status != constant.OrderStatusDriving {
		return
	}

	orderBillInfoOut, err := service.Order().BillingInfo(ctx, &dto.OrderBillingInfoIn{
		OrderID: in.OrderID,
	})
	if err != nil {
		return
	}

	entities, err := model.FindAll[po.OrderTrack](ctx, dao.OrderTrack, model.WithFields(
		dao.OrderTrack.Longitude, dao.OrderTrack.Latitude, dao.OrderTrack.Timestamp,
	), model.WithCondition(gdb.Map{
		dao.OrderTrack.OrderId: in.OrderID,
	}), model.WithOrder(
		dao.OrderTrack.Timestamp, model.Desc,
	), model.WithLimit(1))
	if err != nil {
		return
	}

	args := []any{
		in.Longitude, in.Latitude, in.Timestamp,
		constant.OrderTrackMaxGap.Seconds(), constant.OrderTrackMaxFuture.Milliseconds(), constant.OrderTrackMaxSpeed,
		int64(constant.OrderTrackTTL.Seconds()),
		in.DriverID, orderInfoOut.DrivingAt.TimestampMilli(), orderBillInfoOut.DrivingMileage,
	}
	if len(entities) > 0 {
		args = append(args, entities[0].Longitude, entities[0].Latitude, entities[0].Timestamp)
	}

	result, err = g.Redis().Eval(ctx, orderTrackScript, 2, []string{stateKey, pointsKey}, args)
	if err != nil {
		return
	}
	if result.Int() < 0 {
		err = errcode.ErrOperationFailed
		return
	}

	return &dto.OrderTrackOut{}, nil
}
