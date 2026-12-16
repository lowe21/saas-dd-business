// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderPhoto is the golang structure of table dd_order_photo for DAO operations like Where/Data.
type OrderPhoto struct {
	g.Meta               `orm:"table:dd_order_photo, do:true"`
	Id                   any         // 自增编号
	OrderId              any         // 订单编号
	BeforeFrontPhoto     any         // 服务前车辆前面照片
	BeforeBackPhoto      any         // 服务前车辆后面照片
	BeforeLeftPhoto      any         // 服务前车辆左面照片
	BeforeRightPhoto     any         // 服务前车辆右面照片
	BeforePlatePhoto     any         // 服务前车牌照片
	BeforeVinPhoto       any         // 服务前车架号照片
	BeforeDashboardPhoto any         // 服务前仪表照片
	BeforeInteriorPhoto  any         // 服务前内饰照片
	BeforeTrunkPhoto     any         // 服务前后备箱照片
	AfterFrontPhoto      any         // 服务后车辆前面照片
	AfterBackPhoto       any         // 服务后车辆后面照片
	AfterLeftPhoto       any         // 服务后车辆左面照片
	AfterRightPhoto      any         // 服务后车辆右面照片
	AfterPlatePhoto      any         // 服务后车牌照片
	AfterVinPhoto        any         // 服务后车架号照片
	AfterDashboardPhoto  any         // 服务后仪表照片
	AfterInteriorPhoto   any         // 服务后内饰照片
	AfterTrunkPhoto      any         // 服务后后备箱照片
	CreatedAt            *gtime.Time // 创建时间
	UpdatedAt            *gtime.Time // 更新时间
	Version              any         // 版本
}
