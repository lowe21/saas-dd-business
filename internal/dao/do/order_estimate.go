// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderEstimate is the golang structure of table dd_order_estimate for DAO operations like Where/Data.
type OrderEstimate struct {
	g.Meta                       `orm:"table:dd_order_estimate, do:true"`
	Id                           any         // 自增编号
	EstimateId                   any         // 预估编号
	RegionId                     any         // 区域编号
	UserId                       any         // 用户编号
	OriginAddress                any         // 出发地
	OriginLongitude              any         // 出发地经度
	OriginLatitude               any         // 出发地纬度
	DestinationAddress           any         // 目的地
	DestinationLongitude         any         // 目的地经度
	DestinationLatitude          any         // 目的地纬度
	BillingRuleId                any         // 计费规则编号
	BillingRuleDetails           any         // 计费规则明细
	EstimateMileage              any         // 预估里程；单位：公里
	EstimateMileageInsideRegion  any         // 预估区域内里程；单位：公里
	EstimateMileageOutsideRegion any         // 预估区域外里程；单位：公里
	EstimateDuration             any         // 预估时长：单位：分钟
	EstimateDetails              any         // 预估明细
	EstimateAmount               any         // 预估金额；单位：元
	CreatedAt                    *gtime.Time // 创建时间
	UpdatedAt                    *gtime.Time // 更新时间
	Version                      any         // 乐观锁版本号
}
