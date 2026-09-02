package controllers

import (
	"encoding/json"
	"models"
	"protos"
	"strconv"

	//	"fmt"
	"io/ioutil"
	"net/http"

	"biliver.com/easygo"
)

func DeviceInfoHandler(w http.ResponseWriter, r *http.Request) {

	r.ParseForm()

	switch r.Method {
	case "POST":
		addDevice(w, r)
	case "DELETE":
		deleteDeivce(w, r)
	case "PUT":
		updateDevice(w, r)
	case "GET":
		findDeviceList(w, r)
	default:
		Logger.Debugf("device info control method %s unknown", r.Method)
	}
}

func findDeviceList(w http.ResponseWriter, r *http.Request) {

	request := &protos.PageInfo{}
	response := &protos.DeviceInfoPes{}

	page := r.Form.Get("page")
	pageSize := r.Form.Get("pageSize")
	unitIp := r.Form.Get("unitIp")

	nPage1 := 0
	nPageSize1 := 0
	if pageSize != "" {
		nPage, err := strconv.Atoi(page)
		if err != nil {
			easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_ARGS, "get page error, "+err.Error())
			return
		}

		nPageSize, err := strconv.Atoi(pageSize)
		if err != nil {
			easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_ARGS, "get pageSize error, "+err.Error())
			return
		}

		nPage1 = nPage
		nPageSize1 = nPageSize
	}

	request.Size = nPageSize1
	request.Page = nPage1

	var err error
	if unitIp == "" {
		err = models.FindDeviceInfo(request, response)
	} else {
		err = models.FindDeviceUUipInfo(response)
	}

	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't find device, "+err.Error())
		return
	}

	easygo.HandleHttp(w, response)
}

func updateDevice(w http.ResponseWriter, r *http.Request) {

	request := &protos.DeviceReq{}
	response := &protos.DevicePes{}

	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_ARGS, "can't read body")
		return
	}

	err = json.Unmarshal(body, request)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_ARGS, "can't parse body, "+err.Error())
		return
	}

	err = models.UpdateDeviceInfo(request, response)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't update device, "+err.Error())
		return
	}
	response.Result = "success"
	easygo.HandleHttp(w, response)
}

func deleteDeivce(w http.ResponseWriter, r *http.Request) {

	uuid := r.Form.Get("id")

	response := &protos.DevicePes{}

	err := models.DeleteDeviceInfo(uuid, response)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't delete device, "+err.Error())
		return
	}
	response.Result = "success"
	easygo.HandleHttp(w, response)
}

func addDevice(w http.ResponseWriter, r *http.Request) {

	request := &protos.DeviceReq{}
	response := &protos.DevicePes{}

	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_ARGS, "can't read body")
		return
	}

	err = json.Unmarshal(body, request)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_ARGS, "can't parse body, "+err.Error())
		return
	}

	err = models.AddDeviceInfo(request, response)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't add device, "+err.Error())
		return
	}
	response.Result = "success"

	easygo.HandleHttp(w, response)
}

//==============================================================================

func VmsInfoHandler(w http.ResponseWriter, r *http.Request) {

	r.ParseForm()

	switch r.Method {
	case "GET":
		findVmsInfoList(w, r)
	default:
		Logger.Debugf("vms info control method %s unknown", r.Method)
	}
}

func findVmsInfoList(w http.ResponseWriter, r *http.Request) {

	response := &protos.VmsInfo{}

	analysisType := r.Form.Get("analysisType")
	analysisTypeNum, err := strconv.Atoi(analysisType)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_ARGS, "get analysisType error, "+err.Error())
		return
	}

	err = models.FindVmsInfo(int64(analysisTypeNum), response)

	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't find vms info, "+err.Error())
		return
	}

	easygo.HandleHttp(w, response)
}

//==============================================================================

func DevicePresetHandler(w http.ResponseWriter, r *http.Request) {

	r.ParseForm()

	switch r.Method {
	case "POST":
		setDevicePreset(w, r)
	case "GET":
		findDevicePreset(w, r)
	default:
		Logger.Debugf("device info control method %s unknown", r.Method)
	}
}

func setDevicePreset(w http.ResponseWriter, r *http.Request) {

	request := &protos.DevicePreset{}
	response := &protos.DevicePes{}

	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_ARGS, "can't read body")
		return
	}

	err = json.Unmarshal(body, request)

	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_ARGS, "can't parse body, "+err.Error())
		return
	}
	Logger.Info(request)
	err = models.SetDevicePreset(request, response)

	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't preset device, "+err.Error())
		return
	}

	easygo.HandleHttp(w, response)
}

func findDevicePreset(w http.ResponseWriter, r *http.Request) {

	request := &protos.DevicePresetGetReq{}
	response := &protos.PresetInfoList{}

	id := r.Form.Get("id")
	channel := r.Form.Get("channel")

	channelNum, err := strconv.Atoi(channel)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_ARGS, "get channel error, "+err.Error())
		return
	}

	request.Uuid = id
	request.Channel = channelNum

	err = models.FindPresetInfo(request, response)

	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't find device, "+err.Error())
		return
	}

	easygo.HandleHttp(w, response)

}

//==============================================================================

func DevicePtzHandler(w http.ResponseWriter, r *http.Request) {

	r.ParseForm()

	switch r.Method {
	case "POST":
		devicePtz(w, r)
	default:
		Logger.Debugf("device info control method %s unknown", r.Method)
	}
}

func devicePtz(w http.ResponseWriter, r *http.Request) {

	request := &protos.DevicePtz{}
	response := &protos.DevicePes{}

	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_ARGS, "can't read body")
		return
	}

	err = json.Unmarshal(body, request)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_ARGS, "can't parse body, "+err.Error())
		return
	}
	Logger.Info(request)
	err = models.SetDevicePtz(request, response)

	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't ptz device, "+err.Error())
		return
	}

	easygo.HandleHttp(w, response)
}

//==============================================================================

func DeviceOsdHandler(w http.ResponseWriter, r *http.Request) {

	r.ParseForm()

	switch r.Method {
	case "POST":
		addDeviceOsd(w, r)
	case "DELETE":
		deleteDeviceOsd(w, r)
	case "PUT":
		updateDeviceOsd(w, r)
	case "GET":
		findDeviceOsds(w, r)
	default:
		Logger.Debugf("device info control method %s unknown", r.Method)
	}
}

func findDeviceOsds(w http.ResponseWriter, r *http.Request) {

	request := &protos.DeviceOSDsGetReq{}
	response := &protos.OSDInfoList{}

	ip := r.Form.Get("ip")
	channel := r.Form.Get("channel")

	channelNum, err := strconv.Atoi(channel)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_ARGS, "get channel error, "+err.Error())
		return
	}

	request.Ip = ip
	request.Channel = channelNum

	err = models.FindDeviceOsds(request, response)

	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't find device Osds, "+err.Error())
		return
	}

	easygo.HandleHttp(w, response)

}

func addDeviceOsd(w http.ResponseWriter, r *http.Request) {

	request := &protos.OSDInfoCreateReq{}
	response := &protos.OSDInfoCreateRes{}

	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_ARGS, "can't read body")
		return
	}

	err = json.Unmarshal(body, request)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_ARGS, "can't parse body, "+err.Error())
		return
	}

	err = models.AddDeviceOsd(request, response)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't add device osd, "+err.Error())
		return
	}
	response.Result = "success"

	easygo.HandleHttp(w, response)
}

func updateDeviceOsd(w http.ResponseWriter, r *http.Request) {

	request := &protos.OSDInfoUpdateReq{}
	response := &protos.DevicePes{}

	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_ARGS, "can't read body")
		return
	}

	err = json.Unmarshal(body, request)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_ARGS, "can't parse body, "+err.Error())
		return
	}

	err = models.UpdateDeviceOsd(request, response)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't update device osd, "+err.Error())
		return
	}
	response.Result = "success"
	easygo.HandleHttp(w, response)

}

func deleteDeviceOsd(w http.ResponseWriter, r *http.Request) {

	request := &protos.OSDInfoDeleteReq{}
	response := &protos.DevicePes{}

	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_ARGS, "can't read body")
		return
	}

	err = json.Unmarshal(body, request)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_ARGS, "can't parse body, "+err.Error())
		return
	}

	err = models.DeleteDeviceOsd(request, response)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't delete device osd, "+err.Error())
		return
	}
	response.Result = "success"
	easygo.HandleHttp(w, response)
}

//----------------------------------------------------------------------

func DeviceAuxiliaryHandler(w http.ResponseWriter, r *http.Request) {

	r.ParseForm()

	switch r.Method {
	case "POST":
		addDeviceAuxiliary(w, r)
	default:
		Logger.Debugf("dispatcher control method %s unknown", r.Method)
	}
}

func addDeviceAuxiliary(w http.ResponseWriter, r *http.Request) {

	request := &protos.AuxiliaryCommandReq{}
	response := &protos.DevicePes{}

	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_ARGS, "can't read body")
		return
	}

	err = json.Unmarshal(body, request)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_ARGS, "can't parse body, "+err.Error())
		return
	}

	err = models.PostAuxiliaryCommandSet(request, response)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't add device auxiliary, "+err.Error())
		return
	}
	response.Result = "success"

	easygo.HandleHttp(w, response)
}
