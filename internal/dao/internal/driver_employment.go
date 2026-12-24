// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DriverEmploymentDao is the data access object for the table dd_driver_employment.
type DriverEmploymentDao struct {
	table    string                  // table is the underlying table name of the DAO.
	group    string                  // group is the database configuration group name of the current DAO.
	columns  DriverEmploymentColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler      // handlers for customized model modification.
}

// DriverEmploymentColumns defines and stores column names for the table dd_driver_employment.
type DriverEmploymentColumns struct {
	Id              string // 自增编号
	EmploymentId    string // 用工编号
	RegionId        string // 区域编号
	EmploymentType  string // 用工类型；FULL_TIME=全职，PART_TIME=兼职
	MonthlyFee      string // 包月费用；单位：元/月
	CommissionRatio string // 抽成比例；单位：百分比/单
	CommissionFee   string // 抽成费用；单位：元/单
	Status          string // 状态；0=禁用，1=启用
	CreatedAt       string // 创建时间
	UpdatedAt       string // 更新时间
	Version         string // 版本
}

// driverEmploymentColumns holds the columns for the table dd_driver_employment.
var driverEmploymentColumns = DriverEmploymentColumns{
	Id:              "id",
	EmploymentId:    "employment_id",
	RegionId:        "region_id",
	EmploymentType:  "employment_type",
	MonthlyFee:      "monthly_fee",
	CommissionRatio: "commission_ratio",
	CommissionFee:   "commission_fee",
	Status:          "status",
	CreatedAt:       "created_at",
	UpdatedAt:       "updated_at",
	Version:         "version",
}

// NewDriverEmploymentDao creates and returns a new DAO object for table data access.
func NewDriverEmploymentDao(handlers ...gdb.ModelHandler) *DriverEmploymentDao {
	return &DriverEmploymentDao{
		group:    "default",
		table:    "dd_driver_employment",
		columns:  driverEmploymentColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *DriverEmploymentDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *DriverEmploymentDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *DriverEmploymentDao) Columns() DriverEmploymentColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *DriverEmploymentDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *DriverEmploymentDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *DriverEmploymentDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
