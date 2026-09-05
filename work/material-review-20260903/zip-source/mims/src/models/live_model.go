package models

import (
	//"dbs"
	"clients"
	//"fmt"
	"protos"
)

func LiveStatGet(liveUrl string, liveStream *protos.LiveStream) {

	liveStreamLocal := &protos.LiveStream{}
	err := clients.LiveStatCheck(liveUrl, liveStreamLocal)
	if err != nil {
		Logger.Errorf("live stat %s err:%s", liveUrl, err.Error())
		return
	}

	for _, p := range liveStreamLocal.Publishers {
		liveStream.Publishers = append(liveStream.Publishers, p)
	}
}

func LiveStatCheck(liveStream *protos.LiveStream) {

	for _, j := range myJobBehaviorMgr.Job {

		if j.AnalysisType == 1 { //前端分析相机不需要检测
			continue
		}

		pExist := 0
		//fmt.Println("--liveStream.Publishers", liveStream.Publishers) ////
		for _, p := range liveStream.Publishers {
			playId := "live/sub-lan-" + j.JobTypeIms + "-" + j.DeviceUuid
			if p.Key == playId {
				pExist++
			}
		}

		if pExist == 0 {
			device := myVideoDeviceMgr.Devicer[j.DeviceUuid]
			if device == nil {
				continue
			}

			//后端分析，需要推流，并告知vms开启ws监听，前端相机自己启动ws监听
			err := StartVmsAnalysisVideo(j.DeviceUuid)
			if err == nil {
				device.JobWsEnable = true //使能ws连接
			}
		}
	}
}
