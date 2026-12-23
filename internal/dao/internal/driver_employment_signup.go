// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DriverEmploymentSignupDao is the data access object for the table dd_driver_employment_signup.
type DriverEmploymentSignupDao struct {
	table    string                        // table is the underlying table name of the DAO.
	group    string                        // group is the database configuration group name of the current DAO.
	columns  DriverEmploymentSignupColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler            // handlers for customized model modification.
}

// DriverEmploymentSignupColumns defines and stores column names for the table dd_driver_employment_signup.
type DriverEmploymentSignupColumns struct {
	Id              string // 自增编号
	DriverId        string // 司机编号
	RegionId        string // 区域编号
	EmploymentId    string // 用工编号
	EmploymentType  string // 用工类型；FULL_TIME=全职，PART_TIME=兼职
	MonthlyFee      string // 包月费用；单位：元/月
	CommissionRatio string // 抽成比例；单位：百分比/单
	CommissionFee   string // 抽成费用；单位：元/单
	ExpiredAt       string // 到期时间
	CreatedAt       string // 创建时间
	UpdatedAt       string // 更新时间
	Version         string // 版本
}

// driverEmploymentSignupColumns holds the columns for the table dd_driver_employment_signup.
var driverEmploymentSignupColumns = DriverEmploymentSignupColumns{
	Id:              "id",
	DriverId:        "driver_id",
	RegionId:        "region_id",
	EmploymentId:    "employment_id",
	EmploymentType:  "employment_type",
	MonthlyFee:      "monthly_fee",
	CommissionRatio: "commission_ratio",
	CommissionFee:   "commission_fee",
	ExpiredAt:       "expired_at",
	CreatedAt:       "created_at",
	UpdatedAt:       "updated_at",
	Version:         "version",
}

// NewDriverEmploymentSignupDao creates and returns a new DAO object for table data access.
func NewDriverEmploymentSignupDao(handlers ...gdb.ModelHandler) *DriverEmploymentSignupDao {
	return &DriverEmploymentSignupDao{
		group:    "default",
		table:    "dd_driver_employment_signup",
		columns:  driverEmploymentSignupColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *DriverEmploymentSignupDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *DriverEmploymentSignupDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *DriverEmploymentSignupDao) Columns() DriverEmploymentSignupColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *DriverEmploymentSignupDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *DriverEmploymentSignupDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *DriverEmploymentSignupDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
