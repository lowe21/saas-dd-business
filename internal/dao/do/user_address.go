// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// UserAddress is the golang structure of table dd_user_address for DAO operations like Where/Data.
type UserAddress struct {
	g.Meta    `orm:"table:dd_user_address, do:true"`
	Id        any         // 自增编号
	UserId    any         // 用户编号
	Address   any         // 地址
	Longitude any         // 经度
	Latitude  any         // 纬度
	UsedAt    *gtime.Time // 使用时间
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
	Version   any         // 乐观锁版本号
}
