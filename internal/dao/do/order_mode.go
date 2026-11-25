// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderMode is the golang structure of table dd_order_mode for DAO operations like Where/Data.
type OrderMode struct {
	g.Meta          `orm:"table:dd_order_mode, do:true"`
	Id              any         // 自增编号
	ModeId          any         // 模式编号
	RegionId        any         // 区域编号
	ModeName        any         // 模式名称
	RuleDetails     any         // 规则明细
	DirectionPolicy any         // 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
	DispatchPolicy  any         // 派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=司机抢单
	IsDefault       any         // 是否默认；0=否，1=是
	Status          any         // 状态；0=禁用，1=启用
	CreatedAt       *gtime.Time // 创建时间
	UpdatedAt       *gtime.Time // 更新时间
	Version         any         // 乐观锁版本号
}
