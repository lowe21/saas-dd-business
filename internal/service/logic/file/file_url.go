package file

import (
	"context"

	"saas-dd-business/internal/sdk/oss"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// URL 文件URL
//
// 参数:
//   - ctx: 上下文
//   - in.FileID: 文件编号
//
// 返回:
//   - out.FileURL: 文件URL
//   - err: 错误
func (f *File) URL(ctx context.Context, in *dto.FileURLIn) (out *dto.FileURLOut, err error) {
	fileInfoOut, err := service.File().Info(ctx, &dto.FileInfoIn{
		FileID: in.FileID,
	})
	if err != nil {
		return
	}

	instance, err := oss.Instance(
		oss.WithProviderName(fileInfoOut.ProviderName),
	)
	if err != nil {
		return
	}

	objectURLResult, err := instance.ObjectURL(ctx, &oss.ObjectURLParam{
		BucketName: fileInfoOut.BucketName,
		Key:        fileInfoOut.Name,
	})
	if err != nil {
		return
	}

	return &dto.FileURLOut{
		FileURL: objectURLResult.URL,
	}, nil
}
