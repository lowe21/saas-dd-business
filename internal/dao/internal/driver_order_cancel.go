// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DriverOrderCancelDao is the data access object for the table dd_driver_order_cancel.
type DriverOrderCancelDao struct {
	table    string                   // table is the underlying table name of the DAO.
	group    string                   // group is the database configuration group name of the current DAO.
	columns  DriverOrderCancelColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler       // handlers for customized model modification.
}

// DriverOrderCancelColumns defines and stores column names for the table dd_driver_order_cancel.
type DriverOrderCancelColumns struct {
	Id          string // 自增编号
	DriverId    string // 司机编号
	Date        string // 日期
	CancelCount string // 取消次数
	CreatedAt   string // 创建时间
	UpdatedAt   string // 更新时间
	Version     string // 乐观锁版本号
}

// driverOrderCancelColumns holds the columns for the table dd_driver_order_cancel.
var driverOrderCancelColumns = DriverOrderCancelColumns{
	Id:          "id",
	DriverId:    "driver_id",
	Date:        "date",
	CancelCount: "cancel_count",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
	Version:     "version",
}

// NewDriverOrderCancelDao creates and returns a new DAO object for table data access.
func NewDriverOrderCancelDao(handlers ...gdb.ModelHandler) *DriverOrderCancelDao {
	return &DriverOrderCancelDao{
		group:    "default",
		table:    "dd_driver_order_cancel",
		columns:  driverOrderCancelColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *DriverOrderCancelDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *DriverOrderCancelDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *DriverOrderCancelDao) Columns() DriverOrderCancelColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *DriverOrderCancelDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *DriverOrderCancelDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *DriverOrderCancelDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
