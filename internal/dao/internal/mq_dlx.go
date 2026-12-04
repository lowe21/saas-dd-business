// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// MqDlxDao is the data access object for the table dd_mq_dlx.
type MqDlxDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  MqDlxColumns       // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// MqDlxColumns defines and stores column names for the table dd_mq_dlx.
type MqDlxColumns struct {
	Id               string // 自增编号
	ExchangeName     string // 交换机
	RoutingKey       string // 路由
	MessageId        string // 消息编号
	MessageBody      string // 消息主体
	MessageTimestamp string // 消息时间戳；单位：毫秒
	CreatedAt        string // 创建消息
	UpdatedAt        string // 更新时间
	Version          string // 版本
}

// mqDlxColumns holds the columns for the table dd_mq_dlx.
var mqDlxColumns = MqDlxColumns{
	Id:               "id",
	ExchangeName:     "exchange_name",
	RoutingKey:       "routing_key",
	MessageId:        "message_id",
	MessageBody:      "message_body",
	MessageTimestamp: "message_timestamp",
	CreatedAt:        "created_at",
	UpdatedAt:        "updated_at",
	Version:          "version",
}

// NewMqDlxDao creates and returns a new DAO object for table data access.
func NewMqDlxDao(handlers ...gdb.ModelHandler) *MqDlxDao {
	return &MqDlxDao{
		group:    "default",
		table:    "dd_mq_dlx",
		columns:  mqDlxColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *MqDlxDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *MqDlxDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *MqDlxDao) Columns() MqDlxColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *MqDlxDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *MqDlxDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *MqDlxDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
