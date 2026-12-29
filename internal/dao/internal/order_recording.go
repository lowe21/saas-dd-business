// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderRecordingDao is the data access object for the table dd_order_recording.
type OrderRecordingDao struct {
	table    string                // table is the underlying table name of the DAO.
	group    string                // group is the database configuration group name of the current DAO.
	columns  OrderRecordingColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler    // handlers for customized model modification.
}

// OrderRecordingColumns defines and stores column names for the table dd_order_recording.
type OrderRecordingColumns struct {
	Id                string // 自增编号
	OrderId           string // 订单编号
	UploaderId        string // 上传人编号
	UploaderType      string // 上传人类型；USER=用户，DRIVER=司机
	RecordingFile     string // 录音文件
	RecordingDuration string // 录音时长；单位：秒
	CreatedAt         string // 创建时间
	UpdatedAt         string // 更新时间
	Version           string // 版本
}

// orderRecordingColumns holds the columns for the table dd_order_recording.
var orderRecordingColumns = OrderRecordingColumns{
	Id:                "id",
	OrderId:           "order_id",
	UploaderId:        "uploader_id",
	UploaderType:      "uploader_type",
	RecordingFile:     "recording_file",
	RecordingDuration: "recording_duration",
	CreatedAt:         "created_at",
	UpdatedAt:         "updated_at",
	Version:           "version",
}

// NewOrderRecordingDao creates and returns a new DAO object for table data access.
func NewOrderRecordingDao(handlers ...gdb.ModelHandler) *OrderRecordingDao {
	return &OrderRecordingDao{
		group:    "default",
		table:    "dd_order_recording",
		columns:  orderRecordingColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *OrderRecordingDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *OrderRecordingDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *OrderRecordingDao) Columns() OrderRecordingColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *OrderRecordingDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *OrderRecordingDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *OrderRecordingDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
