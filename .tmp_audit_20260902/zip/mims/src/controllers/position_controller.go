package controllers

import (
	"encoding/json"
	"io/ioutil"
	"models"
	"net/http"
	"protos"
	"strconv"

	"biliver.com/easygo"
)

//-----------------------------------------------------------------

func MachinePositionHandler(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	switch r.Method {
	case "GET":
		getMachinePositionControl(w, r)
	default:
		Logger.Debugf("dispatcher control method %s unknown", r.Method)
	}
}

func getMachinePositionControl(w http.ResponseWriter, r *http.Request) {

	response := &protos.CurrentPositionInfo{}
	err := models.GetMachinePosition(response)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't get MachinePosition, "+err.Error())
		return
	}
	easygo.HandleHttp(w, response)
}

//-----------------------------------------------------------------

func AutoPositionSwitchHandler(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	switch r.Method {
	case "POST":
		postAutoPositionSwitchControl(w, r)
	case "GET":
		getAutoPositionSwitchControl(w, r)
	default:
		Logger.Debugf("dispatcher control method %s unknown", r.Method)
	}
}

func postAutoPositionSwitchControl(w http.ResponseWriter, r *http.Request) {
	request := &protos.AutoPositionSwitchInfo{}
	response := &protos.UuidRes{}

	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_ARGS, "can't read body"+err.Error())
		return
	}

	err = json.Unmarshal(body, request)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_ARGS, "can't parse body"+err.Error())
		return
	}

	err = models.PostAutoPositionSwitch(request, response)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't add AutoPositionSwitch: "+err.Error())
		return
	}

	easygo.HandleHttp(w, response)
}

func getAutoPositionSwitchControl(w http.ResponseWriter, r *http.Request) {

	response := &protos.AutoPositionSwitchInfo{}
	err := models.GetAutoPositionSwitch(response)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't get AutoPositionSwitch, "+err.Error())
		return
	}
	easygo.HandleHttp(w, response)
}

//-----------------------------------------------------------------

func DevicePositionHandler(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	switch r.Method {
	case "GET":
		getDevicePositionControl(w, r)
	default:
		Logger.Debugf("dispatcher control method %s unknown", r.Method)
	}
}

func getDevicePositionControl(w http.ResponseWriter, r *http.Request) {

	page := r.Form.Get("page")
	pageSize := r.Form.Get("pageSize")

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

	response := &protos.GetDevicePositionRes{}
	err := models.GetDevicePosition(nPage1, nPageSize1, response)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't get DevicePosition, "+err.Error())
		return
	}
	easygo.HandleHttp(w, response)
}

func AddDevicePositionExcelHandler(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	switch r.Method {
	case "POST":
		addDevicePositionExcel(w, r)
	default:
		Logger.Debugf("dispatcher control method %s unknown", r.Method)
	}
}

func addDevicePositionExcel(w http.ResponseWriter, r *http.Request) {

	response := &protos.DevicePes{}

	xlsx, _, err := r.FormFile("uploadfile")
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_ARGS, "can't find uploadfile")
		return
	}

	err = models.LoadDevicePositionExcel(xlsx, response)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, err.Error())
		return
	}

	easygo.HandleHttp(w, response)
}

//-----------------------------------------------------------------

func PositionRelationHandler(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	switch r.Method {
	case "GET":
		getPositionRelationControl(w, r)
	default:
		Logger.Debugf("dispatcher control method %s unknown", r.Method)
	}
}

func getPositionRelationControl(w http.ResponseWriter, r *http.Request) {

	page := r.Form.Get("page")
	pageSize := r.Form.Get("pageSize")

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

	response := &protos.GetPositionRelationRes{}
	err := models.GetPositionRelation(nPage1, nPageSize1, response)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't get PositionRelation, "+err.Error())
		return
	}
	easygo.HandleHttp(w, response)
}

func AddPositionRelationExcelHandler(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	switch r.Method {
	case "POST":
		addPositionRelationExcel(w, r)
	default:
		Logger.Debugf("dispatcher control method %s unknown", r.Method)
	}
}

func addPositionRelationExcel(w http.ResponseWriter, r *http.Request) {

	response := &protos.DevicePes{}

	xlsx, _, err := r.FormFile("uploadfile")
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_ARGS, "can't find uploadfile")
		return
	}

	err = models.LoadPositionRelationExcel(xlsx, response)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, err.Error())
		return
	}

	easygo.HandleHttp(w, response)
}

//-----------------------------------------------------------------

func PositionAnalysisHandler(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	switch r.Method {
	case "GET":
		getPositionAnalysisControl(w, r)
	default:
		Logger.Debugf("dispatcher control method %s unknown", r.Method)
	}
}

func getPositionAnalysisControl(w http.ResponseWriter, r *http.Request) {

	page := r.Form.Get("page")
	pageSize := r.Form.Get("pageSize")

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

	response := &protos.GetPositionAnalysisRes{}
	err := models.GetPositionAnalysis(nPage1, nPageSize1, response)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't get PositionAnalysis, "+err.Error())
		return
	}
	easygo.HandleHttp(w, response)
}

func AddPositionAnalysisExcelHandler(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	switch r.Method {
	case "POST":
		addPositionAnalysisExcel(w, r)
	default:
		Logger.Debugf("dispatcher control method %s unknown", r.Method)
	}
}

func addPositionAnalysisExcel(w http.ResponseWriter, r *http.Request) {

	response := &protos.DevicePes{}

	xlsx, _, err := r.FormFile("uploadfile")
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_ARGS, "can't find uploadfile")
		return
	}

	err = models.LoadPositionAnalysisExcel(xlsx, response)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, err.Error())
		return
	}

	easygo.HandleHttp(w, response)
}

//==============================================================================

//-----------------------------------------------------------------

func CurrentAnalysisDeviceHandler(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	switch r.Method {
	case "GET":
		getCurrentAnalysisDeviceControl(w, r)
	default:
		Logger.Debugf("dispatcher control method %s unknown", r.Method)
	}
}

func getCurrentAnalysisDeviceControl(w http.ResponseWriter, r *http.Request) {

	response := &protos.CurrentAnalysisDeviceResp{}
	err := models.GetCurrentAnalysisDevice(response)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't get CurrentAnalysisDevice, "+err.Error())
		return
	}
	easygo.HandleHttp(w, response)
}
