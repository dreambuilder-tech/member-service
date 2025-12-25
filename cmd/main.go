package main

import (
	"member-service/internal/event"
	"member-service/internal/rpc"
	"member-service/internal/task"
	"wallet/common-lib/app"
	"wallet/common-lib/config"
	"wallet/common-lib/dbs"
	"wallet/common-lib/natsx"
	"wallet/common-lib/rdb"
	"wallet/common-lib/rpcx/kms_rpcx"
	"wallet/common-lib/rpcx/member_rpcx"
	"wallet/common-lib/rpcx/trade_rpcx"
	"wallet/common-lib/rpcx/wallet_rpcx"
)

const (
	svrName = "member-service"
)

func main() {
	app.Run(svrName, entry)
}

func entry(conf *config.BaseConf, srvConf *config.ServiceConfig) func() {
	dbs.Member = dbs.Init(&conf.DBMember)
	dbs.Trade = dbs.Init(&conf.DBTrade)
	dbs.Wallet = dbs.Init(&conf.DBWallet)
	dbs.Admin = dbs.Init(&conf.DBAdmin)
	dbs.System = dbs.Init(&conf.DBSystem)

	rdb.Client = rdb.Init(&conf.RedisInstance)

	etcdAddr := conf.Etcd.Endpoints
	clean := member_rpcx.Serve(&srvConf.Service.Rpcx, etcdAddr, &rpc.Handler{})
	trade_rpcx.InitConn(svrName, etcdAddr)
	wallet_rpcx.InitConn(svrName, etcdAddr)
	kms_rpcx.InitConn(svrName, etcdAddr)

	natsx.Init(svrName, &conf.Nats)
	subs := event.NewSubscribers(svrName)
	subs.Start()

	task.Run()

	return func() {
		dbs.Close()
		rdb.Close()
		clean()
		trade_rpcx.CloseConn()
		wallet_rpcx.CloseConn()
		kms_rpcx.CloseConn()
		natsx.Close()
	}
}
