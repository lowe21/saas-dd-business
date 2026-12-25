// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderModeDao is the data access object for the table dd_order_mode.
type OrderModeDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  OrderModeColumns   // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// OrderModeColumns defines and stores column names for the table dd_order_mode.
type OrderModeColumns struct {
	Id                     string // 自增编号
	ModeId                 string // 模式编号
	RegionId               string // 区域编号
	ModeName               string // 模式名称
	RuleDetails            string // 规则明细
	ExtraCommissions       string // 额外抽成
	DirectionPolicy        string // 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
	DispatchPolicy         string // 派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=抢单
	IsUploadAroundPhoto    string // 是否上传车辆四周照片；0=否，1=是
	IsUploadPlatePhoto     string // 是否上传车牌照片；0=否，1=是
	IsUploadVinPhoto       string // 是否上传车架号照片；0=否，1=是
	IsUploadDashboardPhoto string // 是否上传仪表照片；0=否，1=是
	IsUploadInteriorPhoto  string // 是否上传内饰照片；0=否，1=是
	IsUploadTrunkPhoto     string // 是否上传后备箱照片；0=否，1=是
	IsDefault              string // 是否默认；0=否，1=是
	Status                 string // 状态；0=禁用，1=启用
	CreatedAt              string // 创建时间
	UpdatedAt              string // 更新时间
	Version                string // 版本
}

// orderModeColumns holds the columns for the table dd_order_mode.
var orderModeColumns = OrderModeColumns{
	Id:                     "id",
	ModeId:                 "mode_id",
	RegionId:               "region_id",
	ModeName:               "mode_name",
	RuleDetails:            "rule_details",
	ExtraCommissions:       "extra_commissions",
	DirectionPolicy:        "direction_policy",
	DispatchPolicy:         "dispatch_policy",
	IsUploadAroundPhoto:    "is_upload_around_photo",
	IsUploadPlatePhoto:     "is_upload_plate_photo",
	IsUploadVinPhoto:       "is_upload_vin_photo",
	IsUploadDashboardPhoto: "is_upload_dashboard_photo",
	IsUploadInteriorPhoto:  "is_upload_interior_photo",
	IsUploadTrunkPhoto:     "is_upload_trunk_photo",
	IsDefault:              "is_default",
	Status:                 "status",
	CreatedAt:              "created_at",
	UpdatedAt:              "updated_at",
	Version:                "version",
}

// NewOrderModeDao creates and returns a new DAO object for table data access.
func NewOrderModeDao(handlers ...gdb.ModelHandler) *OrderModeDao {
	return &OrderModeDao{
		group:    "default",
		table:    "dd_order_mode",
		columns:  orderModeColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *OrderModeDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *OrderModeDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *OrderModeDao) Columns() OrderModeColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *OrderModeDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *OrderModeDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *OrderModeDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
