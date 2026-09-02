package clients

import (
	"errors"
	//	"fmt"

	"encoding/json"
	"io/ioutil"
	"net/http"
	"protos"
	"strconv"

	"strings"
	//	"biliver.com/easygo"
)

var (
	myVmsUrl   string
	myVideoVms []string
	myPhotoIms []string
)

func PostOnvifVmsVideo(paasId string, videoVms string, request *protos.PostOnvifVideoReq, response *protos.PostOnvifVideoRes) error {

	vmsUrl := myVmsUrl
	if videoVms != "" {
		vmsUrl = videoVms
	}

	destUrl := "http://" + vmsUrl + "/vms/video"
	output, err := json.Marshal(request)
	if err != nil {
		return err
	}

	sendBody := strings.NewReader(string(output))
	req, err := http.NewRequest("POST", destUrl, sendBody)
	if err != nil {
		return err
	}

	query := req.URL.Query()
	query.Add("paasId", paasId)
	req.URL.RawQuery = query.Encode()

	//	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")
	//	fmt.Println(string(output)) /////////////////////
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		Logger.Errorf("http.Client do request failed, err:%s\n", err.Error())
		return err
	}

	defer resp.Body.Close()

	if resp.StatusCode == 200 {
		body, err := ioutil.ReadAll(resp.Body)
		if err != nil {
			return err
		}

		err = json.Unmarshal(body, response)
		if err != nil {
			Logger.Errorf("ForwardVmsStartMsg parse failed, " + err.Error())
			return err
		}

		//		fmt.Println(string(body)) /////////////////////
		return nil
	}

	return errors.New("response error")
}

func DeleteOnvifVmsVideo(videoVms string, request *protos.DeleteOnvifVideoReq) error {

	vmsUrl := myVmsUrl
	if videoVms != "" {
		vmsUrl = videoVms
	}

	destUrl := "http://" + vmsUrl + "/vms/video"

	req, err := http.NewRequest("DELETE", destUrl, nil)
	if err != nil {
		return err
	}
	//	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	query := req.URL.Query()
	query.Add("channelId", strconv.Itoa(request.ChannelId))
	query.Add("uuid", request.Uuid)
	query.Add("subtype", request.SubType)
	query.Add("pushModel", request.PushModel)
	query.Add("analysis", request.Analysis)
	req.URL.RawQuery = query.Encode()

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		Logger.Errorf("http.Client do request failed, err:%s\n", err.Error())
		return err
	}

	//	fmt.Println(req) /////////////////////

	defer resp.Body.Close()

	if resp.StatusCode == 200 {
		return nil
	}

	return errors.New("response error")
}

//=============================================================================

func GetVmsInfo() []string {

	return myVideoVms
}

func GetImsInfo() []string {

	return myPhotoIms
}

func init() {
	videoVmsStr := Configer.GetString("paas", "videoVms")

	myVideoVms = strings.Split(videoVmsStr, ",")
	Logger.Debugf("videoVms: %v", myVideoVms)
	//if len(myVideoVms) == 0 {
	//	Logger.Errorf("videoVms is error")
	//}

	photoImsStr := Configer.GetString("paas", "photoIms")

	myPhotoIms = strings.Split(photoImsStr, ",")
	Logger.Debugf("photoIms: %v", myPhotoIms)

	// 先处理, 后续负载均衡重新优化
	//myVmsUrl = myVideoVms[0]
	myVmsUrl = "127.0.0.1:6633" //不分析视频，默认使用本机

}
