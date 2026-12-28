// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderDao is the data access object for the table dd_order.
type OrderDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  OrderColumns       // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// OrderColumns defines and stores column names for the table dd_order.
type OrderColumns struct {
	Id                   string // 自增编号
	OrderId              string // 订单编号
	OrderType            string // 订单类型；MYSELF=给自己叫，FRIEND=帮朋友叫
	OrderSource          string // 订单来源；USER=用户下单，DRIVER=司机下单，ADMIN=后台下单，CHANNEL=渠道订单
	RegionId             string // 区域编号
	UserId               string // 用户编号
	OrdererPhoneNumber   string // 下单人手机号码
	OrdererName          string // 下单人名称
	PassengerPhoneNumber string // 乘车人电话号码
	PassengerName        string // 乘车人名称
	OriginAddress        string // 出发地
	OriginLongitude      string // 出发地经度
	OriginLatitude       string // 出发地纬度
	DestinationAddress   string // 目的地
	DestinationLongitude string // 目的地经度
	DestinationLatitude  string // 目的地纬度
	EndAddress           string // 结束地
	EndLongitude         string // 结束地经度
	EndLatitude          string // 结束地纬度
	EstimateId           string // 预估编号
	ModeId               string // 模式编号
	DispatchPolicy       string // 派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=抢单
	DriverId             string // 司机编号
	DriverPhoneNumber    string // 司机手机号码
	DriverName           string // 司机名称
	PaymentType          string // 支付类型；ORDERER=下单人支付，PASSENGER=乘车人支付
	PaymentMethod        string // 支付方式；ONLINE=线上支付，OFFLINE=线下支付
	PaymentAmount        string // 支付金额；单位：元
	OrderAmount          string // 订单金额；单位：元
	TotalAmount          string // 总金额；单位：元
	IsInRegion           string // 是否区域内下单；0=否，1=是
	IsEvaluate           string // 是否已评价；0=否，1=是
	IsInvoice            string // 是否已开票；0=否，1=是
	Status               string // 状态；CREATED=已下单，DISPATCHING=派单中，ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=到达出发地，WAITING=等候中，DRIVING=行驶中，ARRIVED_DESTINATION=到达目的地，UNPAID=未支付，PAID=已支付，CANCELLED=已取消
	CancelType           string // 取消类型；USER=用户取消，DRIVER=司机取消，ADMIN=后台取消，SYSTEM=系统取消
	CancelReason         string // 取消原因
	DispatchingAt        string // 派单时间
	AcceptedAt           string // 接单时间
	GoingOriginAt        string // 前往出发地时间
	ArrivedOriginAt      string // 到达出发地时间
	WaitingAt            string // 等候时间
	DrivingAt            string // 行驶时间
	ArrivedDestinationAt string // 到达目的地时间
	PaidAt               string // 支付时间
	CancelledAt          string // 取消时间
	CreatedAt            string // 创建时间
	UpdatedAt            string // 更新时间
	Version              string // 版本
}

// orderColumns holds the columns for the table dd_order.
var orderColumns = OrderColumns{
	Id:                   "id",
	OrderId:              "order_id",
	OrderType:            "order_type",
	OrderSource:          "order_source",
	RegionId:             "region_id",
	UserId:               "user_id",
	OrdererPhoneNumber:   "orderer_phone_number",
	OrdererName:          "orderer_name",
	PassengerPhoneNumber: "passenger_phone_number",
	PassengerName:        "passenger_name",
	OriginAddress:        "origin_address",
	OriginLongitude:      "origin_longitude",
	OriginLatitude:       "origin_latitude",
	DestinationAddress:   "destination_address",
	DestinationLongitude: "destination_longitude",
	DestinationLatitude:  "destination_latitude",
	EndAddress:           "end_address",
	EndLongitude:         "end_longitude",
	EndLatitude:          "end_latitude",
	EstimateId:           "estimate_id",
	ModeId:               "mode_id",
	DispatchPolicy:       "dispatch_policy",
	DriverId:             "driver_id",
	DriverPhoneNumber:    "driver_phone_number",
	DriverName:           "driver_name",
	PaymentType:          "payment_type",
	PaymentMethod:        "payment_method",
	PaymentAmount:        "payment_amount",
	OrderAmount:          "order_amount",
	TotalAmount:          "total_amount",
	IsInRegion:           "is_in_region",
	IsEvaluate:           "is_evaluate",
	IsInvoice:            "is_invoice",
	Status:               "status",
	CancelType:           "cancel_type",
	CancelReason:         "cancel_reason",
	DispatchingAt:        "dispatching_at",
	AcceptedAt:           "accepted_at",
	GoingOriginAt:        "going_origin_at",
	ArrivedOriginAt:      "arrived_origin_at",
	WaitingAt:            "waiting_at",
	DrivingAt:            "driving_at",
	ArrivedDestinationAt: "arrived_destination_at",
	PaidAt:               "paid_at",
	CancelledAt:          "cancelled_at",
	CreatedAt:            "created_at",
	UpdatedAt:            "updated_at",
	Version:              "version",
}

// NewOrderDao creates and returns a new DAO object for table data access.
func NewOrderDao(handlers ...gdb.ModelHandler) *OrderDao {
	return &OrderDao{
		group:    "default",
		table:    "dd_order",
		columns:  orderColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *OrderDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *OrderDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *OrderDao) Columns() OrderColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *OrderDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *OrderDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rolls back the transaction and returns the error if function f returns a non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note: Do not commit or roll back the transaction in function f,
// as it is automatically handled by this function.
func (dao *OrderDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
