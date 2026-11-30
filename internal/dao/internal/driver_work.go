// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DriverWorkDao is the data access object for the table dd_driver_work.
type DriverWorkDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  DriverWorkColumns  // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// DriverWorkColumns defines and stores column names for the table dd_driver_work.
type DriverWorkColumns struct {
	Id          string // 自增编号
	DriverId    string // 司机编号
	OrderId     string // 订单编号
	RegionId    string // 区域编号
	IsOnline    string // 是否在线；0=否，1=是
	IsListening string // 是否听单；0=否，1=是
	Status      string // 状态；IDLE=空闲，WAITING_ACCEPT=等待接单，ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=已到达出发地，WAITING=等候中，DRIVING=行驶中，WAITING_MIDWAY=中途等候，ARRIVED_DESTINATION=已到达目的地
	CreatedAt   string // 创建时间
	UpdatedAt   string // 更新时间
	Version     string // 乐观锁版本号
}

// driverWorkColumns holds the columns for the table dd_driver_work.
var driverWorkColumns = DriverWorkColumns{
	Id:          "id",
	DriverId:    "driver_id",
	OrderId:     "order_id",
	RegionId:    "region_id",
	IsOnline:    "is_online",
	IsListening: "is_listening",
	Status:      "status",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
	Version:     "version",
}

// NewDriverWorkDao creates and returns a new DAO object for table data access.
func NewDriverWorkDao(handlers ...gdb.ModelHandler) *DriverWorkDao {
	return &DriverWorkDao{
		group:    "default",
		table:    "dd_driver_work",
		columns:  driverWorkColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *DriverWorkDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *DriverWorkDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *DriverWorkDao) Columns() DriverWorkColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *DriverWorkDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *DriverWorkDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *DriverWorkDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
