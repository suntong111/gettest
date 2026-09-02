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

func TitleHandler(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	switch r.Method {
	case "POST":
		postTitleControl(w, r)
	case "DELETE":
		deleteTitleControl(w, r)
	case "PUT":
		putTitleControl(w, r)
	case "GET":
		getTitleControl(w, r)
	default:
		Logger.Debugf("dispatcher control method %s unknown", r.Method)
	}
}

func postTitleControl(w http.ResponseWriter, r *http.Request) {
	request := &protos.TitleInfo{}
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

	err = models.PostTitle(request, response)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't add title: "+err.Error())
		return
	}

	easygo.HandleHttp(w, response)
}

func putTitleControl(w http.ResponseWriter, r *http.Request) {
	request := &protos.TitleInfo{}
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

	err = models.PutTitle(request, response)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't put title: "+err.Error())
		return
	}

	easygo.HandleHttp(w, response)
}

func deleteTitleControl(w http.ResponseWriter, r *http.Request) {

	id := r.Form.Get("id")

	err := models.DeleteTitle(id)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't delete title: "+err.Error())
		return
	}

}

func getTitleControl(w http.ResponseWriter, r *http.Request) {
	page := r.Form.Get("page")
	pageSize := r.Form.Get("pageSize")
	screenType := r.Form.Get("screenType")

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

	response := &protos.GetTitleRes{}
	err := models.GetTitle(nPage1, nPageSize1, screenType, response)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't get title, "+err.Error())
		return
	}
	easygo.HandleHttp(w, response)
}

//-----------------------------------------------------------------

func ScreenVideoSplitHandler(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	switch r.Method {
	case "POST":
		postVideoSplitControl(w, r)
	case "GET":
		getVideoSplitControl(w, r)
	default:
		Logger.Debugf("dispatcher control method %s unknown", r.Method)
	}
}

func postVideoSplitControl(w http.ResponseWriter, r *http.Request) {
	request := &protos.VideoSplitInfo{}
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

	err = models.PostVideoSplit(request, response)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't add VideoSplit: "+err.Error())
		return
	}

	easygo.HandleHttp(w, response)
}

func getVideoSplitControl(w http.ResponseWriter, r *http.Request) {

	response := &protos.VideoSplitInfo{}
	err := models.GetVideoSplit(response)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't get VideoSplit, "+err.Error())
		return
	}
	easygo.HandleHttp(w, response)
}

//==============================================================================
func ScreenVideoHandler(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	switch r.Method {
	case "POST":
		postScreenVideoControl(w, r)
	case "DELETE":
		deleteScreenVideoControl(w, r)
	case "PUT":
		putScreenVideoControl(w, r)
	case "GET":
		getScreenVideoControl(w, r)
	default:
		Logger.Debugf("dispatcher video control method %s unknown", r.Method)
	}

}

func postScreenVideoControl(w http.ResponseWriter, r *http.Request) {
	request := &protos.ScreenVideoInfo{}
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

	err = models.PostScreenVideo(request, response)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't add screen video: "+err.Error())
		return
	}

	easygo.HandleHttp(w, response)
}

func deleteScreenVideoControl(w http.ResponseWriter, r *http.Request) {

	id := r.Form.Get("id")

	err := models.DeleteScreenVideo(id)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't delete screen video: "+err.Error())
		return
	}

}

func getScreenVideoControl(w http.ResponseWriter, r *http.Request) {
	page := r.Form.Get("page")
	pageSize := r.Form.Get("pageSize")
	screenType := r.Form.Get("screenType")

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

	response := &protos.GetScreenVideoRes{}
	err := models.GetScreenVideo(nPage1, nPageSize1, screenType, response)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't get screen video, "+err.Error())
		return
	}

	easygo.HandleHttp(w, response)
}

func putScreenVideoControl(w http.ResponseWriter, r *http.Request) {
	request := &protos.ScreenVideoInfo{}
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

	err = models.PutScreenVideo(request, response)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't put screen video: "+err.Error())
		return
	}

	easygo.HandleHttp(w, response)
}

//-----------------------------------------------------------------

func HeadTailVideoHandler(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	switch r.Method {
	case "POST":
		postHeadTailVideoControl(w, r)
	case "GET":
		getHeadTailVideoControl(w, r)
	default:
		Logger.Debugf("dispatcher control method %s unknown", r.Method)
	}
}

func postHeadTailVideoControl(w http.ResponseWriter, r *http.Request) {
	request := &protos.HeadTailVideoInfo{}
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

	err = models.PostHeadTailVideo(request, response)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't add HeadTailVideo: "+err.Error())
		return
	}

	easygo.HandleHttp(w, response)
}

func getHeadTailVideoControl(w http.ResponseWriter, r *http.Request) {

	response := &protos.HeadTailVideoInfo{}
	err := models.GetHeadTailVideo(response)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't get HeadTailVideo, "+err.Error())
		return
	}
	easygo.HandleHttp(w, response)
}

//-----------------------------------------------------------------

func LastAlarmVideoHandler(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	switch r.Method {
	case "GET":
		getLastAlarmVideoControl(w, r)
	default:
		Logger.Debugf("dispatcher control method %s unknown", r.Method)
	}
}

func getLastAlarmVideoControl(w http.ResponseWriter, r *http.Request) {

	response := &protos.LastAlarmVideoInfo{}
	err := models.GetLastAlarmVideo(response)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't get LastAlarmVideo, "+err.Error())
		return
	}
	easygo.HandleHttp(w, response)
}

//==============================================================================
