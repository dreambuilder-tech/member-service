package member_service

import (
	"context"
	"errors"
	"fmt"
	"member-service/internal/model"
	"time"
	"wallet/common-lib/consts/auth"
	"wallet/common-lib/dbs"
	"wallet/common-lib/dto/res_dto/state"
	"wallet/common-lib/rdb"
	"wallet/common-lib/rpcx/contracts"
	"wallet/common-lib/rpcx/kms_rpcx"
	"wallet/common-lib/utils/bcryptx"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

var resetPwdHashKey = "user:phone:%s:%s"

func ResetPwd(ctx context.Context, req *contracts.ResetPwdReq) (*contracts.ResetPwdResp, error) {
	resp := new(contracts.ResetPwdResp)
	s, err := verifyCode(ctx, auth.ResetPassword, req.AreaCode, req.Phone, req.SMSCode)
	if err != nil {
		return nil, err
	}
	if !s.OK() {
		return state.Fail(resp, s), nil
	}
	digest, err := kms_rpcx.Digest(ctx, req.Phone)
	if err != nil {
		return nil, err
	}
	member := new(model.Member)
	if err = member.GetByPhone(ctx, dbs.Member, req.AreaCode, digest); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return state.Fail(resp, state.PhoneNotFound()), nil
		}
		return nil, err
	}
	if req.Account != "" && member.Account != nil && req.Account != *member.Account {
		return state.Fail(resp, state.WrongBindUser()), nil
	}
	resp.Hash = uuid.NewString()
	key := fmt.Sprintf(resetPwdHashKey, req.AreaCode, req.Phone)
	if err = rdb.Client.Set(ctx, key, resp.Hash, time.Minute*8).Err(); err != nil {
		return nil, err
	}
	return resp, nil
}

func ChangePwd(ctx context.Context, req *contracts.ChangePwdReq) (*contracts.ChangePwdResp, error) {
	var (
		resp = new(contracts.ChangePwdResp)
		rds  = rdb.Client
	)
	if req.Hash == "" {
		return state.Fail(resp, state.InvalidParam()), nil
	}
	if s := verifyPhone(req.AreaCode, req.Phone); !s.OK() {
		return state.Fail(resp, s), nil
	}
	if !verifyPwdFormat(req.Password) {
		return state.Fail(resp, state.WrongPwdFormat()), nil
	}
	key := fmt.Sprintf(resetPwdHashKey, req.AreaCode, req.Phone)
	r, err := rds.Get(ctx, key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return state.Fail(resp, state.RequestExpired()), nil
		}
		return nil, err
	}
	if req.Hash != r {
		rds.Del(ctx, key)
		return state.Fail(resp, state.RequestExpired()), nil
	}
	digest, err := kms_rpcx.Digest(ctx, req.Phone)
	if err != nil {
		return nil, err
	}
	pwd, err := bcryptx.Hash(req.Password)
	if err != nil {
		return nil, err
	}
	m := new(model.Member)
	if err = m.UpdatePassword(ctx, dbs.Member, req.AreaCode, digest, pwd); err != nil {
		return nil, err
	}
	return state.OK(resp), nil
}
