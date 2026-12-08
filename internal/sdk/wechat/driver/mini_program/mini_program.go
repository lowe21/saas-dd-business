package mini_program

import (
	"context"

	"github.com/silenceper/wechat/v2/miniprogram"

	"saas-dd-business/internal/constant"
)

type MiniProgram struct {
	options     *Options
	miniProgram *miniprogram.MiniProgram
}

func (m *MiniProgram) Login(ctx context.Context, param *LoginParam) (result *LoginResult, err error) {
	authResult, err := m.miniProgram.GetAuth().Code2SessionContext(ctx, param.Code)
	if err != nil {
		return
	}

	decryptResult, err := m.miniProgram.GetEncryptor().Decrypt(authResult.SessionKey, param.EncryptedData, param.IV)
	if err != nil {
		return
	}

	gender := ""
	if decryptResult.Gender == 1 {
		gender = constant.GenderTypeMale
	}
	if decryptResult.Gender == 2 {
		gender = constant.GenderTypeFemale
	}

	return &LoginResult{
		OpenID:      authResult.OpenID,
		UnionID:     authResult.UnionID,
		PhoneNumber: decryptResult.PhoneNumber,
		NickName:    decryptResult.NickName,
		Gender:      gender,
		AvatarURL:   decryptResult.AvatarURL,
	}, nil
}
