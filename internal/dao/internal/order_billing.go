// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderBillingDao is the data access object for the table dd_order_billing.
type OrderBillingDao struct {
	table    string              // table is the underlying table name of the DAO.
	group    string              // group is the database configuration group name of the current DAO.
	columns  OrderBillingColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler  // handlers for customized model modification.
}

// OrderBillingColumns defines and stores column names for the table dd_order_billing.
type OrderBillingColumns struct {
	Id                          string // 自增编号
	OrderId                     string // 订单编号
	DrivingMileage              string // 行驶里程；单位：公里
	DrivingMileageInsideRegion  string // 区域内行驶里程；单位：公里
	DrivingMileageOutsideRegion string // 区域外行驶里程；单位：公里
	DrivingDuration             string // 行驶时长；单位：分钟
	WaitingDuration             string // 等候时长；单位：分钟
	BillingRuleId               string // 计费规则编号
	BillingRuleDetails          string // 计费规则明细
	FeeDetails                  string // 费用明细
	TotalAmount                 string // 总金额；单位：元
	CreatedAt                   string // 创建时间
	UpdatedAt                   string // 更新时间
	Version                     string // 乐观锁版本号
}

// orderBillingColumns holds the columns for the table dd_order_billing.
var orderBillingColumns = OrderBillingColumns{
	Id:                          "id",
	OrderId:                     "order_id",
	DrivingMileage:              "driving_mileage",
	DrivingMileageInsideRegion:  "driving_mileage_inside_region",
	DrivingMileageOutsideRegion: "driving_mileage_outside_region",
	DrivingDuration:             "driving_duration",
	WaitingDuration:             "waiting_duration",
	BillingRuleId:               "billing_rule_id",
	BillingRuleDetails:          "billing_rule_details",
	FeeDetails:                  "fee_details",
	TotalAmount:                 "total_amount",
	CreatedAt:                   "created_at",
	UpdatedAt:                   "updated_at",
	Version:                     "version",
}

// NewOrderBillingDao creates and returns a new DAO object for table data access.
func NewOrderBillingDao(handlers ...gdb.ModelHandler) *OrderBillingDao {
	return &OrderBillingDao{
		group:    "default",
		table:    "dd_order_billing",
		columns:  orderBillingColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *OrderBillingDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *OrderBillingDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *OrderBillingDao) Columns() OrderBillingColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *OrderBillingDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *OrderBillingDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *OrderBillingDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
