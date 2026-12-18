package zhutong

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gogf/gf/v2/crypto/gmd5"
	"github.com/gogf/gf/v2/net/gclient"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/text/gregex"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"

	"github.com/lowe21/lxv/pkg/errcode"

	"saas-dd-business/internal/sdk/sms"
)

type ZhuTong struct {
	options *Options
	client  *gclient.Client
}

func (z *ZhuTong) Send(ctx context.Context, param *sms.SendParam) (result *sms.SendResult, err error) {
	tKey := gtime.TimestampStr()
	rawResult := &SendSmsTpResult{}

	if err = z.httpPost(ctx, "/sendSmsTp", &SendSmsTpParams{
		Username:  z.options.Username,
		Password:  z.generatePassword(tKey),
		Signature: z.options.Signature,
		TKey:      tKey,
		TpID:      param.TemplateID,
		Records: []*SendSmsTpRecord{
			{
				Mobile:    param.PhoneNumber,
				TpContent: param.TemplateContent,
			},
		},
	}, rawResult); err != nil {
		return
	}

	return &sms.SendResult{
		MessageID: rawResult.MsgID,
	}, nil
}

func (z *ZhuTong) generatePassword(tKey string) (password string) {
	return gmd5.MustEncrypt(gmd5.MustEncrypt(z.options.Password) + tKey)
}

func (z *ZhuTong) buildURL(path string) (url string) {
	if !gregex.IsMatchString(`^https?://`, path) {
		url = gstr.TrimRight(z.options.APIBaseURL, "/") + "/" + gstr.TrimLeft(path, "/")
	} else {
		url = path
	}

	return
}

func (z *ZhuTong) httpPost(ctx context.Context, path string, params, pointer any) (err error) {
	response, err := z.client.Post(ctx, z.buildURL(path), params)
	if err != nil {
		return
	}
	defer func() {
		_ = response.Close()
	}()

	if z.options.Debug {
		response.RawDump()
	}

	return z.parseResponse(response, pointer)
}

func (z *ZhuTong) parseResponse(response *gclient.Response, pointer any) (err error) {
	if response.StatusCode != http.StatusOK {
		return errcode.New(errcode.ErrGateway, fmt.Sprintf("HTTP %d %s", response.StatusCode, http.StatusText(response.StatusCode)))
	}

	data := response.ReadAll()

	result := &CommonResult{}
	if err = gconv.Scan(data, result); err != nil {
		return
	}

	switch result.Code {
	case 200:
		if pointer != nil {
			err = gconv.Scan(data, pointer)
		}
	default:
		err = errcode.ErrBusinessFailed
		if result.Msg != "" {
			err = errcode.New(err, result.Msg)
		}
	}

	return
}
