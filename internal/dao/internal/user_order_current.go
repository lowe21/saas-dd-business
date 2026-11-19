// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserOrderCurrentDao is the data access object for the table dd_user_order_current.
type UserOrderCurrentDao struct {
	table    string                  // table is the underlying table name of the DAO.
	group    string                  // group is the database configuration group name of the current DAO.
	columns  UserOrderCurrentColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler      // handlers for customized model modification.
}

// UserOrderCurrentColumns defines and stores column names for the table dd_user_order_current.
type UserOrderCurrentColumns struct {
	Id        string // 自增编号
	UserId    string // 用户编号
	OrderId   string // 订单编号
	CreatedAt string // 创建时间
	UpdatedAt string // 更新时间
	Version   string // 乐观锁版本号
}

// userOrderCurrentColumns holds the columns for the table dd_user_order_current.
var userOrderCurrentColumns = UserOrderCurrentColumns{
	Id:        "id",
	UserId:    "user_id",
	OrderId:   "order_id",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
	Version:   "version",
}

// NewUserOrderCurrentDao creates and returns a new DAO object for table data access.
func NewUserOrderCurrentDao(handlers ...gdb.ModelHandler) *UserOrderCurrentDao {
	return &UserOrderCurrentDao{
		group:    "default",
		table:    "dd_user_order_current",
		columns:  userOrderCurrentColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *UserOrderCurrentDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *UserOrderCurrentDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *UserOrderCurrentDao) Columns() UserOrderCurrentColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *UserOrderCurrentDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *UserOrderCurrentDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *UserOrderCurrentDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
