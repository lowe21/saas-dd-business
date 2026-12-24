package admin

import (
	"context"
	"fmt"
	"math"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/grand"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/do"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// SMSCode 短信验证码
//
// 参数:
//   - ctx: 上下文
//   - in.PhoneNumber: 手机号码
//
// 返回:
//   - out.Interval: 间隔时间；单位：秒
//   - err: 错误
func (a *Admin) SMSCode(ctx context.Context, in *dto.AdminSMSCodeIn) (out *dto.AdminSMSCodeOut, err error) {
	adminInfoOut, err := service.Admin().InfoByPhoneNumberOrNil(ctx, &dto.AdminInfoByPhoneNumberIn{
		PhoneNumber: in.PhoneNumber,
	})
	if err != nil {
		return
	}
	if adminInfoOut == nil {
		err = errcode.New(errcode.ErrNotFound, "账号不存在")
		return
	}
	if adminInfoOut.Status == constant.AdminStatusDisabled {
		err = errcode.New(errcode.ErrValidationFailed, "账号已禁用")
		return
	}

	now := gtime.Now()

	adminVerifyEntity, err := model.FindOne[po.AdminVerify](ctx, dao.AdminVerify, model.WithUK(gdb.Map{
		dao.AdminVerify.AdminId: adminInfoOut.AdminID,
	}))
	if err != nil {
		return
	}
	if !adminVerifyEntity.LockedAt.IsZero() {
		unlockAt := adminVerifyEntity.LockedAt.Add(constant.AdminLoginLockTTL)
		if unlockAt.After(now) {
			err = errcode.New(errcode.ErrValidationFailed, fmt.Sprintf("尝试次数过多，请在%.f分钟后再试", math.Ceil(unlockAt.Sub(now).Minutes())))
			return
		}
	}

	adminSMSEntity, err := model.FindOne[po.AdminSms](ctx, dao.AdminSms, model.WithUK(gdb.Map{
		dao.AdminSms.AdminId: adminInfoOut.AdminID,
	}))
	if err != nil {
		return
	}
	if adminSMSEntity != nil && !adminSMSEntity.SentAt.IsZero() {
		resendAt := adminSMSEntity.SentAt.Add(constant.SMSCodeInterval)
		if resendAt.After(now) {
			err = errcode.New(errcode.ErrValidationFailed, fmt.Sprintf("发送过于频繁，请在%.f秒后重试", math.Ceil(resendAt.Sub(now).Seconds())))
			return
		}
	}

	smsCode := grand.Digits(6)
	expiredAt := now.Add(constant.SMSCodeExpires)
	if adminSMSEntity != nil && adminSMSEntity.SmsCode != "" && !adminSMSEntity.ExpiredAt.IsZero() && adminSMSEntity.ExpiredAt.After(now) {
		smsCode = adminSMSEntity.SmsCode
		expiredAt = adminSMSEntity.ExpiredAt
	}

	if _, err = model.Insert[po.AdminSms](ctx, dao.AdminSms, &do.AdminSms{
		AdminId:   adminInfoOut.AdminID,
		SmsCode:   smsCode,
		SentAt:    now,
		ExpiredAt: expiredAt,
	}, model.WithInvalidateUK(gdb.Map{
		dao.AdminSms.AdminId: adminInfoOut.AdminID,
	}), model.WithDuplicate(gdb.Map{
		dao.AdminSms.AdminId:   gdb.Raw(dao.AdminSms.AdminId),
		dao.AdminSms.SmsCode:   dao.AdminSms.SmsCode,
		dao.AdminSms.SentAt:    dao.AdminSms.SentAt,
		dao.AdminSms.ExpiredAt: dao.AdminSms.ExpiredAt,
		dao.AdminSms.Version:   model.Increment(dao.AdminSms.Version, 1),
	})); err != nil {
		return
	}

	if _, err = service.MQ().SMSSend(ctx, &dto.MQSMSSendIn{
		PhoneNumber: in.PhoneNumber,
		TemplateID:  constant.SMSCodeTemplateID,
		TemplateContent: g.Map{
			"code": smsCode,
		},
	}); err != nil {
		return
	}

	return &dto.AdminSMSCodeOut{
		Interval: gconv.Int(constant.SMSCodeInterval.Seconds()),
	}, nil
}
