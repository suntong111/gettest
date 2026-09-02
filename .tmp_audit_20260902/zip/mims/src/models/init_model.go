package models

import (
	// "clients"

	"biliver.com/easygo"
)

var (
	myTimer1s bool
)

var (
	Logger   = easygo.Logger
	Configer = easygo.EConfig
)

/**
 *func: 1秒定时器函数
 *param:

 *return:
 **/
func timer1sHandler() {

}

func init() {

	go InitDataModel()

	//	clients.EventRecvStart()

	//	easygo.StartTimer(&myTimer1s, 1000, timer1sHandler)
}
