package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	DriverListReq struct {
		g.Meta `method:"post" path:"/driver/list" auth:"true" security:"jwt" tags:"管理员" summary:"司机列表"`
		*jwt.Payload
		StartAt                string `json:"startAt"                valid:"required-with:endAt|date-format:Y-m-d|before-equal:endAt"    description:"开始时间"`
		EndAt                  string `json:"endAt"                  valid:"required-with:startAt|date-format:Y-m-d|after-equal:startAt" description:"结束时间"`
		Keyword                string `json:"keyword"                valid:""                                                            description:"司机编号/手机号码/名称"`
		RegionID               string `json:"regionID"               valid:""                                                            description:"区域编号"`
		EmploymentType         string `json:"employmentType"         valid:"in:FULL_TIME,PART_TIME"                                      description:"用工类型；FULL_TIME=全职，PART_TIME=兼职"`
		EmploymentSignupStatus string `json:"employmentSignupStatus" valid:"in:SIGNED,UNSIGNED,EXPIRED"                                  description:"用工签约状态；SIGNED=已签约，UNSIGNED=未签约，EXPIRED=已过期"`
		Status                 string `json:"status"                 valid:"in:UNJOINED,NORMAL,DISABLED"                                 description:"状态；UNJOINED=未入驻，NORMAL=正常，DISABLED=已禁用"`
		PageNo                 int    `json:"pageNo"                 valid:"min:1"                                                       description:"页码" default:"1"`
		PageSize               int    `json:"pageSize"               valid:"between:1,50"                                                description:"每页条数" default:"10"`
	}
	DriverListRes struct {
		List       []*DriverItem `json:"list"       description:"列表"`
		TotalCount int           `json:"totalCount" description:"总行数"`
	}
	DriverItem struct {
		DriverID               string  `json:"driverID"               description:"司机编号"`
		RegionID               string  `json:"regionID"               description:"区域编号"`
		RegionName             string  `json:"regionName"             description:"区域名称"`
		PhoneNumber            string  `json:"phoneNumber"            description:"手机号码"`
		Name                   string  `json:"name"                   description:"名称"`
		Gender                 string  `json:"gender"                 description:"性别；MALE=男，FEMALE=女"`
		Rate                   float64 `json:"rate"                   description:"评分"`
		ServiceCount           int     `json:"serviceCount"           description:"服务次数"`
		Balance                float64 `json:"balance"                description:"余额；单位：元"`
		EmploymentType         string  `json:"employmentType"         description:"用工类型；FULL_TIME=全职，PART_TIME=兼职"`
		EmploymentSignupStatus string  `json:"employmentSignupStatus" description:"用工签约状态；SIGNED=已签约，UNSIGNED=未签约，EXPIRED=已过期"`
		ExpiredAt              string  `json:"expiredAt"              description:"到期时间"`
		Status                 string  `json:"status"                 description:"状态；UNJOINED=未入驻，NORMAL=正常，DISABLED=已禁用"`
		DisableReason          string  `json:"disableReason"          description:"禁用原因"`
		CreatedAt              string  `json:"createdAt"              description:"创建时间"`
	}
)
