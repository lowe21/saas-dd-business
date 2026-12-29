package v1

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	OrderRecordingUploadReq struct {
		g.Meta `method:"post" path:"/order/recording/upload" upload:"true" auth:"true" security:"jwt" tags:"用户" summary:"订单录音上传"`
		*jwt.Payload
		OrderID           string            `json:"orderID"           valid:"required"       description:"订单编号"`
		RecordingFile     *ghttp.UploadFile `json:"recordingFile"     valid:"required"       description:"录音文件"`
		RecordingDuration int               `json:"recordingDuration" valid:"required|min:0" description:"录音时长；单位：秒"`
	}
	OrderRecordingUploadRes struct{}
)
