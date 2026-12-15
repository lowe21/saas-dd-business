package lua

import (
	"context"

	"github.com/redis/go-redis/v9"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"

	"saas-dd-business/internal/service/dto"
)

var trackMileageScript = redis.NewScript(`
	local startTimestamp = tonumber(ARGV[1])
	local endTimestamp = tonumber(ARGV[2])
	local state = redis.call('HMGET', KEYS[1], 'mileage', 'last_timestamp', 'start_timestamp')
	local stateMileage = tonumber(state[1])
	local stateTimestamp = tonumber(state[2])
	if stateMileage and tonumber(state[3]) == startTimestamp and stateTimestamp and stateTimestamp >= startTimestamp and stateTimestamp <= endTimestamp then
		return {state[1], 1}
	end

	local mileage = 0
	local checkpoint = redis.call('HMGET', KEYS[3], 'mileage', 'last_timestamp')
	local checkpointMileage = tonumber(checkpoint[1])
	local checkpointTimestamp = tonumber(checkpoint[2])
	if checkpointMileage and checkpointTimestamp and checkpointTimestamp >= startTimestamp and checkpointTimestamp <= endTimestamp then
		mileage = checkpointMileage
	end

	local points = redis.call('ZREVRANGEBYSCORE', KEYS[2], endTimestamp, startTimestamp, 'LIMIT', 0, 100)
	for _, item in ipairs(points) do
		local ok, point = pcall(cjson.decode, item)
		if ok and type(point) == 'table' then
			local pointMileage = tonumber(point.mileage)
			local pointTimestamp = tonumber(point.timestamp)
			if pointMileage and pointTimestamp and pointTimestamp >= startTimestamp and pointTimestamp <= endTimestamp then
				mileage = math.max(mileage, pointMileage)
				break
			end
		end
	end

	return {tostring(mileage), 0}
`)

// TrackMileage 轨迹里程
//
// 参数:
//   - ctx: 上下文
//   - in.Key: 键
//   - in.StartAt: 开始时间
//   - in.EndAt: 结束时间
//
// 返回:
//   - out.Mileage: 里程；单位：米
//   - out.Status: 状态
//   - err: 错误
func (l *Lua) TrackMileage(ctx context.Context, in *dto.LuaTrackMileageIn) (out *dto.LuaTrackMileageOut, err error) {
	values, err := trackMileageScript.Run(ctx, g.Redis().GetAdapter().Client().(redis.UniversalClient), []string{
		in.Key + ":state",
		in.Key + ":points",
		in.Key + ":checkpoint",
	}, in.StartAt.TimestampMilli(), in.EndAt.TimestampMilli()).Slice()
	if err != nil {
		return
	}

	return &dto.LuaTrackMileageOut{
		Mileage: gconv.Float64(values[0]),
		Status:  gconv.Bool(values[1]),
	}, nil
}
