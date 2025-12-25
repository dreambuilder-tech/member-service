package member_service

import (
	"context"
	"errors"
	"member-service/internal/model"
	"wallet/common-lib/consts/auth"
	"wallet/common-lib/dbs"
	"wallet/common-lib/dto/res_dto/state"
	"wallet/common-lib/errs"
	"wallet/common-lib/kms"
	"wallet/common-lib/rpcx/contracts"
	"wallet/common-lib/rpcx/kms_rpcx"
	"wallet/common-lib/rpcx/wallet_rpcx"
	"wallet/common-lib/utils/bcryptx"

	"gorm.io/gorm"
)

func Register(ctx context.Context, req *contracts.RegisterReq) (*contracts.RegisterResp, error) {
	var (
		member = new(model.Member)
		resp   = new(contracts.RegisterResp)
	)
	switch req.Type {
	case auth.Account:
		if !verifyAccFormat(req.Account) {
			return state.Fail(resp, state.WrongAccFormat()), nil
		}
		if !verifyPwdFormat(req.Password) {
			return state.Fail(resp, state.WrongPwdFormat()), nil
		}
		if err := member.GetByAccount(ctx, dbs.Member, req.Account); err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, err
			}
		}
		if member.ID > 0 {
			return state.Fail(resp, state.AccountRepeat()), nil
		}
		pwd, err := bcryptx.Hash(req.Password)
		if err != nil {
			return nil, err
		}
		member.Account = &req.Account
		member.Password = pwd

	case auth.PhoneSms:
		s, err := verifyCode(ctx, auth.Register, req.AreaCode, req.Phone, req.SMSCode)
		if err != nil {
			return nil, err
		}
		if !s.OK() {
			return state.Fail(resp, s), nil
		}
		blob, digest, err := kms_rpcx.Encrypt(ctx, req.Phone, kms.PurposeMemberPhone, kms.MemberPhoneEntity(req.AreaCode, req.Phone))
		if err != nil {
			return nil, err
		}
		if err = member.GetByPhone(ctx, dbs.Member, req.AreaCode, digest); err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, err
			}
		}
		if member.ID > 0 {
			return state.Fail(resp, state.AccountRepeat()), nil
		}
		member.AreaCode = &req.AreaCode
		member.Phone = blob
		member.PhoneDigest = digest

	default:
		return state.Fail(resp, state.InvalidParam()), nil
	}

	// create new user.
	if err := member.Create(ctx, dbs.Member); err != nil {
		if errs.IsDuplicateErr(err) {
			return state.Fail(resp, state.AccountRepeat()), nil
		}
		return nil, err
	}

	if err := afterRegister(ctx, member); err != nil {
		return nil, err
	}

	r, err := afterLogin(ctx, member)
	if err != nil {
		return nil, err
	}

	return state.OK(&contracts.RegisterResp{
		MemberLoginResp: *r,
	}), nil
}

func afterRegister(ctx context.Context, member *model.Member) error {
	if err := wallet_rpcx.CreateWallet(ctx, member.ID); err != nil {
		return err
	}
	return nil
}
