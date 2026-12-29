// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderRecording is the golang structure for table order_recording.
type OrderRecording struct {
	Id                uint64      `json:"id"                 orm:"id"                 ` // 自增编号
	OrderId           string      `json:"order_id"           orm:"order_id"           ` // 订单编号
	UploaderId        string      `json:"uploader_id"        orm:"uploader_id"        ` // 上传人编号
	UploaderType      string      `json:"uploader_type"      orm:"uploader_type"      ` // 上传人类型；USER=用户，DRIVER=司机
	RecordingFile     string      `json:"recording_file"     orm:"recording_file"     ` // 录音文件
	RecordingDuration int         `json:"recording_duration" orm:"recording_duration" ` // 录音时长；单位：秒
	CreatedAt         *gtime.Time `json:"created_at"         orm:"created_at"         ` // 创建时间
	UpdatedAt         *gtime.Time `json:"updated_at"         orm:"updated_at"         ` // 更新时间
	Version           int         `json:"version"            orm:"version"            ` // 版本
}
