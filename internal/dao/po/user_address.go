// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserAddress is the golang structure for table user_address.
type UserAddress struct {
	Id        uint64      `json:"id"         orm:"id"         ` // 自增编号
	UserId    string      `json:"user_id"    orm:"user_id"    ` // 用户编号
	Address   string      `json:"address"    orm:"address"    ` // 地址
	Longitude float64     `json:"longitude"  orm:"longitude"  ` // 经度
	Latitude  float64     `json:"latitude"   orm:"latitude"   ` // 纬度
	UsedAt    *gtime.Time `json:"used_at"    orm:"used_at"    ` // 使用时间
	CreatedAt *gtime.Time `json:"created_at" orm:"created_at" ` // 创建时间
	UpdatedAt *gtime.Time `json:"updated_at" orm:"updated_at" ` // 更新时间
	Version   int         `json:"version"    orm:"version"    ` // 乐观锁版本号
}
