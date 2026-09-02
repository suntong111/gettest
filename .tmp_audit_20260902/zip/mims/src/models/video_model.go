package models

import (
	"clients"
	"errors"
	"fmt"
	"protos"
	//"strconv"
	//"time"
)

func PostVideo(paasId string, request *protos.PostVideoReq, response *protos.PostVideoRes) error {

	device := myVideoDeviceMgr.get(request.Uuid)
	if device == nil {
		errStr := fmt.Sprintf("can't find device: %s", request.Uuid)
		return errors.New(errStr)
	}

	//if device.Status == "offline" {
	//	return errors.New("device is not online")
	//}

	Logger.Infof("mims-log-level-info mims-log-class-message, 设备：%s，视频操作：%s", device.Ip, request.Cmd)

	if device.ProtocolType == "onvif" {

		if request.Cmd == "play" {
			sendReq := &protos.PostOnvifVideoReq{}
			sendRes := &protos.PostOnvifVideoRes{}
			sendReq.Uuid = request.Uuid
			sendReq.Port = int(device.Port)
			sendReq.Username = device.Username
			sendReq.Manufacturer = device.Manufacturer
			sendReq.SubType = request.SubType

			if device.NvrIp == "" {
				sendReq.Ip = device.Ip
				sendReq.Password = device.Password
				sendReq.ChannelId = 0
				if device.Manufacturer == "dh" {
					sendReq.ChannelId = sendReq.ChannelId + 1
				}
			} else {
				sendReq.Ip = device.NvrIp
				sendReq.Password = device.NvrPassword
				sendReq.ChannelId = int(device.NvrChannel)
			}

			sendReq.PushModel = request.PushModel
			//sendReq.Analysis = request.Analysis
			sendReq.DeviceType = device.DeviceType
			sendReq.WsPort = 82 + int(device.ChannelNum)
			videoVms := device.VmsUrl
			if device.AnalysisType == 3 { //图片分析服务器vmsUrl中存的是ims地址，使用默认127的vms
				videoVms = ""
			}
			if isRealtimePlayVideo(request.Uuid) && (device.AnalysisType == 2) { //正式使用
				//if device.AnalysisType == 2 { //演示版使用
				analysis := myJobBehaviorMgr.getJobTypeImsByDeviceUuid(request.Uuid)
				sendReq.Analysis = analysis
			}
			err := clients.PostOnvifVmsVideo(paasId, videoVms, sendReq, sendRes)
			if err != nil {
				return err
			}
			response.Rtmp = sendRes.Url
			response.Hls = sendRes.Hls
			response.HttpFlv = sendRes.HttpFlv

		} else if request.Cmd == "stop" {
			sendReq := &protos.DeleteOnvifVideoReq{}
			sendReq.Uuid = request.Uuid
			sendReq.SubType = request.SubType

			if device.NvrIp == "" {
				sendReq.ChannelId = 0
				if device.Manufacturer == "dh" {
					sendReq.ChannelId = sendReq.ChannelId + 1
				}
			} else {
				sendReq.ChannelId = int(device.NvrChannel)
			}

			sendReq.PushModel = request.PushModel
			videoVms := device.VmsUrl
			if device.AnalysisType == 3 { //图片分析服务器vmsUrl中存的是ims地址，使用默认127的vms
				videoVms = ""
			}
			if isRealtimePlayVideo(request.Uuid) && (device.AnalysisType == 2) { //正式使用
				//if device.AnalysisType == 2 { //演示版使用
				analysis := myJobBehaviorMgr.getJobTypeImsByDeviceUuid(request.Uuid)
				sendReq.Analysis = analysis
			}
			err := clients.DeleteOnvifVmsVideo(videoVms, sendReq)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

//------------------------------------------------------------------------------

func StartVmsAnalysisVideo(deviceUuid string) error {

	videoReq := &protos.PostVideoReq{}
	videoReq.Analysis = "enable"
	videoReq.Cmd = "play"
	videoReq.PushModel = "lan"
	videoReq.SubType = "sub"
	videoReq.Uuid = deviceUuid

	paasId := ""
	response := &protos.PostVideoRes{}

	return PostVideo(paasId, videoReq, response)
}

func StopVmsAnalysisVideo(deviceUuid string) error {

	videoReq := &protos.PostVideoReq{}
	videoReq.Analysis = "enable"
	videoReq.Cmd = "stop"
	videoReq.PushModel = "lan"
	videoReq.SubType = "sub"
	videoReq.Uuid = deviceUuid

	paasId := ""
	response := &protos.PostVideoRes{}

	return PostVideo(paasId, videoReq, response)
}

//==============================================================================

func PostPhoto(request *protos.PostPhotoReq, response *protos.PostPhotoRes) error {

	device := myVideoDeviceMgr.get(request.Uuid)
	if device == nil {
		return errors.New("can't find device")
	}

	if device.Status == "offline" {
		return errors.New("device is not online")
	}

	if device.ProtocolType == "onvif" {
		err, snapUrl := clients.GetOnvifSnapshotUri(device.Ip, int(device.Port), device.Username, device.Password, 0) //通道0 1效果一样
		if err != nil {
			return err
		}

		filename := "../photos/" + request.Uuid + "_cap" + ".jpg"
		err = clients.UrlFileDownloadWithCmd(snapUrl, filename, device.Username, device.Password)
		if err != nil {
			return err
		}

		//CopyFile("../photos/"+filename, filename)
		response.Url = "/mims/photos/" + request.Uuid + "_cap" + ".jpg"
	}

	return nil
}
