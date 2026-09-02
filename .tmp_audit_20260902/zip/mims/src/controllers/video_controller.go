package controllers

import (
	"encoding/json"
	"io/ioutil"
	"models"
	"net/http"
	"protos"

	//"io"
	"biliver.com/easygo"
)

func VideoHandler(w http.ResponseWriter, r *http.Request) {

	r.ParseForm()

	switch r.Method {
	case "POST":
		postVideoControl(w, r)

	default:
		Logger.Debugf("video method %s unknown", r.Method)
	}
}

func postVideoControl(w http.ResponseWriter, r *http.Request) {

	request := &protos.PostVideoReq{}

	paasId := r.Form.Get("paasId")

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

	response := &protos.PostVideoRes{}
	err = models.PostVideo(paasId, request, response)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't post video, "+err.Error())
		return
	}
	easygo.HandleHttp(w, response)
}

// ==============================================================================

func PhotoHandler(w http.ResponseWriter, r *http.Request) {

	r.ParseForm()

	switch r.Method {
	case "POST":
		postPhotoControl(w, r)

	default:
		Logger.Debugf("photo method %s unknown", r.Method)
	}
}

func postPhotoControl(w http.ResponseWriter, r *http.Request) {

	request := &protos.PostPhotoReq{}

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

	response := &protos.PostPhotoRes{}
	err = models.PostPhoto(request, response)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't post photo, "+err.Error())
		return
	}
	easygo.HandleHttp(w, response)
}
