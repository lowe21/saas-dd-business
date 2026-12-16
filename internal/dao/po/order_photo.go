// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderPhoto is the golang structure for table order_photo.
type OrderPhoto struct {
	Id                   uint64      `json:"id"                     orm:"id"                     ` // 自增编号
	OrderId              string      `json:"order_id"               orm:"order_id"               ` // 订单编号
	BeforeFrontPhoto     string      `json:"before_front_photo"     orm:"before_front_photo"     ` // 服务前车辆前面照片
	BeforeBackPhoto      string      `json:"before_back_photo"      orm:"before_back_photo"      ` // 服务前车辆后面照片
	BeforeLeftPhoto      string      `json:"before_left_photo"      orm:"before_left_photo"      ` // 服务前车辆左面照片
	BeforeRightPhoto     string      `json:"before_right_photo"     orm:"before_right_photo"     ` // 服务前车辆右面照片
	BeforePlatePhoto     string      `json:"before_plate_photo"     orm:"before_plate_photo"     ` // 服务前车牌照片
	BeforeVinPhoto       string      `json:"before_vin_photo"       orm:"before_vin_photo"       ` // 服务前车架号照片
	BeforeDashboardPhoto string      `json:"before_dashboard_photo" orm:"before_dashboard_photo" ` // 服务前仪表照片
	BeforeInteriorPhoto  string      `json:"before_interior_photo"  orm:"before_interior_photo"  ` // 服务前内饰照片
	BeforeTrunkPhoto     string      `json:"before_trunk_photo"     orm:"before_trunk_photo"     ` // 服务前后备箱照片
	AfterFrontPhoto      string      `json:"after_front_photo"      orm:"after_front_photo"      ` // 服务后车辆前面照片
	AfterBackPhoto       string      `json:"after_back_photo"       orm:"after_back_photo"       ` // 服务后车辆后面照片
	AfterLeftPhoto       string      `json:"after_left_photo"       orm:"after_left_photo"       ` // 服务后车辆左面照片
	AfterRightPhoto      string      `json:"after_right_photo"      orm:"after_right_photo"      ` // 服务后车辆右面照片
	AfterPlatePhoto      string      `json:"after_plate_photo"      orm:"after_plate_photo"      ` // 服务后车牌照片
	AfterVinPhoto        string      `json:"after_vin_photo"        orm:"after_vin_photo"        ` // 服务后车架号照片
	AfterDashboardPhoto  string      `json:"after_dashboard_photo"  orm:"after_dashboard_photo"  ` // 服务后仪表照片
	AfterInteriorPhoto   string      `json:"after_interior_photo"   orm:"after_interior_photo"   ` // 服务后内饰照片
	AfterTrunkPhoto      string      `json:"after_trunk_photo"      orm:"after_trunk_photo"      ` // 服务后后备箱照片
	CreatedAt            *gtime.Time `json:"created_at"             orm:"created_at"             ` // 创建时间
	UpdatedAt            *gtime.Time `json:"updated_at"             orm:"updated_at"             ` // 更新时间
	Version              int         `json:"version"                orm:"version"                ` // 版本
}
