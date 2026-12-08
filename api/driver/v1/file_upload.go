package v1

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	FileUploadReq struct {
		g.Meta `method:"post" path:"/file/upload" upload:"true" auth:"true" security:"jwt" tags:"司机" summary:"上传文件"`
		*jwt.Payload
		File *ghttp.UploadFile `json:"file" valid:"required" description:"文件"`
	}
	FileUploadRes struct {
		FileID  string `json:"fileID"  description:"文件编号"`
		FileURL string `json:"fileURL" description:"文件URL"`
	}
)
