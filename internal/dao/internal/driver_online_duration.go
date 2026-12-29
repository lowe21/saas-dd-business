// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DriverOnlineDurationDao is the data access object for the table dd_driver_online_duration.
type DriverOnlineDurationDao struct {
	table    string                      // table is the underlying table name of the DAO.
	group    string                      // group is the database configuration group name of the current DAO.
	columns  DriverOnlineDurationColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler          // handlers for customized model modification.
}

// DriverOnlineDurationColumns defines and stores column names for the table dd_driver_online_duration.
type DriverOnlineDurationColumns struct {
	Id             string // 自增编号
	DriverId       string // 司机编号
	Date           string // 日期
	Hour           string // 小时
	OnlineDuration string // 在线时长；单位：秒
	CreatedAt      string // 创建时间
	UpdatedAt      string // 更新时间
	Version        string // 版本
}

// driverOnlineDurationColumns holds the columns for the table dd_driver_online_duration.
var driverOnlineDurationColumns = DriverOnlineDurationColumns{
	Id:             "id",
	DriverId:       "driver_id",
	Date:           "date",
	Hour:           "hour",
	OnlineDuration: "online_duration",
	CreatedAt:      "created_at",
	UpdatedAt:      "updated_at",
	Version:        "version",
}

// NewDriverOnlineDurationDao creates and returns a new DAO object for table data access.
func NewDriverOnlineDurationDao(handlers ...gdb.ModelHandler) *DriverOnlineDurationDao {
	return &DriverOnlineDurationDao{
		group:    "default",
		table:    "dd_driver_online_duration",
		columns:  driverOnlineDurationColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *DriverOnlineDurationDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *DriverOnlineDurationDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *DriverOnlineDurationDao) Columns() DriverOnlineDurationColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *DriverOnlineDurationDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *DriverOnlineDurationDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *DriverOnlineDurationDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
