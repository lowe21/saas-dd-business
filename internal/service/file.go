// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	"saas-dd-business/internal/service/dto"
)

type (
	IFile interface {
		// Info 文件信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.FileID: 文件编号
		//
		// 返回:
		//   - out.ProviderName: 提供商名称
		//   - out.BucketName: 空间名称
		//   - out.Hash: 哈希
		//   - out.Name: 文件名
		//   - out.OriginalName: 原文件名
		//   - out.Size: 大小；单位：字节
		//   - out.MimeType: MIME类型
		//   - err: 错误
		Info(ctx context.Context, in *dto.FileInfoIn) (out *dto.FileInfoOut, err error)
		// InfoOrNil 文件信息，不存在则返回nil
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.FileID: 文件编号
		//
		// 返回:
		//   - out.ProviderName: 提供商名称
		//   - out.BucketName: 空间名称
		//   - out.Hash: 哈希
		//   - out.Name: 文件名
		//   - out.OriginalName: 原文件名
		//   - out.Size: 大小；单位：字节
		//   - out.MimeType: MIME类型
		//   - err: 错误
		InfoOrNil(ctx context.Context, in *dto.FileInfoIn) (out *dto.FileInfoOut, err error)
		// Upload 文件上传
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.File: 文件
		//
		// 返回:
		//   - out.FileID: 文件编号
		//   - out.FileURL: 文件URL
		//   - err: 错误
		Upload(ctx context.Context, in *dto.FileUploadIn) (out *dto.FileUploadOut, err error)
		// URL 文件URL
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.FileID: 文件编号
		//
		// 返回:
		//   - out.FileURL: 文件URL
		//   - err: 错误
		URL(ctx context.Context, in *dto.FileURLIn) (out *dto.FileURLOut, err error)
	}
)

var (
	localFile IFile
)

func File() IFile {
	if localFile == nil {
		panic("implement not found for interface IFile, forgot register?")
	}
	return localFile
}

func RegisterFile(i IFile) {
	localFile = i
}
