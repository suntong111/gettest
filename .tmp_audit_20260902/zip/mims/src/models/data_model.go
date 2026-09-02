package models

import (
	"dbs"
	"fmt"
	"os/exec"
	"protos"
	"strings"

	"biliver.com/easygo"
)

func initDb() {
	err := dbs.DbOpen(nil)
	if err != nil {
		Logger.Infof("mims-log-level-error mims-log-class-server, 数据库打开失败:%s", err.Error())
	} else {
		Logger.Infof("mims-log-level-info mims-log-class-server, 数据库打开成功!")
	}
}

func clearTaskHandler() {

	taskKeepDays := Configer.GetInt("paas", "taskDataKeepDays")
	clearTaskDataByDays(taskKeepDays)

	myMachineDirectionStopMin++
}

func liveStatSyncHandler() {

	allLiveUrl := Configer.GetString("paas", "liveUrl")
	if allLiveUrl == "" {
		allLiveUrl = "127.0.0.1:10003"
	}

	liveUrlList := strings.Split(allLiveUrl, ",") //127.0.0.1:10003,192.168.1.186:10003

	liveStream := &protos.LiveStream{}
	for _, liveUrl := range liveUrlList {
		LiveStatGet(liveUrl, liveStream)
	}

	LiveStatCheck(liveStream)
}

func InitDataModel() {

	Logger.Infof("mims-log-level-info mims-log-class-server, 服务启动！")

	initDb()

	var myTimer1m bool
	easygo.StartTimer(&myTimer1m, 60000, clearTaskHandler)

	//var myTimer10s bool
	//easygo.StartTimer(&myTimer10s, 10000, liveStatSyncHandler)

	initDeviceInfo()
	loadJobBehavior()

	loadPositionAnalysis() //要在loadPositionRelation前执行，否则vmsVideoControl已执行
	loadDevicePosition()
	loadPositionRelation()
}

//-----------------------------------------------------------------------------

func StartProcess(command string) error {

	args := strings.Split(command, " ")
	cmd := exec.Command(args[0], args[1:]...)

	// 执行命令
	err := cmd.Run()
	//	err = cmd.Start()
	if err != nil {
		return err
	}

	//	cmd.Wait()

	return nil
}

func GetLogAnalysisData(logLevel, logClass string, response *protos.LogAnalysisRes) error {

	outFile := "../photos/log/logTmp.txt"
	cmdStr := fmt.Sprintf("../shell/logAna.sh /log/mims/server.log %s %s %s", logLevel, logClass, outFile)

	StartProcess(cmdStr)

	response.Url = "/mims/photos/log/logTmp.txt"

	return nil
}
