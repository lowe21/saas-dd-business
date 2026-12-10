// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderDispatchDriverDao is the data access object for the table dd_order_dispatch_driver.
type OrderDispatchDriverDao struct {
	table    string                     // table is the underlying table name of the DAO.
	group    string                     // group is the database configuration group name of the current DAO.
	columns  OrderDispatchDriverColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler         // handlers for customized model modification.
}

// OrderDispatchDriverColumns defines and stores column names for the table dd_order_dispatch_driver.
type OrderDispatchDriverColumns struct {
	Id          string // 自增编号
	OrderId     string // 订单编号
	DriverId    string // 司机编号
	NoticeCount string // 通知次数
	Status      string // 状态；NOTIFIED=已通知，EXPIRED=已过期
	ExpiredAt   string // 过期时间
	CreatedAt   string // 创建时间
	UpdatedAt   string // 更新时间
	Version     string // 版本
}

// orderDispatchDriverColumns holds the columns for the table dd_order_dispatch_driver.
var orderDispatchDriverColumns = OrderDispatchDriverColumns{
	Id:          "id",
	OrderId:     "order_id",
	DriverId:    "driver_id",
	NoticeCount: "notice_count",
	Status:      "status",
	ExpiredAt:   "expired_at",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
	Version:     "version",
}

// NewOrderDispatchDriverDao creates and returns a new DAO object for table data access.
func NewOrderDispatchDriverDao(handlers ...gdb.ModelHandler) *OrderDispatchDriverDao {
	return &OrderDispatchDriverDao{
		group:    "default",
		table:    "dd_order_dispatch_driver",
		columns:  orderDispatchDriverColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *OrderDispatchDriverDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *OrderDispatchDriverDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *OrderDispatchDriverDao) Columns() OrderDispatchDriverColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *OrderDispatchDriverDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *OrderDispatchDriverDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *OrderDispatchDriverDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
