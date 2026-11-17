package user

import (
	"context"

	"saas-dd-business/api/user/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) SettingInfo(ctx context.Context, req *v1.SettingInfoReq) (res *v1.SettingInfoRes, err error) {
	userSettingInfoOut, err := service.User().SettingInfo(ctx, &dto.UserSettingInfoIn{
		UserID: req.IdentityID,
	})
	if err != nil {
		return
	}

	return &v1.SettingInfoRes{
		FriendHelpCall:  userSettingInfoOut.FriendHelpCall,
		TravelRecording: userSettingInfoOut.TravelRecording,
		TravelSharing:   userSettingInfoOut.TravelSharing,
	}, nil
}
