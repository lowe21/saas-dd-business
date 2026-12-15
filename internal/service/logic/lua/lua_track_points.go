package lua

import (
	"context"

	"github.com/redis/go-redis/v9"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"

	"saas-dd-business/internal/service/dto"
)

var trackPointsScript = redis.NewScript(`
	local function parsePoint(raw)
		local data = cjson.decode(raw)
		return {
			raw,
			string.format('%.2f', data.mileage),
			string.format('%.6f', data.longitude),
			string.format('%.6f', data.latitude),
			string.format('%.17g', data.distance),
			string.format('%.0f', data.timestamp),
			1
		}
	end

	local result = {}
	local points = redis.call('ZRANGE', KEYS[1], '-inf', '+inf', 'BYSCORE', 'LIMIT', 0, ARGV[1])
	for _, item in ipairs(points) do
		local ok, data = pcall(parsePoint, item)
		result[#result + 1] = ok and data or {item, 0, 0, 0, 0, 0, 0}
	end
	return result
`)

// TrackPoints 轨迹点
//
// 参数:
//   - ctx: 上下文
//   - in.Key: 键
//   - in.Limit: 限制
//
// 返回:
//   - out.Key: 键
//   - out.Points: 轨迹点
//   - err: 错误
func (l *Lua) TrackPoints(ctx context.Context, in *dto.LuaTrackPointsIn) (out *dto.LuaTrackPointsOut, err error) {
	values, err := trackPointsScript.Run(ctx, g.Redis().GetAdapter().Client().(redis.UniversalClient), []string{
		in.Key + ":points",
	}, in.Limit).Slice()
	if err != nil {
		return
	}

	points := make([]*dto.LuaTrackPoint, len(values))
	for i, value := range values {
		data := gconv.SliceAny(value)
		points[i] = &dto.LuaTrackPoint{
			Raw:       gconv.String(data[0]),
			Mileage:   gconv.Float64(data[1]),
			Longitude: gconv.Float64(data[2]),
			Latitude:  gconv.Float64(data[3]),
			Distance:  gconv.Float64(data[4]),
			Timestamp: gconv.Int64(data[5]),
			Parsed:    gconv.Bool(data[6]),
		}
	}

	return &dto.LuaTrackPointsOut{
		Key:    in.Key + ":points",
		Points: points,
	}, nil
}
