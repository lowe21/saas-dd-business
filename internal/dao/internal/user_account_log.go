// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserAccountLogDao is the data access object for the table dd_user_account_log.
type UserAccountLogDao struct {
	table    string                // table is the underlying table name of the DAO.
	group    string                // group is the database configuration group name of the current DAO.
	columns  UserAccountLogColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler    // handlers for customized model modification.
}

// UserAccountLogColumns defines and stores column names for the table dd_user_account_log.
type UserAccountLogColumns struct {
	Id           string // 自增编号
	UserId       string // 用户编号
	OperatorId   string // 操作人编号
	OperatorType string // 操作人类型；USER=用户，ADMIN=管理员，SYSTEM=系统
	OperatorName string // 操作人名称
	Type         string // 类型；BALANCE_RECHARGE=余额充值，ORDER_PAYMENT=订单支付
	Amount       string // 金额；单位：元
	Describe     string // 描述
	RelatedId    string // 关联编号
	CreatedAt    string // 创建时间
	UpdatedAt    string // 更新时间
	Version      string // 版本
}

// userAccountLogColumns holds the columns for the table dd_user_account_log.
var userAccountLogColumns = UserAccountLogColumns{
	Id:           "id",
	UserId:       "user_id",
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

// NewUserAccountLogDao creates and returns a new DAO object for table data access.
func NewUserAccountLogDao(handlers ...gdb.ModelHandler) *UserAccountLogDao {
	return &UserAccountLogDao{
		group:    "default",
		table:    "dd_user_account_log",
		columns:  userAccountLogColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *UserAccountLogDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *UserAccountLogDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *UserAccountLogDao) Columns() UserAccountLogColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *UserAccountLogDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *UserAccountLogDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *UserAccountLogDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
