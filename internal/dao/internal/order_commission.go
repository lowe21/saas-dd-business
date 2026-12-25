// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderCommissionDao is the data access object for the table dd_order_commission.
type OrderCommissionDao struct {
	table    string                 // table is the underlying table name of the DAO.
	group    string                 // group is the database configuration group name of the current DAO.
	columns  OrderCommissionColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler     // handlers for customized model modification.
}

// OrderCommissionColumns defines and stores column names for the table dd_order_commission.
type OrderCommissionColumns struct {
	Id                   string // 自增编号
	OrderId              string // 订单编号
	CommissionRatio      string // 抽成比例；单位：百分比/单
	CommissionFee        string // 抽成费用；单位：元/单
	ExtraCommissionRatio string // 额外抽成比例；单位：百分比/单
	ExtraCommissionFee   string // 额外抽成费用；单位：元/单
	CommissionAmount     string // 抽成金额；单位：元
	CreatedAt            string // 创建时间
	UpdatedAt            string // 更新时间
	Version              string // 版本
}

// orderCommissionColumns holds the columns for the table dd_order_commission.
var orderCommissionColumns = OrderCommissionColumns{
	Id:                   "id",
	OrderId:              "order_id",
	CommissionRatio:      "commission_ratio",
	CommissionFee:        "commission_fee",
	ExtraCommissionRatio: "extra_commission_ratio",
	ExtraCommissionFee:   "extra_commission_fee",
	CommissionAmount:     "commission_amount",
	CreatedAt:            "created_at",
	UpdatedAt:            "updated_at",
	Version:              "version",
}

// NewOrderCommissionDao creates and returns a new DAO object for table data access.
func NewOrderCommissionDao(handlers ...gdb.ModelHandler) *OrderCommissionDao {
	return &OrderCommissionDao{
		group:    "default",
		table:    "dd_order_commission",
		columns:  orderCommissionColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *OrderCommissionDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *OrderCommissionDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *OrderCommissionDao) Columns() OrderCommissionColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *OrderCommissionDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *OrderCommissionDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *OrderCommissionDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
