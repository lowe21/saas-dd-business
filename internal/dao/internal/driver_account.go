// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DriverAccountDao is the data access object for the table dd_driver_account.
type DriverAccountDao struct {
	table    string               // table is the underlying table name of the DAO.
	group    string               // group is the database configuration group name of the current DAO.
	columns  DriverAccountColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler   // handlers for customized model modification.
}

// DriverAccountColumns defines and stores column names for the table dd_driver_account.
type DriverAccountColumns struct {
	Id                string // 自增编号
	DriverId          string // 司机编号
	Balance           string // 余额；单位：元
	WithdrawingAmount string // 提现中金额；单位：元
	WithdrawnAmount   string // 已提现金额；单位：元
	TotalOrderCount   string // 总订单数
	TotalIncomeAmount string // 总收入金额；单位：元
	CreatedAt         string // 创建时间
	UpdatedAt         string // 更新时间
	Version           string // 乐观锁版本号
}

// driverAccountColumns holds the columns for the table dd_driver_account.
var driverAccountColumns = DriverAccountColumns{
	Id:                "id",
	DriverId:          "driver_id",
	Balance:           "balance",
	WithdrawingAmount: "withdrawing_amount",
	WithdrawnAmount:   "withdrawn_amount",
	TotalOrderCount:   "total_order_count",
	TotalIncomeAmount: "total_income_amount",
	CreatedAt:         "created_at",
	UpdatedAt:         "updated_at",
	Version:           "version",
}

// NewDriverAccountDao creates and returns a new DAO object for table data access.
func NewDriverAccountDao(handlers ...gdb.ModelHandler) *DriverAccountDao {
	return &DriverAccountDao{
		group:    "default",
		table:    "dd_driver_account",
		columns:  driverAccountColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *DriverAccountDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *DriverAccountDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *DriverAccountDao) Columns() DriverAccountColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *DriverAccountDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *DriverAccountDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *DriverAccountDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
