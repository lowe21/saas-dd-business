package mini_program

import (
	"context"
	"sync"

	"github.com/silenceper/wechat/v2"
	"github.com/silenceper/wechat/v2/cache"
	"github.com/silenceper/wechat/v2/miniprogram/config"
)

var (
	miniProgram *MiniProgram
	mutex       sync.Mutex
)

func instance() *MiniProgram {
	mutex.Lock()
	defer mutex.Unlock()

	if miniProgram == nil {
		options := newOptions()
		miniProgram = &MiniProgram{
			options: options,
			miniProgram: wechat.NewWechat().GetMiniProgram(&config.Config{
				AppID:     options.AppID,
				AppSecret: options.AppSecret,
				Cache: cache.NewRedis(context.Background(), &cache.RedisOpts{
					Host:     options.Redis.Host,
					Username: options.Redis.Username,
					Password: options.Redis.Password,
					Database: options.Redis.Database,
				}),
			}),
		}
	}

	return miniProgram
}

func Login(ctx context.Context, param *LoginParam) (*LoginResult, error) {
	return instance().Login(ctx, param)
}
