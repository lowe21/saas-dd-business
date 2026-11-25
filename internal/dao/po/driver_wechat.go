// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// DriverWechat is the golang structure for table driver_wechat.
type DriverWechat struct {
	Id        uint64      `json:"id"         orm:"id"         ` // 自增编号
	Openid    string      `json:"openid"     orm:"openid"     ` // openid
	DriverId  string      `json:"driver_id"  orm:"driver_id"  ` // 司机编号
	CreatedAt *gtime.Time `json:"created_at" orm:"created_at" ` // 创建时间
	UpdatedAt *gtime.Time `json:"updated_at" orm:"updated_at" ` // 更新时间
	Version   int         `json:"version"    orm:"version"    ` // 乐观锁版本号
}
