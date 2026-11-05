// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// BillingEstimateDao is the data access object for the table dd_billing_estimate.
type BillingEstimateDao struct {
	table    string                 // table is the underlying table name of the DAO.
	group    string                 // group is the database configuration group name of the current DAO.
	columns  BillingEstimateColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler     // handlers for customized model modification.
}

// BillingEstimateColumns defines and stores column names for the table dd_billing_estimate.
type BillingEstimateColumns struct {
	Id                   string // 自增编号
	EstimateId           string // 预估编号
	RegionId             string // 区域编号
	OriginAddress        string // 出发地
	OriginLongitude      string // 出发地经度
	OriginLatitude       string // 出发地纬度
	DestinationAddress   string // 目的地
	DestinationLongitude string // 目的地经度
	DestinationLatitude  string // 目的地纬度
	BillingRuleId        string // 计费规则编号
	BillingRuleDetails   string // 计费规则明细
	DirectionPolicy      string // 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
	EstimateMileage      string // 预估里程；单位：公里
	EstimateDuration     string // 预估时长：单位：分钟
	EstimateDetails      string // 预估明细
	EstimateAmount       string // 预估金额；单位：元
	CreatedAt            string // 创建时间
	UpdatedAt            string // 更新时间
	Version              string // 乐观锁版本号
}

// billingEstimateColumns holds the columns for the table dd_billing_estimate.
var billingEstimateColumns = BillingEstimateColumns{
	Id:                   "id",
	EstimateId:           "estimate_id",
	RegionId:             "region_id",
	OriginAddress:        "origin_address",
	OriginLongitude:      "origin_longitude",
	OriginLatitude:       "origin_latitude",
	DestinationAddress:   "destination_address",
	DestinationLongitude: "destination_longitude",
	DestinationLatitude:  "destination_latitude",
	BillingRuleId:        "billing_rule_id",
	BillingRuleDetails:   "billing_rule_details",
	DirectionPolicy:      "direction_policy",
	EstimateMileage:      "estimate_mileage",
	EstimateDuration:     "estimate_duration",
	EstimateDetails:      "estimate_details",
	EstimateAmount:       "estimate_amount",
	CreatedAt:            "created_at",
	UpdatedAt:            "updated_at",
	Version:              "version",
}

// NewBillingEstimateDao creates and returns a new DAO object for table data access.
func NewBillingEstimateDao(handlers ...gdb.ModelHandler) *BillingEstimateDao {
	return &BillingEstimateDao{
		group:    "default",
		table:    "dd_billing_estimate",
		columns:  billingEstimateColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *BillingEstimateDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *BillingEstimateDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *BillingEstimateDao) Columns() BillingEstimateColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *BillingEstimateDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *BillingEstimateDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *BillingEstimateDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
