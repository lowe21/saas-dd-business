package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	StatisticsDailyInfoReq struct {
		g.Meta `method:"post" path:"/statistics/daily/info" auth:"true" security:"jwt" tags:"司机" summary:"每日统计信息"`
		*jwt.Payload
		Date string `json:"date" valid:"date-format:Y-m-d" description:"日期"`
	}
	StatisticsDailyInfoRes struct {
		Date           string  `json:"date"           description:"日期"`
		OrderCount     int     `json:"orderCount"     description:"订单数"`
		IncomeAmount   float64 `json:"incomeAmount"   description:"收入金额；单位：元"`
		OnlineDuration float64 `json:"onlineDuration" description:"在线时长；单位：小时"`
	}
)
