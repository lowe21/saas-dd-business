// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// AdminSmsDao is the data access object for the table dd_admin_sms.
type AdminSmsDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  AdminSmsColumns    // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// AdminSmsColumns defines and stores column names for the table dd_admin_sms.
type AdminSmsColumns struct {
	Id        string // 自增编号
	AdminId   string // 管理员编号
	SmsCode   string // 短信验证码
	SentAt    string // 发送时间
	ExpiredAt string // 到期时间
	CreatedAt string // 创建时间
	UpdatedAt string // 更新时间
	Version   string // 版本
}

// adminSmsColumns holds the columns for the table dd_admin_sms.
var adminSmsColumns = AdminSmsColumns{
	Id:        "id",
	AdminId:   "admin_id",
	SmsCode:   "sms_code",
	SentAt:    "sent_at",
	ExpiredAt: "expired_at",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
	Version:   "version",
}

// NewAdminSmsDao creates and returns a new DAO object for table data access.
func NewAdminSmsDao(handlers ...gdb.ModelHandler) *AdminSmsDao {
	return &AdminSmsDao{
		group:    "default",
		table:    "dd_admin_sms",
		columns:  adminSmsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *AdminSmsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *AdminSmsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *AdminSmsDao) Columns() AdminSmsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *AdminSmsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *AdminSmsDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *AdminSmsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
