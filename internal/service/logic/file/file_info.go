package file

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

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
func (f *File) Info(ctx context.Context, in *dto.FileInfoIn) (out *dto.FileInfoOut, err error) {
	out, err = service.File().InfoOrNil(ctx, in)
	if err != nil {
		return
	}
	if out == nil {
		err = errcode.New(errcode.ErrNotFound, "文件不存在")
	}

	return
}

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
func (f *File) InfoOrNil(ctx context.Context, in *dto.FileInfoIn) (out *dto.FileInfoOut, err error) {
	entity, err := model.FindOne[po.File](ctx, dao.File, model.WithUK(gdb.Map{
		dao.File.FileId: in.FileID,
	}))
	if err != nil || entity == nil {
		return
	}

	return &dto.FileInfoOut{
		ProviderName: entity.ProviderName,
		BucketName:   entity.BucketName,
		Hash:         entity.Hash,
		Name:         entity.Name,
		OriginalName: entity.OriginalName,
		Size:         entity.Size,
		MIMEType:     entity.MimeType,
	}, nil
}
