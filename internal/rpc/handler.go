package rpc

import (
	"context"
	"member-service/internal/service/member_service"
	"wallet/common-lib/rpcx/contracts"
)

type Handler struct {
}

func (*Handler) SendSms(ctx context.Context, req *contracts.SendSmsRequest, resp *contracts.SendSmsResp) error {
	r, err := member_service.SendSms(ctx, req)
	if r != nil {
		*resp = *r
	}
	return err
}

func (*Handler) Register(ctx context.Context, req *contracts.RegisterReq, resp *contracts.RegisterResp) error {
	r, err := member_service.Register(ctx, req)
	if r != nil {
		*resp = *r
	}
	return err
}

func (*Handler) Login(ctx context.Context, req *contracts.MemberLoginReq, resp *contracts.MemberLoginResp) error {
	r, err := member_service.Login(ctx, req)
	if r != nil {
		*resp = *r
	}
	return err
}

func (*Handler) ResetPwd(ctx context.Context, req *contracts.ResetPwdReq, resp *contracts.ResetPwdResp) error {
	r, err := member_service.ResetPwd(ctx, req)
	if r != nil {
		*resp = *r
	}
	return err
}

func (*Handler) ChangePwd(ctx context.Context, req *contracts.ChangePwdReq, resp *contracts.ChangePwdResp) error {
	r, err := member_service.ChangePwd(ctx, req)
	if r != nil {
		*resp = *r
	}
	return err
}

func (*Handler) PhoneBind(ctx context.Context, req *contracts.PhoneBindReq, resp *contracts.PhoneBindResp) error {
	r, err := member_service.PhoneBind(ctx, req)
	if r != nil {
		*resp = *r
	}
	return err
}

func (*Handler) MemberInfos(ctx context.Context, req *contracts.MemberInfoReq, resp *contracts.MemberInfosResp) error {
	r, err := member_service.MemberInfos(ctx, req)
	if r != nil {
		*resp = *r
	}
	return err
}

func (*Handler) MemberInfoByPayeeCode(ctx context.Context, req *contracts.MemberInfoByPayeeCodeReq, resp *contracts.MemberInfoByPayeeCodeResp) error {
	r, err := member_service.MemberInfoByPayeeCode(ctx, req)
	if r != nil {
		*resp = *r
	}
	return err
}

func (*Handler) MemberWsClose(ctx context.Context, req *contracts.MemberWsCloseReq, resp *contracts.MemberWsCloseResp) error {
	r, err := member_service.MemberWsClose(ctx, req)
	if r != nil {
		*resp = *r
	}
	return err
}

func (*Handler) MemberIdentity(ctx context.Context, req *contracts.MemberIdentityReq, resp *contracts.MemberIdentityResp) error {
	r, err := member_service.MemberIdentity(ctx, req)
	if r != nil {
		*resp = *r
	}
	return err
}
