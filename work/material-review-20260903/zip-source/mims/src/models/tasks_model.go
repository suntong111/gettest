package models

import (
	"dbs"
	"net/http"
	"os"
	"protos"
	"strconv"

	"biliver.com/easygo"
	"github.com/excelize-master"
	"github.com/satori/go.uuid"
)

func addTaskRecord(taskData *protos.TaskData) error {

	err := dbs.DbAddTaskData(taskData)
	if err != nil {
		return err
	}
	return nil
}

/*
func PutTaskData(request *protos.PutTaskData) error {

	err := dbs.DbPutTaskData(request)
	if err != nil {
		return err
	}

	return nil
}
*/

func GetTaskData(page int, pageSize int, cond *protos.GetTaskDataCond, response *protos.GetTaskDataRes) error {

	taskDataList := make([]protos.TaskData, pageSize)

	err, total, length := dbs.DbGetTaskData(page, pageSize, cond, taskDataList)
	if err != nil {
		return err
	}

	for i, _ := range taskDataList {
		taskDataList[i].Md5 = myLocalImgUrl + taskDataList[i].Md5
	}

	response.TaskDataList = taskDataList[0:length]
	response.Total = total

	return nil
}

func GetTaskDataExportPage(cond *protos.GetTaskDataCond, w http.ResponseWriter) error {

	page := 1
	pageSize := 100

	total := 100

	xlsx := excelize.NewFile()
	xlsx.SetCellValue("Sheet1", "A1", "摄像头地址")
	xlsx.SetCellValue("Sheet1", "B1", "摄像头名称")
	xlsx.SetCellValue("Sheet1", "C1", "采集时间")
	xlsx.SetCellValue("Sheet1", "D1", "报警类型")
	xlsx.SetCellValue("Sheet1", "E1", "报警说明")

	row := 2
	for page = 1; (page-1)*pageSize < total; page++ {
		err, num, length := GetTaskDataExport(page, pageSize, cond, row, xlsx)
		if err != nil {
			return err
		}
		total = num
		row += length
	}

	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", "attachment; filename=报警记录数据.xlsx")
	w.Header().Set("Content-Transfer-Encoding", "binary")
	xlsx.Write(w)

	return nil
}

func GetTaskDataExport(page, pageSize int, cond *protos.GetTaskDataCond, row int, xlsx *excelize.File) (error, int, int) {

	taskDataList := make([]protos.TaskData, pageSize)
	err, total, length := dbs.DbGetTaskData(page, pageSize, cond, taskDataList)
	if err != nil {
		return err, 0, 0
	}

	for i := 0; i < length; i++ {
		insertnumA := "A" + strconv.Itoa(i+row)
		insertnumB := "B" + strconv.Itoa(i+row)
		insertnumC := "C" + strconv.Itoa(i+row)
		insertnumD := "D" + strconv.Itoa(i+row)
		insertnumE := "E" + strconv.Itoa(i+row)

		xlsx.SetCellValue("Sheet1", insertnumA, taskDataList[i].DeviceIp)
		xlsx.SetCellValue("Sheet1", insertnumB, taskDataList[i].DeviceName)
		xlsx.SetCellValue("Sheet1", insertnumC, taskDataList[i].CreateTime)
		xlsx.SetCellValue("Sheet1", insertnumD, taskDataList[i].JobType)
		xlsx.SetCellValue("Sheet1", insertnumE, taskDataList[i].Content)
	}

	return nil, total, length
}

func addTaskData(jobId, isIllegel, jobType, deviceIp, deviceName string, boxes []protos.DetectionBox, content string, md5 string) error {

	uuid, _ := uuid.NewV4()

	taskData := &protos.TaskData{}
	taskData.Uuid = uuid.String()
	taskData.JobId = jobId
	taskData.JobType = jobType
	taskData.CreateTime = easygo.TimeDb()
	taskData.Md5 = md5
	taskData.Status = isIllegel
	taskData.DeviceIp = deviceIp
	taskData.DeviceName = deviceName
	taskData.DetBox = boxes
	//taskData.Confirm = "no"
	taskData.Content = content

	err := addTaskRecord(taskData)
	if err != nil {
		return err
	}

	return nil
}

//=============================taskdata=========================================

func clearTaskDataByDays(day int) error {

	dbTaskData := make([]protos.TaskData, 2000)
	err, length := dbs.DbGetTaskDataBeforeDays(day, 2000, dbTaskData)
	if err != nil {
		return err
	}

	for n, dbV := range dbTaskData {
		if n >= length {
			break
		}

		err = dbs.DbDeleteTaskData(dbV.Uuid)
		if err != nil {
			return err
		}

		os.Remove("../photos/" + dbV.Md5)

		//err = clients.ZimgDelete(dbV.Md5)
		//if err != nil {
		//	return err
		//}
	}

	return nil

}
