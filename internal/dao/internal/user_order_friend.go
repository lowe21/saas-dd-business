// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserOrderFriendDao is the data access object for the table dd_user_order_friend.
type UserOrderFriendDao struct {
	table    string                 // table is the underlying table name of the DAO.
	group    string                 // group is the database configuration group name of the current DAO.
	columns  UserOrderFriendColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler     // handlers for customized model modification.
}

// UserOrderFriendColumns defines and stores column names for the table dd_user_order_friend.
type UserOrderFriendColumns struct {
	Id         string // 自增编号
	UserId     string // 用户编号
	Date       string // 日期
	OrderCount string // 下单次数
	CreatedAt  string // 创建时间
	UpdatedAt  string // 更新时间
	Version    string // 乐观锁版本号
}

// userOrderFriendColumns holds the columns for the table dd_user_order_friend.
var userOrderFriendColumns = UserOrderFriendColumns{
	Id:         "id",
	UserId:     "user_id",
	Date:       "date",
	OrderCount: "order_count",
	CreatedAt:  "created_at",
	UpdatedAt:  "updated_at",
	Version:    "version",
}

// NewUserOrderFriendDao creates and returns a new DAO object for table data access.
func NewUserOrderFriendDao(handlers ...gdb.ModelHandler) *UserOrderFriendDao {
	return &UserOrderFriendDao{
		group:    "default",
		table:    "dd_user_order_friend",
		columns:  userOrderFriendColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *UserOrderFriendDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *UserOrderFriendDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *UserOrderFriendDao) Columns() UserOrderFriendColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *UserOrderFriendDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *UserOrderFriendDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *UserOrderFriendDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
