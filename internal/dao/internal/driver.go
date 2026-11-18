// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DriverDao is the data access object for the table dd_driver.
type DriverDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  DriverColumns      // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// DriverColumns defines and stores column names for the table dd_driver.
type DriverColumns struct {
	Id            string // 自增编号
	DriverId      string // 司机编号
	PhoneNumber   string // 手机号码
	Name          string // 名称
	Gender        string // 性别；MALE=男，FEMALE=女
	Address       string // 住址
	Rate          string // 评分
	ServiceCount  string // 服务次数
	ApplicationId string // 申请编号
	TokenId       string // 令牌编号
	SessionKey    string // 会话密钥
	Status        string // 状态；UNJOINED=未入驻，NORMAL=正常，DISABLED=已禁用
	DisableReason string // 禁用原因
	CreatedAt     string // 创建时间
	UpdatedAt     string // 更新时间
	Version       string // 乐观锁版本号
}

// driverColumns holds the columns for the table dd_driver.
var driverColumns = DriverColumns{
	Id:            "id",
	DriverId:      "driver_id",
	PhoneNumber:   "phone_number",
	Name:          "name",
	Gender:        "gender",
	Address:       "address",
	Rate:          "rate",
	ServiceCount:  "service_count",
	ApplicationId: "application_id",
	TokenId:       "token_id",
	SessionKey:    "session_key",
	Status:        "status",
	DisableReason: "disable_reason",
	CreatedAt:     "created_at",
	UpdatedAt:     "updated_at",
	Version:       "version",
}

// NewDriverDao creates and returns a new DAO object for table data access.
func NewDriverDao(handlers ...gdb.ModelHandler) *DriverDao {
	return &DriverDao{
		group:    "default",
		table:    "dd_driver",
		columns:  driverColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *DriverDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *DriverDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *DriverDao) Columns() DriverColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *DriverDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *DriverDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *DriverDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
