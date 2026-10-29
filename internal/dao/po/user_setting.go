// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserSetting is the golang structure for table user_setting.
type UserSetting struct {
	Id              uint64      `json:"id"               orm:"id"               ` // 自增编号
	UserId          string      `json:"user_id"          orm:"user_id"          ` // 用户编号
	FriendHelpCall  int         `json:"friend_help_call" orm:"friend_help_call" ` // 朋友帮我叫代驾；0=关闭，1=开启
	TravelRecording int         `json:"travel_recording" orm:"travel_recording" ` // 行程录音；0=关闭，1=开启
	TravelSharing   int         `json:"travel_sharing"   orm:"travel_sharing"   ` // 行程共享；0=关闭，1=开启
	CreatedAt       *gtime.Time `json:"created_at"       orm:"created_at"       ` // 创建时间
	UpdatedAt       *gtime.Time `json:"updated_at"       orm:"updated_at"       ` // 更新时间
	Version         int         `json:"version"          orm:"version"          ` // 乐观锁版本号
}
