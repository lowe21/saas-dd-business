// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// AdminDao is the data access object for the table dd_admin.
type AdminDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  AdminColumns       // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// AdminColumns defines and stores column names for the table dd_admin.
type AdminColumns struct {
	Id            string // 自增编号
	AdminId       string // 管理员编号
	PhoneNumber   string // 手机号码
	Name          string // 名称
	Password      string // 密码
	Ip            string // IP地址
	TokenId       string // 令牌编号
	SessionKey    string // 会话密钥
	IsRoot        string // 是否为超级管理员；0=否，1=是
	Status        string // 状态；NORMAL=正常，DISABLED=已禁用
	DisableReason string // 禁用原因
	CreatedAt     string // 创建时间
	UpdatedAt     string // 更新时间
	Version       string // 版本
}

// adminColumns holds the columns for the table dd_admin.
var adminColumns = AdminColumns{
	Id:            "id",
	AdminId:       "admin_id",
	PhoneNumber:   "phone_number",
	Name:          "name",
	Password:      "password",
	Ip:            "ip",
	TokenId:       "token_id",
	SessionKey:    "session_key",
	IsRoot:        "is_root",
	Status:        "status",
	DisableReason: "disable_reason",
	CreatedAt:     "created_at",
	UpdatedAt:     "updated_at",
	Version:       "version",
}

// NewAdminDao creates and returns a new DAO object for table data access.
func NewAdminDao(handlers ...gdb.ModelHandler) *AdminDao {
	return &AdminDao{
		group:    "default",
		table:    "dd_admin",
		columns:  adminColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *AdminDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *AdminDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *AdminDao) Columns() AdminColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *AdminDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *AdminDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *AdminDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
