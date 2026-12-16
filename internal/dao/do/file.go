// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// File is the golang structure of table dd_file for DAO operations like Where/Data.
type File struct {
	g.Meta       `orm:"table:dd_file, do:true"`
	Id           any         // 自增编号
	FileId       any         // 文件编号
	ProviderName any         // 提供商名称
	BucketName   any         // 空间名称
	Hash         any         // 哈希
	Name         any         // 文件名
	OriginalName any         // 原文件名
	Size         any         // 大小；单位：字节
	MimeType     any         // MIME类型
	IsUsed       any         // 是否已使用；0=否，1=是
	CreatedAt    *gtime.Time // 创建时间
	UpdatedAt    *gtime.Time // 更新时间
	Version      any         // 版本
}
