package models

import (
	"dbs"
	"errors"

	"protos"

	//	"biliver.com/easygo"
	"github.com/satori/go.uuid"
)

// ==============================================================================

func PostTitle(request *protos.TitleInfo, response *protos.UuidRes) error {

	uuid, _ := uuid.NewV4()
	request.Uuid = uuid.String()

	err := dbs.DbAddTitle(request)
	if err != nil {
		return err
	}

	response.Uuid = request.Uuid
	return nil
}

func PutTitle(request *protos.TitleInfo, response *protos.UuidRes) error {

	err := dbs.DbPutTitle(request)
	if err != nil {
		return err
	}

	response.Uuid = request.Uuid
	return nil
}

func DeleteTitle(uuid string) error {

	if uuid == "" {
		return errors.New("uuid is null")
	}
	err := dbs.DbDelTitle(uuid)
	if err != nil {
		return err
	}

	return nil
}

func GetTitle(page int, pageSize int, screenType string, response *protos.GetTitleRes) error {

	err, total, titleList := dbs.DbGetTitle(page, pageSize, screenType)
	if err != nil {
		return err
	}

	response.TitleList = titleList
	response.Total = total

	return nil
}

// ==============================================================================

func PostVideoSplit(request *protos.VideoSplitInfo, response *protos.UuidRes) error {

	err, _, infoList := dbs.DbGetVideoSplit()
	if err != nil {
		return err
	}

	if len(infoList) == 0 {
		uuid, _ := uuid.NewV4()
		request.Uuid = uuid.String()
		err := dbs.DbAddVideoSplit(request)
		if err != nil {
			return err
		}

		response.Uuid = request.Uuid
	} else {
		request.Uuid = infoList[0].Uuid
		err := dbs.DbPutVideoSplit(request)
		if err != nil {
			return err
		}

		response.Uuid = request.Uuid
	}

	return nil
}

//uuid为空，则无数据，未配置
func GetVideoSplit(response *protos.VideoSplitInfo) error {

	err, _, infoList := dbs.DbGetVideoSplit()
	if err != nil {
		return err
	}

	if len(infoList) == 0 {
		return nil
	} else {
		response.Uuid = infoList[0].Uuid
		response.MaxVideoNum = infoList[0].MaxVideoNum
		response.VideoSplitType = infoList[0].VideoSplitType
		response.PollInterval = infoList[0].PollInterval
	}

	return nil
}

// ============================================================================

func PostScreenVideo(request *protos.ScreenVideoInfo, response *protos.UuidRes) error {

	err, _, infoList := dbs.DbGetVideoSplit()
	if err != nil {
		return err
	}
	if len(infoList) == 0 {
		return errors.New("VideoSplit is empty!")
	}

	if request.ChannelId > infoList[0].MaxVideoNum {
		return errors.New("channelId > maxVideoNum")
	}

	uuid, _ := uuid.NewV4()
	request.Uuid = uuid.String()

	err = dbs.DbAddScreenVideo(request)
	if err != nil {
		return err
	}

	response.Uuid = request.Uuid
	return nil
}

func PutScreenVideo(request *protos.ScreenVideoInfo, response *protos.UuidRes) error {

	err := dbs.DbPutScreenVideo(request)
	if err != nil {
		return err
	}

	response.Uuid = request.Uuid
	return nil
}

func DeleteScreenVideo(uuid string) error {

	if uuid == "" {
		return errors.New("uuid is null")
	}

	err := dbs.DbDelScreenVideo(uuid)
	if err != nil {
		return err
	}

	return nil
}

func GetScreenVideo(page int, pageSize int, screenType string, response *protos.GetScreenVideoRes) error {

	err, total, screenVideoList := dbs.DbGetScreenVideo(page, pageSize, screenType)
	if err != nil {
		return err
	}

	response.ScreenVideoList = screenVideoList
	response.Total = total

	return nil
}

// ==============================================================================

func PostHeadTailVideo(request *protos.HeadTailVideoInfo, response *protos.UuidRes) error {

	err, _, infoList := dbs.DbGetHeadTailVideo()
	if err != nil {
		return err
	}

	if len(infoList) == 0 {
		uuid, _ := uuid.NewV4()
		request.Uuid = uuid.String()
		err := dbs.DbAddHeadTailVideo(request)
		if err != nil {
			return err
		}

		response.Uuid = request.Uuid
	} else {
		request.Uuid = infoList[0].Uuid
		err := dbs.DbPutHeadTailVideo(request)
		if err != nil {
			return err
		}

		response.Uuid = request.Uuid
	}

	return nil
}

//uuid为空，则无数据，未配置
func GetHeadTailVideo(response *protos.HeadTailVideoInfo) error {

	err, _, infoList := dbs.DbGetHeadTailVideo()
	if err != nil {
		return err
	}

	if len(infoList) == 0 {
		return nil
	} else {
		response.Uuid = infoList[0].Uuid
		response.HeadDeviceUuid = infoList[0].HeadDeviceUuid
		response.HeadSubType = infoList[0].HeadSubType
		deviceHead := myVideoDeviceMgr.get(response.HeadDeviceUuid)
		if deviceHead != nil {
			response.HeadDeviceIp = deviceHead.Ip
		}
		response.TailDeviceUuid = infoList[0].TailDeviceUuid
		response.TailSubType = infoList[0].TailSubType
		deviceTail := myVideoDeviceMgr.get(response.TailDeviceUuid)
		if deviceTail != nil {
			response.TailDeviceIp = deviceTail.Ip
		}
		response.PollInterval = infoList[0].PollInterval
	}

	return nil
}

// ==============================================================================

func SaveLastAlarmVideo(deviceUuid string) error {

	err, _, infoList := dbs.DbGetLastAlarmVideo()
	if err != nil {
		return err
	}

	request := &protos.LastAlarmVideoInfo{}
	request.DeviceUuid = deviceUuid
	if len(infoList) == 0 {
		uuid, _ := uuid.NewV4()
		request.Uuid = uuid.String()
		err := dbs.DbAddLastAlarmVideo(request)
		if err != nil {
			return err
		}

	} else {
		request.Uuid = infoList[0].Uuid
		err := dbs.DbPutLastAlarmVideo(request)
		if err != nil {
			return err
		}
	}

	return nil
}

//uuid为空，则无数据，不播放
func GetLastAlarmVideo(response *protos.LastAlarmVideoInfo) error {

	err, _, infoList := dbs.DbGetLastAlarmVideo()
	if err != nil {
		return err
	}

	if len(infoList) == 0 {
		return nil
	} else {
		response.Uuid = infoList[0].Uuid
		response.DeviceUuid = infoList[0].DeviceUuid

		device := myVideoDeviceMgr.get(infoList[0].DeviceUuid)
		if device != nil {
			response.DeviceIp = device.Ip
			response.DeviceName = device.DeviceName
		}
	}

	return nil
}

// ==============================================================================
