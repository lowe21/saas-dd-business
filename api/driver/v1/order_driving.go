package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	OrderDrivingReq struct {
		g.Meta `method:"post" path:"/order/driving" auth:"true" security:"jwt" tags:"司机" summary:"行驶"`
		*jwt.Payload
		OrderID        string  `json:"orderID"        valid:"required"                description:"订单编号"`
		FrontPhoto     string  `json:"frontPhoto"     valid:""                        description:"车辆前面照片"`
		BackPhoto      string  `json:"backPhoto"      valid:""                        description:"车辆后面照片"`
		LeftPhoto      string  `json:"leftPhoto"      valid:""                        description:"车辆左侧照片"`
		RightPhoto     string  `json:"rightPhoto"     valid:""                        description:"车辆右侧照片"`
		PlatePhoto     string  `json:"platePhoto"     valid:""                        description:"车牌照片"`
		VinPhoto       string  `json:"vinPhoto"       valid:""                        description:"车架号照片"`
		DashboardPhoto string  `json:"dashboardPhoto" valid:""                        description:"仪表照片"`
		InteriorPhoto  string  `json:"interiorPhoto"  valid:""                        description:"内饰照片"`
		TrunkPhoto     string  `json:"trunkPhoto"     valid:""                        description:"后备箱照片"`
		Longitude      float64 `json:"longitude"      valid:"required|between:73,136" description:"经度"`
		Latitude       float64 `json:"latitude"       valid:"required|between:3,54"   description:"纬度"`
	}
	OrderDrivingRes struct{}
)
