package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	OrderBillingInfoReq struct {
		g.Meta `method:"post" path:"/order/billing/info" auth:"true" security:"jwt" tags:"管理员" summary:"订单计费信息"`
		*jwt.Payload
		OrderID string `json:"orderID" valid:"required" description:"订单编号"`
	}
	OrderBillingInfoRes struct {
		DrivingMileage  float64                `json:"drivingMileage"  description:"行驶里程；单位：公里"`
		DrivingDuration int                    `json:"drivingDuration" description:"行驶时长；单位：分钟"`
		WaitingDuration int                    `json:"waitingDuration" description:"等候时长；单位：分钟"`
		FeeDetails      []*OrderBillingFeeItem `json:"feeDetails"      description:"费用明细"`
		TotalAmount     float64                `json:"totalAmount"     description:"总金额；单位：元"`
		Status          string                 `json:"status"          description:"状态；NOT_STARTED=未计费，IN_PROGRESS=计费中，FINISHED=计费结束"`
	}
	OrderBillingFeeItem struct {
		FeeCode     string  `json:"feeCode"     description:"费用编码"`
		FeeName     string  `json:"feeName"     description:"费用名称"`
		FeeDescribe string  `json:"feeDescribe" description:"费用描述"`
		FeeAmount   float64 `json:"feeAmount"   description:"费用金额；单位：元"`
	}
)
