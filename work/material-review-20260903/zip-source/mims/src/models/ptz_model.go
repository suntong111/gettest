package models

// ============================================================================

import (
	"clients"
	"errors"
	"protos"

	//"sip"
	//"strconv"
	"time"
)

func SetDevicePtz(request *protos.DevicePtz, response *protos.DevicePes) error {

	device := myVideoDeviceMgr.get(request.Uuid)
	if device == nil {
		return errors.New("can't find device")
	}

	if device.ProtocolType == "onvif" {
		err := PtzOnvifControl(device.Ip, 0, request.Cmd, request.Speed, request.Step, request.Stop)
		if err != nil {
			response.Result = "fail"
		} else {
			response.Result = "success"
		}
		return err
	}

	return nil
}

func SetDevicePreset(request *protos.DevicePreset, response *protos.DevicePes) error {

	device := myVideoDeviceMgr.get(request.Uuid)
	if device == nil {
		return errors.New("can't find device")
	}

	err := PtzOnvifPresetSet(device.Ip, request.Channel, request.Cmd, request.Index, request.Name)
	if err != nil {
		response.Result = "fail"
	} else {
		response.Result = "success"
	}

	return err
}

func FindPresetInfo(request *protos.DevicePresetGetReq, response *protos.PresetInfoList) error {

	device := myVideoDeviceMgr.get(request.Uuid)
	if device == nil {
		return errors.New("can't find device")
	}

	err, presetInfos := PtzOnvifPresetGet(device.Ip, request.Channel)
	if err == nil {
		response.Total = len(presetInfos)

		for _, preset := range presetInfos {
			//			presetInfo := protos.PresetInfo{Index: preset.Index, Name: preset.Name, PosX: preset.PosX, PosY: preset.PosY, Zoom: preset.Zoom}
			response.PresetList = append(response.PresetList, preset)
		}
	} else {
		response.Total = 0
	}

	return err
}

func FindDeviceOsds(request *protos.DeviceOSDsGetReq, response *protos.OSDInfoList) error {

	err, osdInfos := OsdOnvifGet(request.Ip, request.Channel)
	if err == nil {
		response.Total = len(osdInfos)

		for _, osd := range osdInfos {
			response.OSDList = append(response.OSDList, osd)
		}
	} else {
		response.Total = 0
	}

	return err
}

func AddDeviceOsd(request *protos.OSDInfoCreateReq, response *protos.OSDInfoCreateRes) error {

	err, osdToken := OsdOnvifAdd(request.Ip, request.Channel, request.PosX, request.PosY, request.Text)
	if err != nil {
		response.Result = "fail"
		response.OsdToken = ""
	} else {
		response.Result = "success"
		response.OsdToken = osdToken
	}

	return err
}

func UpdateDeviceOsd(request *protos.OSDInfoUpdateReq, response *protos.DevicePes) error {

	err := OsdOnvifUpdate(request.Ip, request.Channel, request.OsdToken, request.PosX, request.PosY, request.Text)
	if err != nil {
		response.Result = "fail"
	} else {
		response.Result = "success"
	}

	return err
}

func DeleteDeviceOsd(request *protos.OSDInfoDeleteReq, response *protos.DevicePes) error {

	err := OsdOnvifDelete(request.Ip, request.OsdToken)
	if err != nil {
		response.Result = "fail"
	} else {
		response.Result = "success"
	}

	return err
}

func PostAuxiliaryCommandSet(request *protos.AuxiliaryCommandReq, response *protos.DevicePes) error {

	device := myVideoDeviceMgr.get(request.Uuid)
	if device == nil {
		return errors.New("can't find device")
	}

	err := AuxiliaryCommandSet(device.Ip, request.Cmd)
	if err != nil {
		response.Result = "fail"
	} else {
		response.Result = "success"
	}

	return err
}

//=======================================================================================
/*
func PtzGb28181Control(deviceId string, channelId string, cmd string, speed int, step bool, stop bool) error {

	if step == false { //连续
		return sip.PtzControl(deviceId, channelId, cmd, speed, step, stop)
	} else { //单步
		err := sip.PtzControl(deviceId, channelId, cmd, speed, step, false)
		if err != nil {
			Logger.Errorf("28181 PtzControl fail")
			return err
		}
		time.Sleep(time.Duration(600) * time.Millisecond)
		err = sip.PtzControl(deviceId, channelId, "", speed, step, true)
		if err != nil {
			Logger.Errorf("28181 PtzControl fail")
			return err
		}
	}

	return nil
}
*/
//=======================================================================================

func PtzOnvifControl(deviceIp string, channel int, cmd string, speed int, step bool, stop bool) error {

	err, deviceId := myVideoDeviceMgr.findByIp(deviceIp)
	if err != nil {
		Logger.Errorf("PtzControl can't find ip %s", deviceIp)
		return err
	}

	//	channel = channel - 1
	if step == false { //连续
		if stop == true {
			err = clients.SetOnvifContinuousMoveStop(myVideoDeviceMgr.Devicer[deviceId].Ip, int(myVideoDeviceMgr.Devicer[deviceId].Port), myVideoDeviceMgr.Devicer[deviceId].Username, myVideoDeviceMgr.Devicer[deviceId].Password, channel, cmd)
			if err != nil {
				Logger.Errorf("PtzControl fail")
				return err
			}
		} else {
			err = clients.SetOnvifContinuousMoveStart(myVideoDeviceMgr.Devicer[deviceId].Ip, int(myVideoDeviceMgr.Devicer[deviceId].Port), myVideoDeviceMgr.Devicer[deviceId].Username, myVideoDeviceMgr.Devicer[deviceId].Password, channel, cmd, speed)
			if err != nil {
				Logger.Errorf("PtzControl fail")
				return err
			}
		}
	} else { //单步
		err = clients.SetOnvifContinuousMoveStart(myVideoDeviceMgr.Devicer[deviceId].Ip, int(myVideoDeviceMgr.Devicer[deviceId].Port), myVideoDeviceMgr.Devicer[deviceId].Username, myVideoDeviceMgr.Devicer[deviceId].Password, channel, cmd, speed)
		if err != nil {
			Logger.Errorf("PtzControl fail")
			return err
		}
		time.Sleep(time.Duration(100) * time.Millisecond)
		err = clients.SetOnvifContinuousMoveStop(myVideoDeviceMgr.Devicer[deviceId].Ip, int(myVideoDeviceMgr.Devicer[deviceId].Port), myVideoDeviceMgr.Devicer[deviceId].Username, myVideoDeviceMgr.Devicer[deviceId].Password, channel, cmd)
		if err != nil {
			Logger.Errorf("PtzControl fail")
			return err
		}
	}

	return nil
}

func PtzOnvifPresetSet(deviceIp string, channel int, cmd string, index int, name string) error {

	err, deviceId := myVideoDeviceMgr.findByIp(deviceIp)
	if err != nil {
		Logger.Errorf("PtzPresetSet can't find ip %s", deviceIp)
		return err
	}

	channel = channel - 1
	if cmd == "set" {
		err = clients.SetOnvifDevicePreset(myVideoDeviceMgr.Devicer[deviceId].Ip, int(myVideoDeviceMgr.Devicer[deviceId].Port), myVideoDeviceMgr.Devicer[deviceId].Username, myVideoDeviceMgr.Devicer[deviceId].Password, channel, index, name)
		if err != nil {
			Logger.Errorf("PtzOnvifPresetSet fail")
			return err
		}
	} else if cmd == "clear" {
		err = clients.RemoveOnvifDevicePreset(myVideoDeviceMgr.Devicer[deviceId].Ip, int(myVideoDeviceMgr.Devicer[deviceId].Port), myVideoDeviceMgr.Devicer[deviceId].Username, myVideoDeviceMgr.Devicer[deviceId].Password, channel, index)
		if err != nil {
			Logger.Errorf("PtzOnvifPresetRemove fail")
			return err
		}
	} else if cmd == "move" {
		Logger.Errorf("PtzOnvifPresetGoto deviceIp %s, index %d", deviceIp, index) ////////
		err = clients.GotoOnvifDevicePreset(myVideoDeviceMgr.Devicer[deviceId].Ip, int(myVideoDeviceMgr.Devicer[deviceId].Port), myVideoDeviceMgr.Devicer[deviceId].Username, myVideoDeviceMgr.Devicer[deviceId].Password, channel, index)
		if err != nil {
			Logger.Errorf("PtzOnvifPresetGoto fail")
			return err
		}
	}

	return nil
}

func PtzOnvifPresetGet(deviceIp string, channel int) (error, []protos.PresetInfo) {

	PresetInfo := make([]protos.PresetInfo, 0)
	err, deviceId := myVideoDeviceMgr.findByIp(deviceIp)
	if err != nil {
		Logger.Errorf("PtzOnvifPresetGet can't find ip %s", deviceIp)
		return err, PresetInfo
	}

	channel = channel - 1
	err, PresetInfoFind := clients.GetOnvifDevicePreset(myVideoDeviceMgr.Devicer[deviceId].Ip, int(myVideoDeviceMgr.Devicer[deviceId].Port), myVideoDeviceMgr.Devicer[deviceId].Username, myVideoDeviceMgr.Devicer[deviceId].Password, channel)
	if err != nil {
		Logger.Errorf("PtzOnvifPresetGet fail")
		return err, PresetInfo
	}
	/*
		for _, preset := range PresetInfo {
			fmt.Printf("---------------index:%d, name:%s, x:%d, y:%d, z:%d\n", preset.Index, preset.Name, preset.PosX, preset.PosY, preset.Zoom) ////////////////
		}
	*/
	return nil, PresetInfoFind
}

func OsdOnvifGet(deviceIp string, channel int) (error, []protos.OSDInfo) {

	osdInfo := make([]protos.OSDInfo, 0)
	err, deviceId := myVideoDeviceMgr.findByIp(deviceIp)
	if err != nil {
		Logger.Errorf("OsdOnvifGet can't find ip %s", deviceIp)
		return err, osdInfo
	}

	channel = channel - 1
	err, osdInfoFind := clients.GetOnvifOSDs(myVideoDeviceMgr.Devicer[deviceId].Ip, int(myVideoDeviceMgr.Devicer[deviceId].Port), myVideoDeviceMgr.Devicer[deviceId].Username, myVideoDeviceMgr.Devicer[deviceId].Password, channel)
	if err != nil {
		Logger.Errorf("OsdOnvifGet fail")
		return err, osdInfo
	}

	return nil, osdInfoFind
}

func OsdOnvifAdd(deviceIp string, channel int, posX string, posY string, text string) (error, string) {

	err, deviceId := myVideoDeviceMgr.findByIp(deviceIp)
	if err != nil {
		Logger.Errorf("OsdOnvifAdd can't find ip %s", deviceIp)
		return err, ""
	}

	channel = channel - 1
	err, osdToken := clients.CreateOnvifOSD(myVideoDeviceMgr.Devicer[deviceId].Ip, int(myVideoDeviceMgr.Devicer[deviceId].Port), myVideoDeviceMgr.Devicer[deviceId].Username, myVideoDeviceMgr.Devicer[deviceId].Password, channel, posX, posY, text)
	if err != nil {
		Logger.Errorf("OsdOnvifAdd fail")
		return err, ""
	}

	return nil, osdToken
}

func OsdOnvifUpdate(deviceIp string, channel int, osdToken string, posX string, posY string, text string) error {

	err, deviceId := myVideoDeviceMgr.findByIp(deviceIp)
	if err != nil {
		Logger.Errorf("OsdOnvifUpdate can't find ip %s", deviceIp)
		return err
	}

	channel = channel - 1
	err = clients.SetOnvifOSD(myVideoDeviceMgr.Devicer[deviceId].Ip, int(myVideoDeviceMgr.Devicer[deviceId].Port), myVideoDeviceMgr.Devicer[deviceId].Username, myVideoDeviceMgr.Devicer[deviceId].Password, channel, posX, posY, text, osdToken)
	if err != nil {
		Logger.Errorf("OsdOnvifUpdate fail")
		return err
	}

	return nil
}

func OsdOnvifDelete(deviceIp string, osdToken string) error {

	err, deviceId := myVideoDeviceMgr.findByIp(deviceIp)
	if err != nil {
		Logger.Errorf("OsdOnvifDelete can't find ip %s", deviceIp)
		return err
	}

	err = clients.DeleteOnvifOSD(myVideoDeviceMgr.Devicer[deviceId].Ip, int(myVideoDeviceMgr.Devicer[deviceId].Port), myVideoDeviceMgr.Devicer[deviceId].Username, myVideoDeviceMgr.Devicer[deviceId].Password, osdToken)
	if err != nil {
		Logger.Errorf("OsdOnvifDelete fail")
		return err
	}

	return nil
}

//---------------------------------------------------------------

func AuxiliaryCommandSet(deviceIp, cmd string) error {

	err, deviceId := myVideoDeviceMgr.findByIp(deviceIp)
	if err != nil {
		Logger.Errorf("AuxiliaryCommandSet can't find ip %s", deviceIp)
		return err
	}

	err = clients.SetOnvifAuxiliaryCommand(myVideoDeviceMgr.Devicer[deviceId].Ip, int(myVideoDeviceMgr.Devicer[deviceId].Port), myVideoDeviceMgr.Devicer[deviceId].Username, myVideoDeviceMgr.Devicer[deviceId].Password, cmd)
	if err != nil {
		Logger.Errorf("AuxiliaryCommandSet fail")
		return err
	}

	return nil
}
