package file

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/do"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/sdk/oss"
	"saas-dd-business/internal/service/dto"
)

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
func (f *File) Upload(ctx context.Context, in *dto.FileUploadIn) (out *dto.FileUploadOut, err error) {
	instance, err := oss.Instance()
	if err != nil {
		return
	}

	uploadResult, err := instance.Upload(ctx, &oss.UploadParam{
		File: in.File,
		Metadata: g.MapStrStr{
			"x-qn-meta-name": in.File.Filename,
		},
	})
	if err != nil {
		return
	}

	if _, err = model.Insert[po.File](ctx, dao.File, &do.File{
		FileId:       uploadResult.UUID,
		ProviderName: instance.ProviderName(),
		BucketName:   uploadResult.BucketName,
		Hash:         uploadResult.Hash,
		Name:         uploadResult.Key,
		OriginalName: uploadResult.Name,
		Size:         uploadResult.Size,
		MimeType:     uploadResult.MimeType,
	}); err != nil {
		return
	}

	objectURLResult, err := instance.ObjectURL(ctx, &oss.ObjectURLParam{
		BucketName: uploadResult.BucketName,
		Key:        uploadResult.Key,
	})
	if err != nil {
		return
	}

	return &dto.FileUploadOut{
		FileID:  uploadResult.UUID,
		FileURL: objectURLResult.URL,
	}, nil
}
