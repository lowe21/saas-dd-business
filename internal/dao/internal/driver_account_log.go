// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DriverAccountLogDao is the data access object for the table dd_driver_account_log.
type DriverAccountLogDao struct {
	table    string                  // table is the underlying table name of the DAO.
	group    string                  // group is the database configuration group name of the current DAO.
	columns  DriverAccountLogColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler      // handlers for customized model modification.
}

// DriverAccountLogColumns defines and stores column names for the table dd_driver_account_log.
type DriverAccountLogColumns struct {
	Id           string // 自增编号
	DriverId     string // 司机编号
	OperatorId   string // 操作人编号
	OperatorType string // 操作人类型；DRIVER=司机，ADMIN=管理员，SYSTEM=系统
	OperatorName string // 操作人名称
	Type         string // 类型；BALANCE_RECHARGE=余额充值，ORDER_COMMISSION=订单抽成
	Amount       string // 金额；单位：元
	Describe     string // 描述
	RelatedId    string // 关联编号
	CreatedAt    string // 创建时间
	UpdatedAt    string // 更新时间
	Version      string // 版本
}

// driverAccountLogColumns holds the columns for the table dd_driver_account_log.
var driverAccountLogColumns = DriverAccountLogColumns{
	Id:           "id",
	DriverId:     "driver_id",
	OperatorId:   "operator_id",
	OperatorType: "operator_type",
	OperatorName: "operator_name",
	Type:         "type",
	Amount:       "amount",
	Describe:     "describe",
	RelatedId:    "related_id",
	CreatedAt:    "created_at",
	UpdatedAt:    "updated_at",
	Version:      "version",
}

// NewDriverAccountLogDao creates and returns a new DAO object for table data access.
func NewDriverAccountLogDao(handlers ...gdb.ModelHandler) *DriverAccountLogDao {
	return &DriverAccountLogDao{
		group:    "default",
		table:    "dd_driver_account_log",
		columns:  driverAccountLogColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *DriverAccountLogDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *DriverAccountLogDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *DriverAccountLogDao) Columns() DriverAccountLogColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *DriverAccountLogDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *DriverAccountLogDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *DriverAccountLogDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
