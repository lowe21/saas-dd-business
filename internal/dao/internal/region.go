// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// RegionDao is the data access object for the table dd_region.
type RegionDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  RegionColumns      // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// RegionColumns defines and stores column names for the table dd_region.
type RegionColumns struct {
	Id            string // 自增编号
	RegionId      string // 区域编号
	RegionCode    string // 区域编码
	RegionName    string // 区域名称
	RegionFence   string // 区域围栏
	BillingRuleId string // 计费规则编号
	Status        string // 状态；0=禁用，1=启用
	Sort          string // 排序
	CreatedAt     string // 创建时间
	UpdatedAt     string // 更新时间
	Version       string // 乐观锁版本号
}

// regionColumns holds the columns for the table dd_region.
var regionColumns = RegionColumns{
	Id:            "id",
	RegionId:      "region_id",
	RegionCode:    "region_code",
	RegionName:    "region_name",
	RegionFence:   "region_fence",
	BillingRuleId: "billing_rule_id",
	Status:        "status",
	Sort:          "sort",
	CreatedAt:     "created_at",
	UpdatedAt:     "updated_at",
	Version:       "version",
}

// NewRegionDao creates and returns a new DAO object for table data access.
func NewRegionDao(handlers ...gdb.ModelHandler) *RegionDao {
	return &RegionDao{
		group:    "default",
		table:    "dd_region",
		columns:  regionColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *RegionDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *RegionDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *RegionDao) Columns() RegionColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *RegionDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *RegionDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *RegionDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
