package member_service

import (
	"context"
	"errors"
	"member-service/internal/model"
	"time"
	"wallet/common-lib/dbs"
	"wallet/common-lib/kms"
	"wallet/common-lib/natsx"
	"wallet/common-lib/rpcx/contracts"
	"wallet/common-lib/rpcx/kms_rpcx"
	wsproto "wallet/common-lib/wsx/proto"
	"wallet/common-lib/zapx"

	"go.uber.org/zap"
)

func MemberInfos(ctx context.Context, req *contracts.MemberInfoReq) (*contracts.MemberInfosResp, error) {
	resp := &contracts.MemberInfosResp{
		Members: make(map[int64]*contracts.MemberInfoData),
	}
	if len(req.MemberIds) == 0 {
		return resp, nil
	}
	var ptr *model.Member
	members, err := ptr.GetByIDs(ctx, dbs.Member, req.MemberIds)
	if err != nil {
		return nil, err
	}
	for _, v := range members {
		resp.Members[v.ID] = &contracts.MemberInfoData{
			ID:        v.ID,
			Nickname:  v.Nickname,
			Avatar:    v.Avatar,
			Status:    v.Status,
			CreatedAt: v.CreatedAt.Unix(),
		}
	}
	return resp, nil
}

func MemberWsClose(ctx context.Context, req *contracts.MemberWsCloseReq) (*contracts.MemberWsCloseResp, error) {
	args := &wsproto.PushPeerOnlinePayload{
		PeerID:     req.MemberID,
		Online:     false,
		LastSeenAt: time.Now().Unix(),
	}
	if err := natsx.PushPeerOffline(args); err != nil {
		zapx.ErrorCtx(ctx, "push peer offline error", zap.Error(err))
	}
	return nil, nil
}

func MemberIdentity(ctx context.Context, req *contracts.MemberIdentityReq) (*contracts.MemberIdentityResp, error) {
	if req.MemberID <= 0 {
		return nil, errors.New("empty member ID")
	}
	m := new(model.Member)
	if err := m.GetByID(ctx, dbs.Member, req.MemberID); err != nil {
		zapx.ErrorCtx(ctx, "query member error", zap.Error(err))
		return nil, err
	}
	resp := new(contracts.MemberIdentityResp)
	if len(m.RealName) > 0 {
		res, err := kms_rpcx.Decrypt(ctx, m.RealName, kms.PurposeMemberRealName, m.ID)
		if err != nil {
			zapx.ErrorCtx(ctx, "decrypt member real name error", zap.Error(err))
			return nil, err
		}
		resp.RealName = res
	}
	return resp, nil
}

func MemberInfoByPayeeCode(ctx context.Context, req *contracts.MemberInfoByPayeeCodeReq) (*contracts.MemberInfoByPayeeCodeResp, error) {
	if req.PayeeCode == "" {
		return nil, errors.New("empty payee code")
	}
	m := new(model.Member)
	if err := m.GetByPayeeCode(ctx, dbs.Member, req.PayeeCode); err != nil {
		zapx.ErrorCtx(ctx, "query member error", zap.Error(err))
		return nil, err
	}
	resp := &contracts.MemberInfoByPayeeCodeResp{
		MemberInfoData: contracts.MemberInfoData{
			ID:        m.ID,
			Nickname:  m.Nickname,
			Avatar:    m.Avatar,
			Status:    m.Status,
			CreatedAt: m.CreatedAt.Unix(),
		},
	}
	return resp, nil
}
