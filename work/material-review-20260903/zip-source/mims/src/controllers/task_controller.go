package controllers

import (
	//"encoding/json"
	//"io/ioutil"
	"models"
	"net/http"
	"protos"
	"strconv"

	"biliver.com/easygo"
)

//============================taskdata==========================================

func TaskDataHandler(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	switch r.Method {
	case "GET":
		getTaskDataControl(w, r)
	//case "PUT":
	//	putTaskDataControl(w, r)
	default:
		Logger.Debugf("dispatcher control method %s unknown", r.Method)
	}
}

/*
func putTaskDataControl(w http.ResponseWriter, r *http.Request) {
	request := &protos.PutTaskData{}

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

	err = models.PutTaskData(request)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't put task data: "+err.Error())
		return
	}
}
*/

func getTaskDataControl(w http.ResponseWriter, r *http.Request) {
	page := r.Form.Get("page")
	pageSize := r.Form.Get("pageSize")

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

	response := &protos.GetTaskDataRes{}

	cond := &protos.GetTaskDataCond{}
	cond.JobId = r.Form.Get("jobId")
	cond.JobType = r.Form.Get("jobType")
	cond.StartTime = r.Form.Get("startTime")
	cond.EndTime = r.Form.Get("endTime")
	//cond.Status = r.Form.Get("status")
	//cond.Confirm = r.Form.Get("confirm")
	cond.DeviceIp = r.Form.Get("deviceIp")
	cond.DeviceName = r.Form.Get("deviceName")

	err = models.GetTaskData(nPage, nPageSize, cond, response)

	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't get task data, "+err.Error())
		return
	}
	easygo.HandleHttp(w, response)
}

//------------------------------------------------------------------------------

func TaskDataExprotHandler(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	switch r.Method {
	case "GET":
		getTaskDataExprotControl(w, r)
	default:
		Logger.Debugf("dispatcher control method %s unknown", r.Method)
	}
}

func getTaskDataExprotControl(w http.ResponseWriter, r *http.Request) {

	cond := &protos.GetTaskDataCond{}
	cond.JobId = r.Form.Get("jobId")
	cond.JobType = r.Form.Get("jobType")
	cond.StartTime = r.Form.Get("startTime")
	cond.EndTime = r.Form.Get("endTime")
	//cond.Status = r.Form.Get("status")
	//cond.Confirm = r.Form.Get("confirm")
	cond.DeviceIp = r.Form.Get("deviceIp")
	cond.DeviceName = r.Form.Get("deviceName")

	err := models.GetTaskDataExportPage(cond, w)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't get TaskData export, "+err.Error())
		return
	}
	//easygo.HandleHttp(w, response)
}
