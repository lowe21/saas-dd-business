// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// File is the golang structure for table file.
type File struct {
	Id           uint64      `json:"id"            orm:"id"            ` // 自增编号
	FileId       string      `json:"file_id"       orm:"file_id"       ` // 文件编号
	ProviderName string      `json:"provider_name" orm:"provider_name" ` // 提供商名称
	BucketName   string      `json:"bucket_name"   orm:"bucket_name"   ` // 空间名称
	Hash         string      `json:"hash"          orm:"hash"          ` // 哈希
	Name         string      `json:"name"          orm:"name"          ` // 文件名
	OriginalName string      `json:"original_name" orm:"original_name" ` // 原文件名
	Size         int64       `json:"size"          orm:"size"          ` // 大小；单位：字节
	MimeType     string      `json:"mime_type"     orm:"mime_type"     ` // MIME类型
	IsUsed       int         `json:"is_used"       orm:"is_used"       ` // 是否已使用；0=否，1=是
	CreatedAt    *gtime.Time `json:"created_at"    orm:"created_at"    ` // 创建时间
	UpdatedAt    *gtime.Time `json:"updated_at"    orm:"updated_at"    ` // 更新时间
	Version      int         `json:"version"       orm:"version"       ` // 版本
}
