package dto

import (
	"github.com/gogf/gf/v2/os/gtime"
)

type (
	DriverGetLocationIn struct {
		DriverID string // 司机编号
	}
	DriverGetLocationOut struct {
		Longitude float64 // 经度
		Latitude  float64 // 纬度
	}
)

type (
	DriverInfoIn struct {
		DriverID string // 司机编号
	}
	DriverInfoOut struct {
		PhoneNumber   string      // 手机号码
		Name          string      // 名称
		Gender        string      // 性别；MALE=男，FEMALE=女
		Address       string      // 住址
		Rate          float64     // 评分
		ServiceCount  int         // 服务次数
		TokenID       string      // 令牌编号
		SessionKey    string      // 会话密钥
		Status        string      // 状态；UNJOINED=未入驻，NORMAL=正常，DISABLED=已禁用
		DisableReason string      // 禁用原因
		CreatedAt     *gtime.Time // 创建时间
		UpdatedAt     *gtime.Time // 更新时间
		Version       int         // 乐观锁版本号
	}
)

type (
	DriverSetLocationIn struct {
		DriverID  string  // 司机编号
		Longitude float64 // 经度
		Latitude  float64 // 纬度
		Timestamp string  // 时间戳；单位：毫秒
	}
	DriverSetLocationOut struct{}
)
