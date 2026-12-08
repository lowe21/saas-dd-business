// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderTrackArchiveDao is the data access object for the table dd_order_track_archive.
type OrderTrackArchiveDao struct {
	table    string                   // table is the underlying table name of the DAO.
	group    string                   // group is the database configuration group name of the current DAO.
	columns  OrderTrackArchiveColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler       // handlers for customized model modification.
}

// OrderTrackArchiveColumns defines and stores column names for the table dd_order_track_archive.
type OrderTrackArchiveColumns struct {
	Id        string // 自增编号
	OrderId   string // 订单编号
	NextAt    string // 下次时间
	CreatedAt string // 创建时间
	UpdatedAt string // 更新时间
	Version   string // 版本
}

// orderTrackArchiveColumns holds the columns for the table dd_order_track_archive.
var orderTrackArchiveColumns = OrderTrackArchiveColumns{
	Id:        "id",
	OrderId:   "order_id",
	NextAt:    "next_at",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
	Version:   "version",
}

// NewOrderTrackArchiveDao creates and returns a new DAO object for table data access.
func NewOrderTrackArchiveDao(handlers ...gdb.ModelHandler) *OrderTrackArchiveDao {
	return &OrderTrackArchiveDao{
		group:    "default",
		table:    "dd_order_track_archive",
		columns:  orderTrackArchiveColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *OrderTrackArchiveDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *OrderTrackArchiveDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *OrderTrackArchiveDao) Columns() OrderTrackArchiveColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *OrderTrackArchiveDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *OrderTrackArchiveDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *OrderTrackArchiveDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
