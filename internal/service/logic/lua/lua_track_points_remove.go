package lua

import (
	"context"

	"github.com/redis/go-redis/v9"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"

	"saas-dd-business/internal/service/dto"
)

var trackPointsRemoveScript = redis.NewScript(`
	if #ARGV == 0 then
		return 0
	end
	return redis.call('ZREM', KEYS[1], unpack(ARGV))
`)

// TrackPointsRemove 移除轨迹点
//
// 参数:
//   - ctx: 上下文
//   - in.Key: 键
//   - in.Raws: 未解析数据
//
// 返回:
//   - out: 无
//   - err: 错误
func (l *Lua) TrackPointsRemove(ctx context.Context, in *dto.LuaTrackPointsRemoveIn) (out *dto.LuaTrackPointsRemoveOut, err error) {
	if err = trackPointsRemoveScript.Run(ctx, g.Redis().GetAdapter().Client().(redis.UniversalClient), []string{
		in.Key + ":points",
	}, gconv.SliceAny(in.Raws)...).Err(); err != nil {
		return
	}

	return &dto.LuaTrackPointsRemoveOut{}, nil
}
