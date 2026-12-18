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
	session, err := m.miniProgram.GetAuth().Code2SessionContext(ctx, param.Code)
	if err != nil {
		return
	}

	data, err := m.miniProgram.GetEncryptor().Decrypt(session.SessionKey, param.EncryptedData, param.IV)
	if err != nil {
		return
	}

	gender := ""
	if data.Gender == 1 {
		gender = constant.GenderTypeMale
	}
	if data.Gender == 2 {
		gender = constant.GenderTypeFemale
	}

	return &LoginResult{
		OpenID:      session.OpenID,
		UnionID:     session.UnionID,
		PhoneNumber: data.PhoneNumber,
		NickName:    data.NickName,
		Gender:      gender,
	}, nil
}
