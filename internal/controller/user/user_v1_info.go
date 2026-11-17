package user

import (
	"context"

	"github.com/gogf/gf/v2/text/gstr"

	"saas-dd-business/api/user/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) Info(ctx context.Context, req *v1.InfoReq) (res *v1.InfoRes, err error) {
	userInfoOut, err := service.User().Info(ctx, &dto.UserInfoIn{
		UserID: req.IdentityID,
	})
	if err != nil {
		return
	}

	return &v1.InfoRes{
		PhoneNumber: gstr.HideStr(userInfoOut.PhoneNumber, 40, "*"),
		Name:        userInfoOut.Name,
		Gender:      userInfoOut.Gender,
	}, nil
}
