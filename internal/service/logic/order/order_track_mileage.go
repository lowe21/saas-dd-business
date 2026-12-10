package order

import (
	"context"

	"github.com/redis/go-redis/v9"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service/dto"
)

var orderTrackMileageScript = redis.NewScript(`
local startAt = tonumber(ARGV[1])
local endAt = tonumber(ARGV[2])

local state = redis.call('HMGET', KEYS[1], 'driving_mileage', 'last_timestamp', 'driving_timestamp')
local stateMileage = tonumber(state[1])
local stateTimestamp = tonumber(state[2])
if stateMileage and tonumber(state[3]) == startAt and stateTimestamp and stateTimestamp >= startAt and stateTimestamp <= endAt then
    return {state[1], 1}
end

local trackMileage = 0
local checkpoint = redis.call('HMGET', KEYS[3], 'driving_mileage', 'last_timestamp')
local checkpointMileage = tonumber(checkpoint[1])
local checkpointTimestamp = tonumber(checkpoint[2])
if checkpointMileage and checkpointTimestamp and checkpointTimestamp >= startAt and checkpointTimestamp <= endAt then
    trackMileage = checkpointMileage
end

local points = redis.call('ZREVRANGEBYSCORE', KEYS[2], endAt, startAt, 'LIMIT', 0, 100)
for _, item in ipairs(points) do
    local ok, point = pcall(cjson.decode, item)
    if ok and type(point) == 'table' then
        local pointMileage = tonumber(point.driving_mileage)
        local pointTimestamp = tonumber(point.timestamp)
        if pointMileage and pointTimestamp and pointTimestamp >= startAt and pointTimestamp <= endAt then
            trackMileage = math.max(trackMileage, pointMileage)
            break
        end
    end
end

return {tostring(trackMileage), 0}
`)

// TrackMileage 订单轨迹里程
//
// 参数:
//   - ctx: 上下文
//   - in.OrderID: 订单编号
//   - in.DrivingAt: 行驶时间
//   - in.Now: 当前时间
//
// 返回:
//   - out.DrivingMileage: 行驶里程；单位：米
//   - err: 错误
func (o *Order) TrackMileage(ctx context.Context, in *dto.OrderTrackMileageIn) (out *dto.OrderTrackMileageOut, err error) {
	defer func() {
		if err == nil && out == nil {
			out = &dto.OrderTrackMileageOut{}
		}
	}()

	if in.DrivingAt.IsZero() || in.Now.Before(in.DrivingAt) {
		return
	}

	key := g.Server().GetName() + ":" + constant.OrderTrackKey + ":{" + in.OrderID + "}"

	values, err := orderTrackMileageScript.Run(ctx, g.Redis().GetAdapter().Client().(redis.UniversalClient), []string{
		key + ":state",
		key + ":points",
		key + ":checkpoint",
	}, in.DrivingAt.TimestampMilli(), in.Now.TimestampMilli()).Slice()
	if err != nil {
		return
	}

	drivingMileage, ok := gconv.Float64(values[0]), gconv.Bool(values[1])
	if !ok {
		distance, modErr := model.Sum[po.OrderTrack](ctx, dao.OrderTrack, model.WithCondition(gdb.Map{
			dao.OrderTrack.OrderId:                   in.OrderID,
			model.WhereGTE(dao.OrderTrack.Timestamp): in.DrivingAt.TimestampMilli(),
			model.WhereLTE(dao.OrderTrack.Timestamp): in.Now.TimestampMilli(),
		}), model.WithColumn(dao.OrderTrack.Distance))
		if modErr != nil {
			err = modErr
			return
		}
		drivingMileage = max(drivingMileage, distance)
	}

	return &dto.OrderTrackMileageOut{
		DrivingMileage: drivingMileage,
	}, nil
}
