package oss

import (
	"github.com/gogf/gf/v2/net/ghttp"
)

type (
	GetBucketParam struct {
		BucketName string
	}
	GetBucketResult struct {
		Domains []string
		Private bool
	}
)

type (
	CreateBucketParam struct {
		BucketName string
		Region     string
	}
	CreateBucketResult struct{}
)

type (
	GetObjectParam struct {
		BucketName string
		Key        string
	}
	GetObjectResult struct {
		Hash       string
		Size       int64
		MimeType   string
		UploadedAt string
		ExpiredAt  string
	}
)

type (
	DeleteObjectParam struct {
		BucketName string
		Key        string
	}
	DeleteObjectResult struct{}
)

type (
	ObjectURLParam struct {
		BucketName string
		Key        string
	}
	ObjectURLResult struct {
		URL string
	}
)

type (
	UploadTokenParam  struct{}
	UploadTokenResult struct {
		Token string
	}
)

type (
	UploadParam struct {
		File       *ghttp.UploadFile
		Metadata   map[string]string
		OnProgress func(uploaded, total uint64)
	}
	UploadResult struct {
		UUID       string
		BucketName string
		Hash       string
		Key        string
		Name       string
		Size       int64
		MimeType   string
	}
)
