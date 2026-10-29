// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// UserSetting is the golang structure of table dd_user_setting for DAO operations like Where/Data.
type UserSetting struct {
	g.Meta          `orm:"table:dd_user_setting, do:true"`
	Id              any         // 自增编号
	UserId          any         // 用户编号
	FriendHelpCall  any         // 朋友帮我叫代驾；0=关闭，1=开启
	TravelRecording any         // 行程录音；0=关闭，1=开启
	TravelSharing   any         // 行程共享；0=关闭，1=开启
	CreatedAt       *gtime.Time // 创建时间
	UpdatedAt       *gtime.Time // 更新时间
	Version         any         // 乐观锁版本号
}
