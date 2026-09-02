package controllers

import (
	"encoding/json"
	"io/ioutil"
	"models"
	"net/http"
	"protos"

	//"fmt"
	//"strconv"

	"biliver.com/easygo"
)

//-------------------------------------------------------------------------

func BehaviorJobHandler(w http.ResponseWriter, r *http.Request) {

	r.ParseForm()

	switch r.Method {
	case "POST":
		postBehaviorJobControl(w, r)
	case "DELETE":
		deleteBehaviorJobControl(w, r)
	case "PUT":
		putBehaviorJobControl(w, r)
	case "GET":
		getBehaviorJobControl(w, r)
	default:
		Logger.Debugf("BehaviorJob method %s unknown", r.Method)
	}
}

func postBehaviorJobControl(w http.ResponseWriter, r *http.Request) {

	request := &protos.JobInfo{}
	response := &protos.CommonJobRes{}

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

	err = models.AddJobRuntime(request, response)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't add job runtime, "+err.Error())
		return
	}

	easygo.HandleHttp(w, response)

}

func deleteBehaviorJobControl(w http.ResponseWriter, r *http.Request) {

	id := r.Form.Get("id")

	err := models.DeleteJobRuntime(id)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't delete job runtime, "+err.Error())
		return
	}

}

func putBehaviorJobControl(w http.ResponseWriter, r *http.Request) {

	request := &protos.JobInfo{}
	response := &protos.CommonJobRes{}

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

	err = models.UpdateJobRuntime(request, response)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't update job runtime, "+err.Error())
		return
	}

	easygo.HandleHttp(w, response)

}

func getBehaviorJobControl(w http.ResponseWriter, r *http.Request) {

	response := &protos.JobInfoPes{}
	/*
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

		err = models.FindJobRuntime(nPage, nPageSize, response)
	*/

	id := r.Form.Get("id")
	err := models.FindJobRuntime(id, response)

	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't get job runtime, "+err.Error())
		return
	}

	easygo.HandleHttp(w, response)

}

// ================================================

func AlgorithmHandler(w http.ResponseWriter, r *http.Request) {

	r.ParseForm()

	switch r.Method {
	case "GET":
		GetAlgorithm(w, r)
	default:
		Logger.Debugf("algorithm method %s unknown", r.Method)
	}
}

func GetAlgorithm(w http.ResponseWriter, r *http.Request) {

	response := &protos.AlgorithmInfo{}

	err := models.GetAlgorithmInfo(response)

	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't find algorithm info, "+err.Error())
		return
	}

	easygo.HandleHttp(w, response)

}
