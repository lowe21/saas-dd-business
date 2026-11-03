// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderEstimateDao is the data access object for the table dd_order_estimate.
type OrderEstimateDao struct {
	table    string               // table is the underlying table name of the DAO.
	group    string               // group is the database configuration group name of the current DAO.
	columns  OrderEstimateColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler   // handlers for customized model modification.
}

// OrderEstimateColumns defines and stores column names for the table dd_order_estimate.
type OrderEstimateColumns struct {
	Id                           string // 自增编号
	EstimateId                   string // 预估编号
	RegionId                     string // 区域编号
	UserId                       string // 用户编号
	OriginAddress                string // 出发地
	OriginLongitude              string // 出发地经度
	OriginLatitude               string // 出发地纬度
	DestinationAddress           string // 目的地
	DestinationLongitude         string // 目的地经度
	DestinationLatitude          string // 目的地纬度
	BillingRuleId                string // 计费规则编号
	BillingRuleDetails           string // 计费规则明细
	EstimateMileage              string // 预估里程；单位：公里
	EstimateMileageInsideRegion  string // 预估区域内里程；单位：公里
	EstimateMileageOutsideRegion string // 预估区域外里程；单位：公里
	EstimateDuration             string // 预估时长：单位：分钟
	EstimateDetails              string // 预估明细
	EstimateAmount               string // 预估金额；单位：元
	CreatedAt                    string // 创建时间
	UpdatedAt                    string // 更新时间
	Version                      string // 乐观锁版本号
}

// orderEstimateColumns holds the columns for the table dd_order_estimate.
var orderEstimateColumns = OrderEstimateColumns{
	Id:                           "id",
	EstimateId:                   "estimate_id",
	RegionId:                     "region_id",
	UserId:                       "user_id",
	OriginAddress:                "origin_address",
	OriginLongitude:              "origin_longitude",
	OriginLatitude:               "origin_latitude",
	DestinationAddress:           "destination_address",
	DestinationLongitude:         "destination_longitude",
	DestinationLatitude:          "destination_latitude",
	BillingRuleId:                "billing_rule_id",
	BillingRuleDetails:           "billing_rule_details",
	EstimateMileage:              "estimate_mileage",
	EstimateMileageInsideRegion:  "estimate_mileage_inside_region",
	EstimateMileageOutsideRegion: "estimate_mileage_outside_region",
	EstimateDuration:             "estimate_duration",
	EstimateDetails:              "estimate_details",
	EstimateAmount:               "estimate_amount",
	CreatedAt:                    "created_at",
	UpdatedAt:                    "updated_at",
	Version:                      "version",
}

// NewOrderEstimateDao creates and returns a new DAO object for table data access.
func NewOrderEstimateDao(handlers ...gdb.ModelHandler) *OrderEstimateDao {
	return &OrderEstimateDao{
		group:    "default",
		table:    "dd_order_estimate",
		columns:  orderEstimateColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *OrderEstimateDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *OrderEstimateDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *OrderEstimateDao) Columns() OrderEstimateColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *OrderEstimateDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *OrderEstimateDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *OrderEstimateDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
