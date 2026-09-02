package controllers

import (
	"models"
	"net/http"
	"protos"

	"biliver.com/easygo"
)

var (
	Logger   = easygo.Logger
	Configer = easygo.EConfig
)

func LogAnalysisHandler(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	switch r.Method {
	case "GET":
		getLogAnalysisControl(w, r)
	default:
		Logger.Debugf("dispatcher control method %s unknown", r.Method)
	}
}

func getLogAnalysisControl(w http.ResponseWriter, r *http.Request) {

	logLevel := r.Form.Get("logLevel")
	logClass := r.Form.Get("logClass")

	response := &protos.LogAnalysisRes{}

	err := models.GetLogAnalysisData(logLevel, logClass, response)
	if err != nil {
		easygo.HandleHttpError(w, 400, protos.MIMS_ERROR_STATUS, "can't LogAnaly data, "+err.Error())
		return
	}
	easygo.HandleHttp(w, response)
}
