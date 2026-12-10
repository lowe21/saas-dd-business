package order

import (
	"context"

	"github.com/redis/go-redis/v9"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

var orderTrackRecoverScript = redis.NewScript(`
if redis.call('EXISTS', KEYS[1]) == 1 then
    return 0
end

local drivingMileage = ARGV[3] or '0'
local lastLongitude = ARGV[4] or '0'
local lastLatitude = ARGV[5] or '0'
local lastTimestamp = tonumber(ARGV[6] or '0')
local recoveryTimestamp = tonumber(ARGV[7])

local checkpoint = redis.call('HMGET', KEYS[3], 'driving_mileage', 'last_longitude', 'last_latitude', 'last_timestamp')
local checkpointTimestamp = tonumber(checkpoint[4] or '0')
if checkpointTimestamp > lastTimestamp and checkpointTimestamp <= recoveryTimestamp then
	drivingMileage = checkpoint[1] or drivingMileage
	lastLongitude = checkpoint[2] or lastLongitude
	lastLatitude = checkpoint[3] or lastLatitude
    lastTimestamp = checkpointTimestamp
end

local points = redis.call('ZREVRANGEBYSCORE', KEYS[2], recoveryTimestamp, '(' .. lastTimestamp, 'LIMIT', 0, 100)
for _, item in ipairs(points) do
    local ok, point = pcall(cjson.decode, item)
    if ok and type(point) == 'table' then
		local pointMileage = tonumber(point.driving_mileage)
		local pointLongitude = tonumber(point.longitude)
		local pointLatitude = tonumber(point.latitude)
        local pointTimestamp = tonumber(point.timestamp)
		if pointMileage and pointTimestamp and pointLongitude and pointLatitude and pointTimestamp > lastTimestamp and pointTimestamp <= recoveryTimestamp then
			drivingMileage = pointMileage
			lastLongitude = pointLongitude
			lastLatitude = pointLatitude
			lastTimestamp = pointTimestamp
			break
		end
    end
end

redis.call('HSET', KEYS[1], 'driver_id', ARGV[1], 'driving_timestamp', ARGV[2], 'driving_mileage', drivingMileage, 'last_longitude', lastLongitude, 'last_latitude', lastLatitude, 'last_timestamp', lastTimestamp, 'finalized', 0)
redis.call('EXPIRE', KEYS[1], tonumber(ARGV[8]))

if lastTimestamp > tonumber(redis.call('HGET', KEYS[3], 'last_timestamp') or '0') then
	redis.call('HSET', KEYS[3], 'driving_mileage', drivingMileage, 'last_longitude', lastLongitude, 'last_latitude', lastLatitude, 'last_timestamp', lastTimestamp)
end
redis.call('EXPIRE', KEYS[3], tonumber(ARGV[8]))
return 1
`)

// TrackRecovery 恢复订单轨迹
//
// 参数:
//   - ctx: 上下文
//   - in.OrderID: 订单编号
//   - in.DriverID: 司机编号
//   - in.Longitude: 经度
//   - in.Latitude: 纬度
//   - in.Timestamp: 时间戳；单位：毫秒
//   - in.RecoveryAt: 恢复时间
//
// 返回:
//   - out.IsReady: 是否就绪；true=是，false=否
//   - err: 错误
func (o *Order) TrackRecovery(ctx context.Context, in *dto.OrderTrackRecoveryIn) (out *dto.OrderTrackRecoveryOut, err error) {
	defer func() {
		if err == nil && out == nil {
			out = &dto.OrderTrackRecoveryOut{}
		}
	}()

	orderInfoOut, err := service.Order().InfoOrNil(ctx, &dto.OrderInfoIn{
		OrderID: in.OrderID,
	})
	if err != nil || orderInfoOut == nil {
		return
	}
	if orderInfoOut.DriverID != in.DriverID || orderInfoOut.Status != constant.OrderStatusDriving || orderInfoOut.DrivingAt.IsZero() {
		return
	}

	drivingTimestamp := orderInfoOut.DrivingAt.TimestampMilli()
	recoveryTimestamp := in.RecoveryAt.TimestampMilli()
	if recoveryTimestamp < drivingTimestamp {
		return
	}

	drivingMileage := float64(0)
	lastLongitude := float64(0)
	lastLatitude := float64(0)
	lastTimestamp := int64(0)

	if err = model.Transaction[po.OrderTrack](ctx, dao.OrderTrack, func(ctx context.Context, _ gdb.TX) (err error) {
		drivingMileage, err = model.Sum[po.OrderTrack](ctx, dao.OrderTrack, model.WithCondition(gdb.Map{
			dao.OrderTrack.OrderId:                   in.OrderID,
			model.WhereGTE(dao.OrderTrack.Timestamp): drivingTimestamp,
			model.WhereLTE(dao.OrderTrack.Timestamp): recoveryTimestamp,
		}), model.WithColumn(dao.OrderTrack.Distance))
		if err != nil {
			return
		}

		entities, err := model.FindAll[po.OrderTrack](ctx, dao.OrderTrack, model.WithFields(
			dao.OrderTrack.Longitude, dao.OrderTrack.Latitude, dao.OrderTrack.Timestamp,
		), model.WithCondition(gdb.Map{
			dao.OrderTrack.OrderId:                   in.OrderID,
			model.WhereGTE(dao.OrderTrack.Timestamp): drivingTimestamp,
			model.WhereLTE(dao.OrderTrack.Timestamp): recoveryTimestamp,
		}), model.WithOrder(
			dao.OrderTrack.Timestamp, model.Desc,
		), model.WithLimit(1))
		if err != nil {
			return
		}
		if len(entities) > 0 {
			lastLongitude = entities[0].Longitude
			lastLatitude = entities[0].Latitude
			lastTimestamp = entities[0].Timestamp
		}
		return
	}); err != nil {
		return
	}

	key := g.Server().GetName() + ":" + constant.OrderTrackKey + ":{" + in.OrderID + "}"

	if err = orderTrackRecoverScript.Run(ctx, g.Redis().GetAdapter().Client().(redis.UniversalClient), []string{
		key + ":state",
		key + ":points",
		key + ":checkpoint",
	}, in.DriverID, drivingTimestamp, drivingMileage, lastLongitude, lastLatitude, lastTimestamp, recoveryTimestamp, int64(constant.OrderTrackTTL.Seconds())).Err(); err != nil {
		return
	}

	return &dto.OrderTrackRecoveryOut{
		IsReady: true,
	}, nil
}
