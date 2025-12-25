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

	"gorm.io/gorm"
)

func PhoneBind(ctx context.Context, req *contracts.PhoneBindReq) (*contracts.PhoneBindResp, error) {
	resp := new(contracts.PhoneBindResp)
	s, err := verifyCode(ctx, auth.BindPhone, req.AreaCode, req.Phone, req.SMSCode)
	if err != nil {
		return nil, err
	}
	if !s.OK() {
		return state.Fail(resp, s), nil
	}
	if req.MemberID <= 0 {
		return nil, errors.New("empty member ID")
	}
	blob, digest, err := kms_rpcx.Encrypt(ctx, req.Phone, kms.PurposeMemberPhone, kms.MemberPhoneEntity(req.AreaCode, req.Phone))
	if err != nil {
		return nil, err
	}
	owner := new(model.Member)
	if err = owner.GetByPhone(ctx, dbs.Member, req.AreaCode, digest); err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
	}
	if owner.ID > 0 {
		if owner.ID == req.MemberID {
			return state.Fail(resp, state.PhoneBound()), nil
		} else {
			return state.Fail(resp, state.PhoneBoundConflict()), nil
		}
	}
	affected, err := owner.BindPhone(ctx, dbs.Member, req.MemberID, req.AreaCode, blob, digest)
	if err != nil {
		if errs.IsDuplicateErr(err) {
			return state.Fail(resp, state.PhoneBoundConflict()), nil
		}
		return nil, err
	}
	if affected == 0 {
		return state.Fail(resp, state.PhoneBound()), nil
	}
	return state.OK(resp), nil
}
