// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserSettingDao is the data access object for the table dd_user_setting.
type UserSettingDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  UserSettingColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// UserSettingColumns defines and stores column names for the table dd_user_setting.
type UserSettingColumns struct {
	Id              string // 自增编号
	UserId          string // 用户编号
	FriendHelpCall  string // 朋友帮我叫代驾；0=关闭，1=开启
	TravelRecording string // 行程录音；0=关闭，1=开启
	TravelSharing   string // 行程共享；0=关闭，1=开启
	CreatedAt       string // 创建时间
	UpdatedAt       string // 更新时间
	Version         string // 乐观锁版本号
}

// userSettingColumns holds the columns for the table dd_user_setting.
var userSettingColumns = UserSettingColumns{
	Id:              "id",
	UserId:          "user_id",
	FriendHelpCall:  "friend_help_call",
	TravelRecording: "travel_recording",
	TravelSharing:   "travel_sharing",
	CreatedAt:       "created_at",
	UpdatedAt:       "updated_at",
	Version:         "version",
}

// NewUserSettingDao creates and returns a new DAO object for table data access.
func NewUserSettingDao(handlers ...gdb.ModelHandler) *UserSettingDao {
	return &UserSettingDao{
		group:    "default",
		table:    "dd_user_setting",
		columns:  userSettingColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *UserSettingDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *UserSettingDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *UserSettingDao) Columns() UserSettingColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *UserSettingDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *UserSettingDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *UserSettingDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
