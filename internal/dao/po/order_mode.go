// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderMode is the golang structure for table order_mode.
type OrderMode struct {
	Id                     uint64      `json:"id"                        orm:"id"                        ` // 自增编号
	ModeId                 string      `json:"mode_id"                   orm:"mode_id"                   ` // 模式编号
	RegionId               string      `json:"region_id"                 orm:"region_id"                 ` // 区域编号
	ModeName               string      `json:"mode_name"                 orm:"mode_name"                 ` // 模式名称
	RuleDetails            string      `json:"rule_details"              orm:"rule_details"              ` // 规则明细
	ExtraCommissions       string      `json:"extra_commissions"         orm:"extra_commissions"         ` // 额外抽成
	DirectionPolicy        string      `json:"direction_policy"          orm:"direction_policy"          ` // 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
	DispatchPolicy         string      `json:"dispatch_policy"           orm:"dispatch_policy"           ` // 派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=抢单
	IsUploadAroundPhoto    int         `json:"is_upload_around_photo"    orm:"is_upload_around_photo"    ` // 是否上传车辆四周照片；0=否，1=是
	IsUploadPlatePhoto     int         `json:"is_upload_plate_photo"     orm:"is_upload_plate_photo"     ` // 是否上传车牌照片；0=否，1=是
	IsUploadVinPhoto       int         `json:"is_upload_vin_photo"       orm:"is_upload_vin_photo"       ` // 是否上传车架号照片；0=否，1=是
	IsUploadDashboardPhoto int         `json:"is_upload_dashboard_photo" orm:"is_upload_dashboard_photo" ` // 是否上传仪表照片；0=否，1=是
	IsUploadInteriorPhoto  int         `json:"is_upload_interior_photo"  orm:"is_upload_interior_photo"  ` // 是否上传内饰照片；0=否，1=是
	IsUploadTrunkPhoto     int         `json:"is_upload_trunk_photo"     orm:"is_upload_trunk_photo"     ` // 是否上传后备箱照片；0=否，1=是
	IsDefault              int         `json:"is_default"                orm:"is_default"                ` // 是否默认；0=否，1=是
	Status                 int         `json:"status"                    orm:"status"                    ` // 状态；0=禁用，1=启用
	CreatedAt              *gtime.Time `json:"created_at"                orm:"created_at"                ` // 创建时间
	UpdatedAt              *gtime.Time `json:"updated_at"                orm:"updated_at"                ` // 更新时间
	Version                int         `json:"version"                   orm:"version"                   ` // 版本
}
