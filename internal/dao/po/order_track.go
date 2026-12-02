// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderTrack is the golang structure for table order_track.
type OrderTrack struct {
	Id        uint64      `json:"id"         orm:"id"         ` // 自增编号
	OrderId   string      `json:"order_id"   orm:"order_id"   ` // 订单编号
	Longitude float64     `json:"longitude"  orm:"longitude"  ` // 经度
	Latitude  float64     `json:"latitude"   orm:"latitude"   ` // 纬度
	Distance  float64     `json:"distance"   orm:"distance"   ` // 距离；单位：米
	Timestamp int64       `json:"timestamp"  orm:"timestamp"  ` // 时间戳；单位：毫秒
	CreatedAt *gtime.Time `json:"created_at" orm:"created_at" ` // 创建时间
	UpdatedAt *gtime.Time `json:"updated_at" orm:"updated_at" ` // 更新时间
	Version   int         `json:"version"    orm:"version"    ` // 乐观锁版本号
}
