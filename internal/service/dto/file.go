package dto

import (
	"github.com/gogf/gf/v2/net/ghttp"
)

type (
	FileInfoIn struct {
		FileID string // 文件编号
	}
	FileInfoOut struct {
		ProviderName string // 提供商名称
		BucketName   string // 空间名称
		Hash         string // 哈希
		Name         string // 文件名
		OriginalName string // 原文件名
		Size         int64  // 大小；单位：字节
		MIMEType     string // MIME类型
	}
)

type (
	FileUploadIn struct {
		File *ghttp.UploadFile // 文件
	}
	FileUploadOut struct {
		FileID  string // 文件编号
		FileURL string // 文件URL
	}
)

type (
	FileURLIn struct {
		FileID string // 文件编号
	}
	FileURLOut struct {
		FileURL string // 文件URL
	}
)
