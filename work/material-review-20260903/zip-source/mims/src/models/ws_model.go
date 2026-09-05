package models

import (
	"encoding/json"
	//"fmt"
	"protos"
	"time"

	//"net/http"
	//"sync"
	"biliver.com/easygo"
	"golang.org/x/net/websocket"
)

func WsClientRead(uuid string) {

	dev := myVideoDeviceMgr.Devicer[uuid]
	if dev == nil {
		return
	}

	if dev.wsClientConn == nil {
		time.Sleep(time.Duration(20) * time.Millisecond) //20ms
		return
	}

	var reply string
	err := websocket.Message.Receive(dev.wsClientConn, &reply)
	if err != nil {
		Logger.Errorf("WsClientRead ip:%s, Receive error:%s", dev.Ip, err.Error())
		myVideoDeviceMgr.wsClientClose(uuid)
		return
	}

	wsInfo := &protos.WsMsg{}
	err = json.Unmarshal([]byte(reply), wsInfo)
	if err == nil {
		WsMessageHandle(uuid, wsInfo)
	}
}

func WsClientReadThread(uuid string) {

	for {
		WsClientRead(uuid)
	}
}

func wsClientConnHandler() {

	for _, dev := range myVideoDeviceMgr.Devicer {
		if (dev.Status == "online") && (dev.wsClientConn == nil) && dev.JobWsEnable { //前后端分析，都需要有job才连ws
			//fmt.Println("----------wsClientOpen", dev.UuId) /////////
			myVideoDeviceMgr.wsClientOpen(dev.UuId)
		}
	}
}

func startWsClientConnTimer() {

	var myTimer6s bool
	easygo.StartTimer(&myTimer6s, 6000, wsClientConnHandler)
}

func initWs() {

	startWsClientConnTimer()

	for _, dev := range myVideoDeviceMgr.Devicer {
		if (dev.AnalysisType == 1) || (dev.AnalysisType == 2) {
			go WsClientReadThread(dev.UuId)
		}
	}
}
