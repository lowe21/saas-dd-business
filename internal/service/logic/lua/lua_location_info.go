package lua

import (
	"context"

	"github.com/redis/go-redis/v9"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"

	"github.com/lowe21/lxv/pkg/errcode"

	"saas-dd-business/internal/service/dto"
)

var locationInfoScript = redis.NewScript(`
	local values = redis.call('HMGET', KEYS[1], 'longitude', 'latitude')
	local longitude = tonumber(values[1])
	local latitude = tonumber(values[2])
	if not longitude or not latitude then
		return {0, 0, 0}
	end
	return {1, values[1], values[2]}
`)

// LocationInfo 位置信息
//
// 参数:
//   - ctx: 上下文
//   - in.Key: 键
//
// 返回:
//   - out.Longitude: 经度
//   - out.Latitude: 纬度
//   - err: 错误
func (l *Lua) LocationInfo(ctx context.Context, in *dto.LuaLocationInfoIn) (out *dto.LuaLocationInfoOut, err error) {
	values, err := locationInfoScript.Run(ctx, g.Redis().GetAdapter().Client().(redis.UniversalClient), []string{
		in.Key,
	}).Slice()
	if err != nil {
		return
	}
	if len(values) < 3 || !gconv.Bool(values[0]) {
		err = errcode.New(errcode.ErrNotFound, "位置不存在")
		return
	}

	return &dto.LuaLocationInfoOut{
		Longitude: gconv.Float64(values[1]),
		Latitude:  gconv.Float64(values[2]),
	}, nil
}
