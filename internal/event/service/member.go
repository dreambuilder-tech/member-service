package service

import (
	"context"
	"member-service/internal/caches"
	"wallet/common-lib/rdb"

	"github.com/nats-io/nats.go"
)

func NewMember(data *nats.Msg) {
	_ = caches.NewMemberCache(context.Background(), rdb.Client, 0)

}

func MemberLogin(data *nats.Msg) {

}
