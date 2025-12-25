package caches

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/redis/go-redis/v9"
	"member-service/internal/model"
)

type MemberCache struct {
	ctx      context.Context
	rds      redis.UniversalClient
	memberID int64
}

func NewMemberCache(ctx context.Context, rds redis.UniversalClient, memberID int64) *MemberCache {
	return &MemberCache{
		ctx:      ctx,
		rds:      rds,
		memberID: memberID,
	}
}

func (m *MemberCache) key(memberID int64) string {
	return fmt.Sprintf("wallet:member:%d", memberID)
}

func (m *MemberCache) Get() (*model.Member, error) {
	str, err := m.rds.Get(m.ctx, m.key(m.memberID)).Result()
	if err != nil {
		return nil, err
	}
	r := new(model.Member)
	return r, json.Unmarshal([]byte(str), r)
}

func (m *MemberCache) Set(member *model.Member) error {
	bs, err := json.Marshal(member)
	if err != nil {
		return err
	}
	return m.rds.Set(m.ctx, m.key(m.memberID), string(bs), 0).Err()
}

func (m *MemberCache) Del() error {
	return m.rds.Del(m.ctx, m.key(m.memberID)).Err()
}

func (m *MemberCache) MDel(memberIds []int64) error {
	if len(memberIds) == 0 {
		return nil
	}
	var r []string
	for _, v := range memberIds {
		r = append(r, m.key(v))
	}
	return m.rds.Del(m.ctx, r...).Err()
}
