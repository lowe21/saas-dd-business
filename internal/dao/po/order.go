// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Order is the golang structure for table order.
type Order struct {
	Id                   uint64      `json:"id"                     orm:"id"                     ` // 自增编号
	OrderId              string      `json:"order_id"               orm:"order_id"               ` // 订单编号
	OrderType            string      `json:"order_type"             orm:"order_type"             ` // 订单类型；MYSELF=给自己叫，FRIEND=帮朋友叫
	OrderSource          string      `json:"order_source"           orm:"order_source"           ` // 订单来源；USER=用户下单，DRIVER=司机下单，ADMIN=后台下单，CHANNEL=渠道订单
	RegionId             string      `json:"region_id"              orm:"region_id"              ` // 区域编号
	UserId               string      `json:"user_id"                orm:"user_id"                ` // 用户编号
	OrdererPhoneNumber   string      `json:"orderer_phone_number"   orm:"orderer_phone_number"   ` // 下单人手机号码
	OrdererName          string      `json:"orderer_name"           orm:"orderer_name"           ` // 下单人名称
	PassengerPhoneNumber string      `json:"passenger_phone_number" orm:"passenger_phone_number" ` // 乘车人电话号码
	PassengerName        string      `json:"passenger_name"         orm:"passenger_name"         ` // 乘车人名称
	OriginAddress        string      `json:"origin_address"         orm:"origin_address"         ` // 出发地
	OriginLongitude      float64     `json:"origin_longitude"       orm:"origin_longitude"       ` // 出发地经度
	OriginLatitude       float64     `json:"origin_latitude"        orm:"origin_latitude"        ` // 出发地纬度
	DestinationAddress   string      `json:"destination_address"    orm:"destination_address"    ` // 目的地
	DestinationLongitude float64     `json:"destination_longitude"  orm:"destination_longitude"  ` // 目的地经度
	DestinationLatitude  float64     `json:"destination_latitude"   orm:"destination_latitude"   ` // 目的地纬度
	EndAddress           string      `json:"end_address"            orm:"end_address"            ` // 结束地
	EndLongitude         float64     `json:"end_longitude"          orm:"end_longitude"          ` // 结束地经度
	EndLatitude          float64     `json:"end_latitude"           orm:"end_latitude"           ` // 结束地纬度
	EstimateId           string      `json:"estimate_id"            orm:"estimate_id"            ` // 预估编号
	ModeId               string      `json:"mode_id"                orm:"mode_id"                ` // 模式编号
	DispatchPolicy       string      `json:"dispatch_policy"        orm:"dispatch_policy"        ` // 派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=抢单
	DriverId             string      `json:"driver_id"              orm:"driver_id"              ` // 司机编号
	DriverPhoneNumber    string      `json:"driver_phone_number"    orm:"driver_phone_number"    ` // 司机手机号码
	DriverName           string      `json:"driver_name"            orm:"driver_name"            ` // 司机名称
	PaymentType          string      `json:"payment_type"           orm:"payment_type"           ` // 支付类型；ORDERER=下单人支付，PASSENGER=乘车人支付
	PaymentMethod        string      `json:"payment_method"         orm:"payment_method"         ` // 支付方式；ONLINE=线上支付，OFFLINE=线下支付
	PaymentAmount        float64     `json:"payment_amount"         orm:"payment_amount"         ` // 支付金额；单位：元
	OrderAmount          float64     `json:"order_amount"           orm:"order_amount"           ` // 订单金额；单位：元
	TotalAmount          float64     `json:"total_amount"           orm:"total_amount"           ` // 总金额；单位：元
	IsInRegion           int         `json:"is_in_region"           orm:"is_in_region"           ` // 是否区域内下单；0=否，1=是
	IsEvaluate           int         `json:"is_evaluate"            orm:"is_evaluate"            ` // 是否已评价；0=否，1=是
	IsInvoice            int         `json:"is_invoice"             orm:"is_invoice"             ` // 是否已开票；0=否，1=是
	Status               string      `json:"status"                 orm:"status"                 ` // 状态；CREATED=已下单，DISPATCHING=派单中，ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=到达出发地，WAITING=等候中，DRIVING=行驶中，ARRIVED_DESTINATION=到达目的地，UNPAID=未支付，PAID=已支付，CANCELLED=已取消
	CancelType           string      `json:"cancel_type"            orm:"cancel_type"            ` // 取消类型；USER=用户取消，DRIVER=司机取消，ADMIN=后台取消，SYSTEM=系统取消
	CancelReason         string      `json:"cancel_reason"          orm:"cancel_reason"          ` // 取消原因
	DispatchingAt        *gtime.Time `json:"dispatching_at"         orm:"dispatching_at"         ` // 派单时间
	AcceptedAt           *gtime.Time `json:"accepted_at"            orm:"accepted_at"            ` // 接单时间
	GoingOriginAt        *gtime.Time `json:"going_origin_at"        orm:"going_origin_at"        ` // 前往出发地时间
	ArrivedOriginAt      *gtime.Time `json:"arrived_origin_at"      orm:"arrived_origin_at"      ` // 到达出发地时间
	WaitingAt            *gtime.Time `json:"waiting_at"             orm:"waiting_at"             ` // 等候时间
	DrivingAt            *gtime.Time `json:"driving_at"             orm:"driving_at"             ` // 行驶时间
	ArrivedDestinationAt *gtime.Time `json:"arrived_destination_at" orm:"arrived_destination_at" ` // 到达目的地时间
	PaidAt               *gtime.Time `json:"paid_at"                orm:"paid_at"                ` // 支付时间
	CancelledAt          *gtime.Time `json:"cancelled_at"           orm:"cancelled_at"           ` // 取消时间
	CreatedAt            *gtime.Time `json:"created_at"             orm:"created_at"             ` // 创建时间
	UpdatedAt            *gtime.Time `json:"updated_at"             orm:"updated_at"             ` // 更新时间
	Version              int         `json:"version"                orm:"version"                ` // 版本
}
