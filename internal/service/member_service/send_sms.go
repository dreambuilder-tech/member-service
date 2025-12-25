package member_service

import (
	"context"
	"wallet/common-lib/consts/rds_keys"
	"wallet/common-lib/dto/res_dto/state"
	"wallet/common-lib/rdb"
	"wallet/common-lib/rpcx/contracts"
	"wallet/common-lib/utils/radx"
	"wallet/common-lib/utils/sms"
)

func SendSms(ctx context.Context, req *contracts.SendSmsRequest) (*contracts.SendSmsResp, error) {
	resp := new(contracts.SendSmsResp)
	if s := verifyPhone(req.Area, req.Number); !s.OK() {
		return state.Fail(resp, s), nil
	}
	key := rds_keys.SendSms(req.Purpose, req.Area, req.Number)
	r, err := rdb.Client.Exists(ctx, key).Result()
	if err != nil {
		return nil, err
	}
	if r == 1 {
		return state.Fail(resp, state.TooManyRequest()), nil
	}
	code, err := radx.GenDigitCode(sms.Digits)
	if err != nil {
		return nil, err
	}
	if err = sms.SendCode(ctx, req.Area, req.Number, code); err != nil {
		return nil, err
	}
	if err = rdb.Client.Set(ctx, key, code, sms.IntervalSecs).Err(); err != nil {
		return nil, err
	}
	return state.OK(resp), nil
}
