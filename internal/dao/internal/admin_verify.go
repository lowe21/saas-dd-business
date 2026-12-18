// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// AdminVerifyDao is the data access object for the table dd_admin_verify.
type AdminVerifyDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  AdminVerifyColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// AdminVerifyColumns defines and stores column names for the table dd_admin_verify.
type AdminVerifyColumns struct {
	Id          string // 自增编号
	AdminId     string // 管理员编号
	FailedCount string // 失败次数
	LockedAt    string // 锁定时间
	CreatedAt   string // 创建时间
	UpdatedAt   string // 更新时间
	Version     string // 版本
}

// adminVerifyColumns holds the columns for the table dd_admin_verify.
var adminVerifyColumns = AdminVerifyColumns{
	Id:          "id",
	AdminId:     "admin_id",
	FailedCount: "failed_count",
	LockedAt:    "locked_at",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
	Version:     "version",
}

// NewAdminVerifyDao creates and returns a new DAO object for table data access.
func NewAdminVerifyDao(handlers ...gdb.ModelHandler) *AdminVerifyDao {
	return &AdminVerifyDao{
		group:    "default",
		table:    "dd_admin_verify",
		columns:  adminVerifyColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *AdminVerifyDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *AdminVerifyDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *AdminVerifyDao) Columns() AdminVerifyColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *AdminVerifyDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *AdminVerifyDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *AdminVerifyDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
