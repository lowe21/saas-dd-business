package order

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/do"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/sdk/oss"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// RecordingUploadByDriver 订单录音上传
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//   - in.OrderID: 订单编号
//   - in.RecordingFile: 录音文件
//   - in.RecordingDuration: 录音时长；单位：秒
//
// 返回:
//   - out: 无
//   - err: 错误
func (o *Order) RecordingUploadByDriver(ctx context.Context, in *dto.OrderRecordingUploadByDriverIn) (out *dto.OrderRecordingUploadByDriverOut, err error) {
	if _, err = service.Order().InfoByDriver(ctx, &dto.OrderInfoByDriverIn{
		DriverID: in.DriverID,
		OrderID:  in.OrderID,
	}); err != nil {
		return
	}

	instance, err := oss.Instance()
	if err != nil {
		return
	}

	uploadResult, err := instance.Upload(ctx, &oss.UploadParam{
		File: in.RecordingFile,
		Metadata: g.MapStrStr{
			"x-qn-meta-name": in.RecordingFile.Filename,
		},
	})
	if err != nil {
		return
	}

	if err = model.Transaction[po.OrderRecording](ctx, dao.OrderRecording, func(ctx context.Context, _ gdb.TX) (err error) {
		if _, err = model.Insert[po.OrderRecording](ctx, dao.OrderRecording, &do.OrderRecording{
			OrderId:           in.OrderID,
			UploaderId:        in.DriverID,
			UploaderType:      constant.IdentityTypeDriver,
			RecordingFile:     uploadResult.UUID,
			RecordingDuration: in.RecordingDuration,
		}); err != nil {
			return
		}

		_, err = model.Insert[po.File](ctx, dao.File, &do.File{
			FileId:       uploadResult.UUID,
			ProviderName: instance.ProviderName(),
			BucketName:   uploadResult.BucketName,
			Hash:         uploadResult.Hash,
			Name:         uploadResult.Key,
			OriginalName: uploadResult.Name,
			Size:         uploadResult.Size,
			MimeType:     uploadResult.MimeType,
			IsUsed:       true,
		})
		return
	}); err != nil {
		return
	}

	return &dto.OrderRecordingUploadByDriverOut{}, nil
}
