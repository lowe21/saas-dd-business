// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderPhotoDao is the data access object for the table dd_order_photo.
type OrderPhotoDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  OrderPhotoColumns  // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// OrderPhotoColumns defines and stores column names for the table dd_order_photo.
type OrderPhotoColumns struct {
	Id                   string // 自增编号
	OrderId              string // 订单编号
	BeforeFrontPhoto     string // 服务前车辆前面照片
	BeforeBackPhoto      string // 服务前车辆后面照片
	BeforeLeftPhoto      string // 服务前车辆左面照片
	BeforeRightPhoto     string // 服务前车辆右面照片
	BeforePlatePhoto     string // 服务前车牌照片
	BeforeVinPhoto       string // 服务前车架号照片
	BeforeDashboardPhoto string // 服务前仪表照片
	BeforeInteriorPhoto  string // 服务前内饰照片
	BeforeTrunkPhoto     string // 服务前后备箱照片
	AfterFrontPhoto      string // 服务后车辆前面照片
	AfterBackPhoto       string // 服务后车辆后面照片
	AfterLeftPhoto       string // 服务后车辆左侧照片
	AfterRightPhoto      string // 服务后车辆右侧照片
	AfterPlatePhoto      string // 服务后车牌照片
	AfterVinPhoto        string // 服务后车架号照片
	AfterDashboardPhoto  string // 服务后仪表照片
	AfterInteriorPhoto   string // 服务后内饰照片
	AfterTrunkPhoto      string // 服务后后备箱照片
	CreatedAt            string // 创建时间
	UpdatedAt            string // 更新时间
	Version              string // 版本
}

// orderPhotoColumns holds the columns for the table dd_order_photo.
var orderPhotoColumns = OrderPhotoColumns{
	Id:                   "id",
	OrderId:              "order_id",
	BeforeFrontPhoto:     "before_front_photo",
	BeforeBackPhoto:      "before_back_photo",
	BeforeLeftPhoto:      "before_left_photo",
	BeforeRightPhoto:     "before_right_photo",
	BeforePlatePhoto:     "before_plate_photo",
	BeforeVinPhoto:       "before_vin_photo",
	BeforeDashboardPhoto: "before_dashboard_photo",
	BeforeInteriorPhoto:  "before_interior_photo",
	BeforeTrunkPhoto:     "before_trunk_photo",
	AfterFrontPhoto:      "after_front_photo",
	AfterBackPhoto:       "after_back_photo",
	AfterLeftPhoto:       "after_left_photo",
	AfterRightPhoto:      "after_right_photo",
	AfterPlatePhoto:      "after_plate_photo",
	AfterVinPhoto:        "after_vin_photo",
	AfterDashboardPhoto:  "after_dashboard_photo",
	AfterInteriorPhoto:   "after_interior_photo",
	AfterTrunkPhoto:      "after_trunk_photo",
	CreatedAt:            "created_at",
	UpdatedAt:            "updated_at",
	Version:              "version",
}

// NewOrderPhotoDao creates and returns a new DAO object for table data access.
func NewOrderPhotoDao(handlers ...gdb.ModelHandler) *OrderPhotoDao {
	return &OrderPhotoDao{
		group:    "default",
		table:    "dd_order_photo",
		columns:  orderPhotoColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *OrderPhotoDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *OrderPhotoDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *OrderPhotoDao) Columns() OrderPhotoColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *OrderPhotoDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *OrderPhotoDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *OrderPhotoDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
