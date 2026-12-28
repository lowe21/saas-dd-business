package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	FileURLReq struct {
		g.Meta `method:"post" path:"/file/url" auth:"true" security:"jwt" tags:"管理员" summary:"文件URL"`
		*jwt.Payload
		FileID string `json:"fileID" valid:"required" description:"文件编号"`
	}
	FileURLRes struct {
		FileURL string `json:"fileURL" description:"文件URL"`
	}
)
