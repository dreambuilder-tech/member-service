package model

import (
	"context"
	"time"
	"wallet/common-lib/consts/memberc"
	"wallet/common-lib/meta"
	"wallet/common-lib/utils/radx"

	"gorm.io/gorm"
)

type Member struct {
	ID             int64          `gorm:"column:id"`
	Account        *string        `gorm:"column:account"`
	AreaCode       *string        `gorm:"column:area_code"`
	Phone          []byte         `gorm:"column:phone"`
	PhoneDigest    string         `json:"phone_digest"`
	Password       string         `gorm:"column:password"`
	PIN            int            `gorm:"column:pin"`
	PayeeCode      string         `gorm:"column:payee_code"`
	RealName       []byte         `gorm:"column:real_name"`
	RealNameDigest string         `gorm:"column:real_name_digest"`
	Nickname       string         `gorm:"column:nickname"`
	Avatar         string         `gorm:"column:avatar"`
	Email          string         `gorm:"column:email"`
	Lang           string         `gorm:"column:lang"`
	Status         memberc.Status `gorm:"column:status"`
	LastLoginIP    string         `gorm:"column:last_login_ip"`
	LoginTimes     int            `gorm:"column:login_times"`
	LastLoginAt    int64          `gorm:"column:last_login_at"`
	RegisterIP     string         `gorm:"column:register_ip"`
	CreatedAt      time.Time      `gorm:"column:created_at"`
	UpdatedAt      time.Time      `gorm:"column:updated_at"`
}

func (*Member) TableName() string {
	return "members"
}

func (m *Member) Create(ctx context.Context, db *gorm.DB) error {
	now := time.Now()
	m.PayeeCode = radx.GenPayeeCode(0)
	m.CreatedAt = now
	m.UpdatedAt = now
	m.Status = memberc.StatusEnable
	m.RegisterIP = meta.ClientIP(ctx)
	return db.WithContext(ctx).Create(m).Error
}

func (m *Member) GetByID(ctx context.Context, db *gorm.DB, memberId int64) error {
	return db.WithContext(ctx).Where("`id` = ?", memberId).Take(m).Error
}

func (m *Member) GetByAccount(ctx context.Context, db *gorm.DB, account string) error {
	return db.WithContext(ctx).Where("`account` = ?", account).Take(m).Error
}

func (m *Member) GetByPhone(ctx context.Context, db *gorm.DB, area, digest string) error {
	return db.WithContext(ctx).Where("`area_code` = ? AND `phone_digest` = ?", area, digest).Take(m).Error
}

func (m *Member) GetByPayeeCode(ctx context.Context, db *gorm.DB, payeeCode string) error {
	return db.WithContext(ctx).Where("`payee_code` = ?", payeeCode).Take(m).Error
}

func (m *Member) GetByIDs(ctx context.Context, db *gorm.DB, memberIds []int64) ([]*Member, error) {
	var r []*Member
	if len(memberIds) == 0 {
		return r, nil
	}
	return r, db.WithContext(ctx).Where("`id` IN ?", memberIds).Find(&r).Error
}

func (m *Member) BindPhone(ctx context.Context, db *gorm.DB, memberId int64, area string, phone []byte, digest string) (int64, error) {
	dst := map[string]any{
		"area_code":    area,
		"phone":        phone,
		"phone_digest": digest,
		"updated_at":   time.Now(),
	}
	r := db.WithContext(ctx).Table(m.TableName()).
		Where("`id` = ? AND (`area_code` = '' OR `area_code` IS NULL) AND (`phone_digest` = '' OR `phone_digest` IS NULL)", memberId).Updates(dst)
	return r.RowsAffected, r.Error
}

func (m *Member) UpdatePIN(ctx context.Context, db *gorm.DB, memberId int64, pin int) (int64, error) {
	r := db.WithContext(ctx).Table(m.TableName()).Where("`id` = ?", memberId).UpdateColumn("pin", pin)
	return r.RowsAffected, r.Error
}

func (m *Member) UpdatePassword(ctx context.Context, db *gorm.DB, area, phone string, pwd string) error {
	dst := map[string]any{
		"password":   pwd,
		"updated_at": time.Now(),
	}
	return db.WithContext(ctx).Table(m.TableName()).Where("`area_code` = ? AND `phone_digest` = ?", area, phone).Updates(dst).Error
}

func (m *Member) UpdateStatus(ctx context.Context, db *gorm.DB, memberId int64, status int) (int64, error) {
	dst := map[string]any{
		"status":     status,
		"updated_at": time.Now(),
	}
	r := db.WithContext(ctx).Table(m.TableName()).Where("`id` = ?", memberId).Updates(dst)
	return r.RowsAffected, r.Error
}

func (m *Member) UpdateLoginInfo(ctx context.Context, db *gorm.DB, memberId int64) error {
	dst := map[string]any{
		"last_login_at": time.Now().UnixMilli(),
		"last_login_ip": meta.ClientIP(ctx),
		"login_times":   gorm.Expr("`login_times` + 1"),
	}
	return db.WithContext(ctx).Table(m.TableName()).Where("`id` = ?", memberId).Updates(dst).Error
}

func (m *Member) Update(ctx context.Context, db *gorm.DB, memberId int64, dst map[string]any) error {
	return db.WithContext(ctx).Table(m.TableName()).Where("`id` = ?", memberId).Updates(dst).Error
}
