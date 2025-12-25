package event

import (
	"member-service/internal/event/service"
	"wallet/common-lib/natsx"
	"wallet/common-lib/natsx/event"
)

type Subscribers struct {
	NewMember   *natsx.Subscriber
	MemberLogin *natsx.Subscriber
}

func NewSubscribers(svrName string) *Subscribers {
	return &Subscribers{
		NewMember:   natsx.NewSubscriber(svrName, event.NewMember, service.NewMember),
		MemberLogin: natsx.NewSubscriber(svrName, event.MemberLogin, service.MemberLogin),
	}
}

func (s *Subscribers) Start() {
	s.NewMember.QueueSubscribe()
	s.MemberLogin.QueueSubscribe()
}
