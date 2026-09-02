package controllers

import (
	"net/http"

	_ "net/http/pprof"

	"biliver.com/easygo"
)

/**
*func: 设置日志等级接口
	   使用http get 来设置不同的日志等级

*param:
		info等级:/dsu/debug/log?level=info
		debug等级:/dsu/debug/log?level=debug
*return:

**/
func getLogParam(w http.ResponseWriter, r *http.Request) {

	level := r.Form.Get("level")
	if level == "info" {
		easygo.LoggerSetLevelInfo()
	} else if level == "debug" {
		easygo.LoggerSetLevelDebug()
	}

	easygo.HandleHttp(w, level)
}

func getVersion(w http.ResponseWriter, r *http.Request) {

	bt, ver, st := easygo.VersionAndTime()

	easygo.HandleHttp(w, "BuildTime:"+bt+",Version:"+ver+",StartTime:"+st)
}

func getHelp(w http.ResponseWriter, r *http.Request) {

}

/**
*func: 内部调试接口,可以获取DSU 内存数据
	   使用http get 来获取
*param:
	   获取部门列表: /dsu/debug/department
*return:

**/
func DebugHandler(w http.ResponseWriter, r *http.Request) {
	Logger.Infof("debug method %s: %s", r.Method, r.URL)

	r.ParseForm()

	switch r.Method {
	case "GET":
		getDebug(w, r)
	case "PUT":
		putDebug(w, r)
	default:
		Logger.Infof("debug method %s unknown\n", r.Method)
	}

}

/**
*func: 调试接口
*param:

*return:

**/
func getDebug(w http.ResponseWriter, r *http.Request) {
	section, ok := easygo.GetUrlTarget("/ems/debug/", r.URL.Path)
	if ok != true {
		return
	}

	if section == "version" {
		getVersion(w, r)
	} else {
		getHelp(w, r)
	}

}

func putDebug(w http.ResponseWriter, r *http.Request) {
	section, ok := easygo.GetUrlTarget("/ems/debug/", r.URL.Path)
	if ok != true {
		return
	}
	if section == "log" {
		getLogParam(w, r)
	} else {
		getHelp(w, r)
	}
}
