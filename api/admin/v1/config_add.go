package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	ConfigAddReq struct {
		g.Meta `method:"post" path:"/config/add" auth:"true" security:"jwt" tags:"管理员" summary:"添加配置"`
		*jwt.Payload
		Region            *ConfigRegion             `json:"region"            valid:"required"                             description:"区域"`
		DriverEmployments []*ConfigDriverEmployment `json:"driverEmployments" valid:"required|length:2,2|foreach|required" description:"司机用工"`
		OrderMode         *ConfigOrderMode          `json:"orderMode"         valid:"required"                             description:"订单模式"`
	}
	ConfigAddRes struct {
		RegionID string `json:"regionID" description:"区域编号"`
	}
	ConfigRegion struct {
		RegionCode  string             `json:"regionCode"  valid:"required|max-length:6"  description:"区域编码"`
		RegionName  string             `json:"regionName"  valid:"required|max-length:20" description:"区域名称"`
		RegionFence *ConfigRegionFence `json:"regionFence" valid:"required"               description:"区域围栏；格式：GeoJSON"`
		Status      bool               `json:"status"      valid:"required|boolean"       description:"状态；true=启用，false=禁用"`
		Sort        int                `json:"sort"        valid:"between:0,99999"        description:"排序"`
	}
	ConfigRegionFence struct {
		Type        string        `json:"type"        valid:"required|in:Polygon"           description:"几何类型"`
		Coordinates [][][]float64 `json:"coordinates" valid:"required|foreach|min-length:4" description:"坐标"`
	}
	ConfigDriverEmployment struct {
		EmploymentType  string  `json:"employmentType"  valid:"required|in:FULL_TIME,PART_TIME" description:"用工类型；FULL_TIME=全职，PART_TIME=兼职"`
		MonthlyFee      float64 `json:"monthlyFee"      valid:"min:0"                           description:"包月费用；单位：元/月"`
		CommissionRatio float64 `json:"commissionRatio" valid:"between:0,100"                   description:"抽成比例；单位：百分比/单"`
		CommissionFee   float64 `json:"commissionFee"   valid:"min:0"                           description:"抽成费用；单位：元/单"`
		Status          bool    `json:"status"          valid:"required|boolean"                description:"状态；true=启用，false=禁用"`
	}
	ConfigOrderMode struct {
		ModeName               string                            `json:"modeName"               valid:"required|max-length:20"                            description:"模式名称"`
		RuleDetails            []*ConfigOrderModeRuleItem        `json:"ruleDetails"            valid:"required|foreach|required"                         description:"规则明细"`
		ExtraCommissions       []*ConfigOrderModeExtraCommission `json:"extraCommissions"       valid:"foreach|required"                                  description:"额外抽成"`
		DirectionPolicy        string                            `json:"directionPolicy"        valid:"required|in:DEFAULT,SHORT_DISTANCE,LEAST_DURATION" description:"导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少"`
		DispatchPolicy         string                            `json:"dispatchPolicy"         valid:"required|in:SYSTEM,MIXED,GRAB"                     description:"派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=抢单"`
		IsUploadAroundPhoto    bool                              `json:"isUploadAroundPhoto"    valid:"required|boolean"                                  description:"是否上传车辆四周照片"`
		IsUploadPlatePhoto     bool                              `json:"isUploadPlatePhoto"     valid:"required|boolean"                                  description:"是否上传车牌照片"`
		IsUploadVinPhoto       bool                              `json:"isUploadVinPhoto"       valid:"required|boolean"                                  description:"是否上传车架号照片"`
		IsUploadDashboardPhoto bool                              `json:"isUploadDashboardPhoto" valid:"required|boolean"                                  description:"是否上传仪表照片"`
		IsUploadInteriorPhoto  bool                              `json:"isUploadInteriorPhoto"  valid:"required|boolean"                                  description:"是否上传内饰照片"`
		IsUploadTrunkPhoto     bool                              `json:"isUploadTrunkPhoto"     valid:"required|boolean"                                  description:"是否上传后备箱照片"`
		Status                 bool                              `json:"status"                 valid:"required|boolean"                                  description:"状态；true=启用，false=禁用"`
	}
	ConfigOrderModeRuleItem struct {
		StartTime                      string  `json:"startTime"                      valid:"required|date-format:H:i" description:"开始时间；格式：HH:mm"`
		EndTime                        string  `json:"endTime"                        valid:"required|date-format:H:i" description:"结束时间；格式：HH:mm"`
		StartingPriceInRegion          float64 `json:"startingPriceInRegion"          valid:"required|min:0.01"        description:"区域内起步价；单位：元"`
		StartingPriceInRegionMileage   float64 `json:"startingPriceInRegionMileage"   valid:"min:0"                    description:"区域内起步价包含里程；单位：公里"`
		StartingPriceInRegionDuration  int     `json:"startingPriceInRegionDuration"  valid:"min:0"                    description:"区域内起步价包含时长；单位：分钟"`
		StartingPriceOutRegion         float64 `json:"startingPriceOutRegion"         valid:"required|min:0.01"        description:"区域外起步价；单位：元"`
		StartingPriceOutRegionMileage  float64 `json:"startingPriceOutRegionMileage"  valid:"min:0"                    description:"区域外起步价包含里程；单位：公里"`
		StartingPriceOutRegionDuration int     `json:"startingPriceOutRegionDuration" valid:"min:0"                    description:"区域外起步价包含时长；单位：分钟"`
		MileagePrice                   float64 `json:"mileagePrice"                   valid:"min:0"                    description:"里程费；单位：元/公里"`
		DurationPrice                  float64 `json:"durationPrice"                  valid:"min:0"                    description:"时长费；单位：元/分钟"`
		FreeWaitingDuration            int     `json:"freeWaitingDuration"            valid:"min:0"                    description:"免费等候时长；单位：分钟"`
		WaitingPrice                   float64 `json:"waitingPrice"                   valid:"min:0"                    description:"等候费；单位：元/分钟"`
	}
	ConfigOrderModeExtraCommission struct {
		EmploymentType  string  `json:"employmentType"  valid:"required|in:FULL_TIME,PART_TIME" description:"用工类型；FULL_TIME=全职，PART_TIME=兼职"`
		CommissionRatio float64 `json:"commissionRatio" valid:"between:0,100"                   description:"抽成比例；单位：百分比/单"`
		CommissionFee   float64 `json:"commissionFee"   valid:"min:0"                           description:"抽成费用；单位：元/单"`
	}
)
