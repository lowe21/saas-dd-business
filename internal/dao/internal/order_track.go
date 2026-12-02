// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderTrackDao is the data access object for the table dd_order_track.
type OrderTrackDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  OrderTrackColumns  // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// OrderTrackColumns defines and stores column names for the table dd_order_track.
type OrderTrackColumns struct {
	Id        string // 自增编号
	OrderId   string // 订单编号
	Longitude string // 经度
	Latitude  string // 纬度
	Distance  string // 距离；单位：米
	Timestamp string // 时间戳；单位：毫秒
	CreatedAt string // 创建时间
	UpdatedAt string // 更新时间
	Version   string // 乐观锁版本号
}

// orderTrackColumns holds the columns for the table dd_order_track.
var orderTrackColumns = OrderTrackColumns{
	Id:        "id",
	OrderId:   "order_id",
	Longitude: "longitude",
	Latitude:  "latitude",
	Distance:  "distance",
	Timestamp: "timestamp",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
	Version:   "version",
}

// NewOrderTrackDao creates and returns a new DAO object for table data access.
func NewOrderTrackDao(handlers ...gdb.ModelHandler) *OrderTrackDao {
	return &OrderTrackDao{
		group:    "default",
		table:    "dd_order_track",
		columns:  orderTrackColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *OrderTrackDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *OrderTrackDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *OrderTrackDao) Columns() OrderTrackColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *OrderTrackDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *OrderTrackDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *OrderTrackDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
