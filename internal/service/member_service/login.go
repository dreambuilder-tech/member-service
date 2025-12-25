package member_service

import (
	"context"
	"errors"
	"member-service/internal/caches"
	"member-service/internal/model"
	"time"
	"wallet/common-lib/config"
	"wallet/common-lib/consts/auth"
	"wallet/common-lib/consts/memberc"
	"wallet/common-lib/consts/rds_keys"
	"wallet/common-lib/dbs"
	"wallet/common-lib/dto/res_dto/state"
	"wallet/common-lib/env"
	"wallet/common-lib/rdb"
	"wallet/common-lib/rpcx/contracts"
	"wallet/common-lib/rpcx/kms_rpcx"
	"wallet/common-lib/utils/bcryptx"
	"wallet/common-lib/utils/sms"
	"wallet/common-lib/zapx"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func Login(ctx context.Context, req *contracts.MemberLoginReq) (*contracts.MemberLoginResp, error) {
	var (
		member = new(model.Member)
		resp   = new(contracts.MemberLoginResp)
	)
	switch req.Type {
	case auth.Account:
		if req.Account == "" || req.Password == "" {
			return state.Fail(resp, state.InvalidParam()), nil
		}
		if err := member.GetByAccount(ctx, dbs.Member, req.Account); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return state.Fail(resp, state.MemberNotFound()), nil
			}
			return nil, err
		}
		if s := canLogin(ctx, member); !s.OK() {
			return state.Fail(resp, s), nil
		}
		s, err := verifyPwd(ctx, req.Account, req.Password, member)
		if err != nil {
			return nil, err
		}
		if !s.OK() {
			return state.Fail(resp, s), nil
		}
	case auth.PhoneSms:
		s, err := verifyCode(ctx, auth.Login, req.AreaCode, req.Phone, req.SMSCode)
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
		if err = member.GetByPhone(ctx, dbs.Member, req.AreaCode, digest); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return state.Fail(resp, state.MemberNotFound()), nil
			}
			return nil, err
		}
		if s := canLogin(ctx, member); !s.OK() {
			return state.Fail(resp, s), nil
		}
	case auth.PhonePwd:
		if s := verifyPhone(req.AreaCode, req.Phone); !s.OK() {
			return state.Fail(resp, s), nil
		}
		digest, err := kms_rpcx.Digest(ctx, req.Phone)
		if err != nil {
			return nil, err
		}
		if err = member.GetByPhone(ctx, dbs.Member, req.AreaCode, digest); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return state.Fail(resp, state.MemberNotFound()), nil
			}
			return nil, err
		}
		if s := canLogin(ctx, member); !s.OK() {
			return state.Fail(resp, s), nil
		}
		s, err := verifyPwd(ctx, req.Account, req.Password, member)
		if err != nil {
			return nil, err
		}
		if !s.OK() {
			return state.Fail(resp, s), nil
		}
	default:
		return nil, errors.New("unsupported type")
	}

	return afterLogin(ctx, member)
}

func canLogin(_ context.Context, member *model.Member) *state.State {
	switch member.Status {
	case memberc.StatusLoginFrozen:
		return state.LoginFrozen()
	case memberc.StatusManualFrozen:
		return state.MunalFrozen()
	case memberc.StatusBanned:
		return state.UserBanned()
	default:
		return state.Success()
	}
}

func verifyCode(ctx context.Context, purpose auth.SmsPurpose, area, phone, smsCode string) (*state.State, error) {
	if smsCode == "" {
		return state.InvalidParam(), nil
	}
	if s := verifyPhone(area, phone); !s.OK() {
		return s, nil
	}
	if env.Test() && smsCode == "888888" {
		return state.Success(), nil
	}
	code, err := rdb.Client.Get(ctx, rds_keys.SendSms(purpose, area, phone)).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return state.CodeExpired(), nil
		}
		return nil, err
	}
	if code != smsCode {
		return state.WrongCode(), nil
	}
	return state.Success(), nil
}

func verifyPwd(ctx context.Context, account, pwd string, member *model.Member) (*state.State, error) {
	ch := caches.NewLoginAttempt(ctx, rdb.Client, account, 24*time.Hour)
	if !bcryptx.Check(member.Password, pwd) {
		d, err := ch.Incr()
		if err != nil {
			return nil, err
		}
		mx := config.ServiceConf.MaxReTryLoginTimes()
		if d >= mx {
			if _, err = member.UpdateStatus(ctx, dbs.Member, member.ID, int(memberc.StatusLoginFrozen)); err != nil {
				return nil, err
			}
			_ = ch.Remove()
			return state.LoginFrozen(), nil
		}
		left := mx - d
		return state.WrongPassword(left), nil
	}
	_ = ch.Remove()
	return state.Success(), nil
}

func verifyPhone(area, phone string) *state.State {
	if area == "" || phone == "" {
		return state.InvalidParam()
	}
	if !sms.ValidArea(area) || !sms.ValidPhone(phone) {
		return state.InvalidParam()
	}
	return state.Success()
}

func verifyAccFormat(acc string) bool {
	if acc == "" {
		return false
	}
	if len(acc) < 6 || len(acc) > 18 {
		return false
	}
	// 账号格式: 字母、数字、下划线，必须以字母开头
	firstChar := acc[0]
	if !((firstChar >= 'a' && firstChar <= 'z') || (firstChar >= 'A' && firstChar <= 'Z')) {
		return false
	}
	for _, c := range acc {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_') {
			return false
		}
	}
	return true
}

func verifyPwdFormat(pwd string) bool {
	if pwd == "" {
		return false
	}
	if len(pwd) < 8 || len(pwd) > 20 {
		return false
	}
	// 密码格式: 至少包含字母和数字
	hasLetter := false
	hasDigit := false
	for _, c := range pwd {
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') {
			hasLetter = true
		}
		if c >= '0' && c <= '9' {
			hasDigit = true
		}
	}
	return hasLetter && hasDigit
}

func afterLogin(ctx context.Context, member *model.Member) (*contracts.MemberLoginResp, error) {
	if err := member.UpdateLoginInfo(ctx, dbs.Member, member.ID); err != nil {
		zapx.ErrorCtx(ctx, "update login info error", zap.Error(err))
	}
	return convertToResp(member), nil
}

func convertToResp(m *model.Member) *contracts.MemberLoginResp {
	return &contracts.MemberLoginResp{
		BaseResp: state.BaseResp{
			State: state.Success(),
		},
		ID:        m.ID,
		Nickname:  m.Nickname,
		Avatar:    m.Avatar,
		Lang:      m.Lang,
		CreatedAt: m.CreatedAt.Unix(),
	}
}
