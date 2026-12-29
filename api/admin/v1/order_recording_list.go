package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	OrderRecordingListReq struct {
		g.Meta `method:"post" path:"/order/recording/list" auth:"true" security:"jwt" tags:"管理员" summary:"订单录音列表"`
		*jwt.Payload
		OrderID      string `json:"orderID"      valid:"required"                description:"订单编号"`
		UploaderType string `json:"uploaderType" valid:"required|in:USER,DRIVER" description:"上传人类型；USER=用户，DRIVER=司机"`
		PageNo       int    `json:"pageNo"       valid:"min:1"                   description:"页码" default:"1"`
		PageSize     int    `json:"pageSize"     valid:"between:1,50"            description:"每页条数" default:"10"`
	}
	OrderRecordingListRes struct {
		List       []*OrderRecordingItem `json:"list"       description:"列表"`
		TotalCount int                   `json:"totalCount" description:"总数"`
	}
	OrderRecordingItem struct {
		RecordingFile     string `json:"recordingFile"     description:"录音文件"`
		RecordingDuration int    `json:"recordingDuration" description:"录音时长；单位：秒"`
		CreatedAt         string `json:"createdAt"         description:"创建时间"`
	}
)
