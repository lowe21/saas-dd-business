package user

import (
	"context"

	"github.com/gogf/gf/v2/text/gstr"

	"saas-dd-business/api/user/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) BasicInfo(ctx context.Context, req *v1.BasicInfoReq) (res *v1.BasicInfoRes, err error) {
	userInfoOut, err := service.User().Info(ctx, &dto.UserInfoIn{
		UserID: req.IdentityID,
	})
	if err != nil {
		return
	}

	return &v1.BasicInfoRes{
		PhoneNumber: gstr.HideStr(userInfoOut.PhoneNumber, 40, "*"),
		Name:        userInfoOut.Name,
		Gender:      userInfoOut.Gender,
	}, nil
}
