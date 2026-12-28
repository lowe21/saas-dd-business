package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	OrderPhotoInfoReq struct {
		g.Meta `method:"post" path:"/order/photo/info" auth:"true" security:"jwt" tags:"管理员" summary:"订单照片信息"`
		*jwt.Payload
		OrderID string `json:"orderID" valid:"required" description:"订单编号"`
	}
	OrderPhotoInfoRes struct {
		Before *OrderPhotoInfo `json:"before" description:"服务前"`
		After  *OrderPhotoInfo `json:"after"  description:"服务后"`
	}
	OrderPhotoInfo struct {
		FrontPhoto     string `json:"frontPhoto"     description:"车辆前面照片"`
		BackPhoto      string `json:"backPhoto"      description:"车辆后面照片"`
		LeftPhoto      string `json:"leftPhoto"      description:"车辆左面照片"`
		RightPhoto     string `json:"rightPhoto"     description:"车辆右面照片"`
		PlatePhoto     string `json:"platePhoto"     description:"车牌照片"`
		VinPhoto       string `json:"vinPhoto"       description:"车架号照片"`
		DashboardPhoto string `json:"dashboardPhoto" description:"仪表照片"`
		InteriorPhoto  string `json:"interiorPhoto"  description:"内饰照片"`
		TrunkPhoto     string `json:"trunkPhoto"     description:"后备箱照片"`
	}
)
