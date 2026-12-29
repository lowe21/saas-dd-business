// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderRecording is the golang structure of table dd_order_recording for DAO operations like Where/Data.
type OrderRecording struct {
	g.Meta            `orm:"table:dd_order_recording, do:true"`
	Id                any         // 自增编号
	OrderId           any         // 订单编号
	UploaderId        any         // 上传人编号
	UploaderType      any         // 上传人类型；USER=用户，DRIVER=司机
	RecordingFile     any         // 录音文件
	RecordingDuration any         // 录音时长；单位：秒
	CreatedAt         *gtime.Time // 创建时间
	UpdatedAt         *gtime.Time // 更新时间
	Version           any         // 版本
}
