// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DriverApplicationLogDao is the data access object for the table dd_driver_application_log.
type DriverApplicationLogDao struct {
	table    string                      // table is the underlying table name of the DAO.
	group    string                      // group is the database configuration group name of the current DAO.
	columns  DriverApplicationLogColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler          // handlers for customized model modification.
}

// DriverApplicationLogColumns defines and stores column names for the table dd_driver_application_log.
type DriverApplicationLogColumns struct {
	Id            string // 自增编号
	ApplicationId string // 申请编号
	OperatorId    string // 操作人编号
	OperatorType  string // 操作人类型；DRIVER=司机，ADMIN=管理员
	OperatorName  string // 操作人名称
	Title         string // 标题
	Content       string // 内容
	CreatedAt     string // 创建时间
	UpdatedAt     string // 更新时间
	Version       string // 乐观锁版本号
}

// driverApplicationLogColumns holds the columns for the table dd_driver_application_log.
var driverApplicationLogColumns = DriverApplicationLogColumns{
	Id:            "id",
	ApplicationId: "application_id",
	OperatorId:    "operator_id",
	OperatorType:  "operator_type",
	OperatorName:  "operator_name",
	Title:         "title",
	Content:       "content",
	CreatedAt:     "created_at",
	UpdatedAt:     "updated_at",
	Version:       "version",
}

// NewDriverApplicationLogDao creates and returns a new DAO object for table data access.
func NewDriverApplicationLogDao(handlers ...gdb.ModelHandler) *DriverApplicationLogDao {
	return &DriverApplicationLogDao{
		group:    "default",
		table:    "dd_driver_application_log",
		columns:  driverApplicationLogColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *DriverApplicationLogDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *DriverApplicationLogDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *DriverApplicationLogDao) Columns() DriverApplicationLogColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *DriverApplicationLogDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *DriverApplicationLogDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *DriverApplicationLogDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
