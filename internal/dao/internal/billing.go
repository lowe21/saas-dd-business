// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// BillingDao is the data access object for the table dd_billing.
type BillingDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  BillingColumns     // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// BillingColumns defines and stores column names for the table dd_billing.
type BillingColumns struct {
	Id          string // 自增编号
	BillingId   string // 计费编号
	BillingName string // 计费名称
	IsDefault   string // 是否默认；0=否，1=是
	Status      string // 状态；0=禁用，1=启用
	CreatedAt   string // 创建时间
	UpdatedAt   string // 更新时间
	Version     string // 乐观锁版本号
}

// billingColumns holds the columns for the table dd_billing.
var billingColumns = BillingColumns{
	Id:          "id",
	BillingId:   "billing_id",
	BillingName: "billing_name",
	IsDefault:   "is_default",
	Status:      "status",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
	Version:     "version",
}

// NewBillingDao creates and returns a new DAO object for table data access.
func NewBillingDao(handlers ...gdb.ModelHandler) *BillingDao {
	return &BillingDao{
		group:    "default",
		table:    "dd_billing",
		columns:  billingColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *BillingDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *BillingDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *BillingDao) Columns() BillingColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *BillingDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *BillingDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *BillingDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
