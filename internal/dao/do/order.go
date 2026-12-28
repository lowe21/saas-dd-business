// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Order is the golang structure of table dd_order for DAO operations like Where/Data.
type Order struct {
	g.Meta               `orm:"table:dd_order, do:true"`
	Id                   any         // 自增编号
	OrderId              any         // 订单编号
	OrderType            any         // 订单类型；MYSELF=给自己叫，FRIEND=帮朋友叫
	OrderSource          any         // 订单来源；USER=用户下单，DRIVER=司机下单，ADMIN=后台下单，CHANNEL=渠道订单
	RegionId             any         // 区域编号
	UserId               any         // 用户编号
	OrdererPhoneNumber   any         // 下单人手机号码
	OrdererName          any         // 下单人名称
	PassengerPhoneNumber any         // 乘车人电话号码
	PassengerName        any         // 乘车人名称
	OriginAddress        any         // 出发地
	OriginLongitude      any         // 出发地经度
	OriginLatitude       any         // 出发地纬度
	DestinationAddress   any         // 目的地
	DestinationLongitude any         // 目的地经度
	DestinationLatitude  any         // 目的地纬度
	EndAddress           any         // 结束地
	EndLongitude         any         // 结束地经度
	EndLatitude          any         // 结束地纬度
	EstimateId           any         // 预估编号
	ModeId               any         // 模式编号
	DispatchPolicy       any         // 派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=抢单
	DriverId             any         // 司机编号
	DriverPhoneNumber    any         // 司机手机号码
	DriverName           any         // 司机名称
	PaymentType          any         // 支付类型；ORDERER=下单人支付，PASSENGER=乘车人支付
	PaymentMethod        any         // 支付方式；ONLINE=线上支付，OFFLINE=线下支付
	PaymentAmount        any         // 支付金额；单位：元
	OrderAmount          any         // 订单金额；单位：元
	TotalAmount          any         // 总金额；单位：元
	IsInRegion           any         // 是否区域内下单；0=否，1=是
	IsEvaluate           any         // 是否已评价；0=否，1=是
	IsInvoice            any         // 是否已开票；0=否，1=是
	Status               any         // 状态；CREATED=已下单，DISPATCHING=派单中，ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=到达出发地，WAITING=等候中，DRIVING=行驶中，ARRIVED_DESTINATION=到达目的地，UNPAID=未支付，PAID=已支付，CANCELLED=已取消
	CancelType           any         // 取消类型；USER=用户取消，DRIVER=司机取消，ADMIN=后台取消，SYSTEM=系统取消
	CancelReason         any         // 取消原因
	DispatchingAt        *gtime.Time // 派单时间
	AcceptedAt           *gtime.Time // 接单时间
	GoingOriginAt        *gtime.Time // 前往出发地时间
	ArrivedOriginAt      *gtime.Time // 到达出发地时间
	WaitingAt            *gtime.Time // 等候时间
	DrivingAt            *gtime.Time // 行驶时间
	ArrivedDestinationAt *gtime.Time // 到达目的地时间
	PaidAt               *gtime.Time // 支付时间
	CancelledAt          *gtime.Time // 取消时间
	CreatedAt            *gtime.Time // 创建时间
	UpdatedAt            *gtime.Time // 更新时间
	Version              any         // 版本
}
