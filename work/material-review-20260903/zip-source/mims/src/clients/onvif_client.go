package clients

import (
	"encoding/xml"
	"errors"

	"fmt"
	"io/ioutil"

	//	"os"
	"protos"
	"strconv"
	"strings"

	//	"time" //////////

	"github.com/yakovlevdmv/goonvif"
	"github.com/yakovlevdmv/goonvif/Device"

	"github.com/yakovlevdmv/goonvif/Event"
	"github.com/yakovlevdmv/goonvif/Media"
	"github.com/yakovlevdmv/goonvif/PTZ"
	"github.com/yakovlevdmv/goonvif/Replay"
	"github.com/yakovlevdmv/goonvif/Search"
	"github.com/yakovlevdmv/goonvif/xsd"
	"github.com/yakovlevdmv/goonvif/xsd/onvif"
	//	"biliver.com/easygo" //////////////
)

type ProfileTokens struct {
	ProfileToken                  string
	VideoSourceConfigurationToken string
}

type ChannelProfiles struct {
	Profiles []ProfileTokens
}

var myDeviceProfiles map[string]*ChannelProfiles

func addDeviceProfiles(ip string, profiles *ChannelProfiles) error {

	myDeviceProfiles[ip] = profiles
	return nil
}

//channel从0开始
func getDeviceProfile(ip string, channel int) (error, string) {

	if myDeviceProfiles[ip] == nil {
		return errors.New("can't find Profile ip"), ""
	}

	if (channel >= len(myDeviceProfiles[ip].Profiles)) || (channel < 0) {
		return errors.New("can't find Profile channel"), ""
	}

	return nil, myDeviceProfiles[ip].Profiles[channel].ProfileToken
}

func GetDeviceProfile(ip string, channel int) (error, string) {

	return getDeviceProfile(ip, channel)
}

//channel从0开始
func getVideoSourceToken(ip string, channel int) (error, string) {

	if myDeviceProfiles[ip] == nil {
		return errors.New("can't find Profile ip"), ""
	}

	if (channel >= len(myDeviceProfiles[ip].Profiles)) || (channel < 0) {
		return errors.New("can't find Profile channel"), ""
	}

	return nil, myDeviceProfiles[ip].Profiles[channel].VideoSourceConfigurationToken
}

type PresetInfo struct {
	Index int    `json:"index"`
	Name  string `json:"name"`
}

func GetOnvifDeviceCode(serverIp string, port int, user string, pass string) (error, string) {

	//onvifAddr := serverIp + ":80"
	onvifAddr := serverIp + ":" + strconv.Itoa(port)
	//	dev, err := goonvif.NewDevice(onvifAddr)
	dev, err := goonvif.NewDeviceWithAuth(onvifAddr, user, pass)
	if err != nil {
		Logger.Errorf("init onvif device error:%s", err.Error())
		return err, ""
	}
	dev.Authenticate(user, pass)

	deviceInformation := Device.GetDeviceInformation{}

	//Commands execution
	deviceInformationResponse, err := dev.CallMethod(deviceInformation)
	if deviceInformationResponse != nil {
		defer deviceInformationResponse.Body.Close()
	}

	if err != nil {
		Logger.Errorf("ReadAll onvif device error:%s", err.Error())
		return err, ""
	} else {
		b, err := ioutil.ReadAll(deviceInformationResponse.Body)
		if err != nil {
			Logger.Errorf("ReadAll onvif device error:%s, ip:%s", err.Error(), serverIp)
			return err, ""
		}

		getRes := &protos.GetDeviceInformationRes{}
		xml.Unmarshal(b, getRes)

		//		fmt.Println(string(b)) ////////////
		//        <tds:GetDeviceInformationResponse>
		//            <tds:Manufacturer>HIKVISION</tds:Manufacturer>
		//            <tds:Model>DS-2CD5124EFWD-IZ/WSD</tds:Model>
		//            <tds:FirmwareVersion>V5.5.83 build 190402</tds:FirmwareVersion>
		//            <tds:SerialNumber>DS-2CD5124EFWD-IZ/WSD20190520AACHD21544884</tds:SerialNumber>
		//            <tds:HardwareId>88</tds:HardwareId>
		//        </tds:GetDeviceInformationResponse>

		return nil, string(getRes.Body.GetDeviceInfoResp.SerialNumber)
	}
}

func GetOnvifDevicePreset(serverIp string, port int, user string, pass string, channel int) (error, []protos.PresetInfo) {

	presetInfos := make([]protos.PresetInfo, 0)

	//onvifAddr := serverIp + ":80"
	onvifAddr := serverIp + ":" + strconv.Itoa(port)
	dev, err := goonvif.NewDevice(onvifAddr)
	if err != nil {
		Logger.Errorf("init onvif device error:%s", err.Error())
		return err, presetInfos
	}
	dev.Authenticate(user, pass)

	err, profile := getDeviceProfile(serverIp, channel)
	if err != nil {
		Logger.Errorf("get Device Profile error:%s", err.Error())
		return err, presetInfos
	}

	ptzGetPresets := PTZ.GetPresets{
		XMLName:      "GetPresets",
		ProfileToken: (onvif.ReferenceToken)(profile),
	}
	ptzGetPresetsRes, err := dev.CallMethod(ptzGetPresets)
	if ptzGetPresetsRes != nil {
		defer ptzGetPresetsRes.Body.Close()
	}

	if err != nil {
		return err, presetInfos
	}

	body, err := ioutil.ReadAll(ptzGetPresetsRes.Body)
	if err != nil {
		Logger.Errorf("ReadAll onvif device error:%s", err.Error())
		return err, presetInfos
	}

	//	fmt.Println(string(body)) /////////////////

	getRes := &protos.GetPresetsRes{}
	xml.Unmarshal(body, getRes)

	for _, preset := range getRes.Body.GetPresetsResponse.Preset {
		index, err := strconv.Atoi((string)(preset.Token))
		if err != nil {
			Logger.Errorf("Atoi preset.Token failed, " + err.Error())
			return err, presetInfos
		}
		var vpreset protos.PresetInfo
		vpreset.Index = index
		vpreset.Name = (string)(preset.Name)
		vpreset.PosX = (float32)(preset.PTZPosition.PanTilt.X)
		vpreset.PosY = (float32)(preset.PTZPosition.PanTilt.Y)
		vpreset.Zoom = (float32)(preset.PTZPosition.Zoom.X)
		presetInfos = append(presetInfos, vpreset)
		//		fmt.Printf("index:%s, name:%s\n", preset.Token, preset.Name)
	}

	return nil, presetInfos
}

func SetOnvifDevicePreset(serverIp string, port int, user string, pass string, channel int, presetIndex int, presetName string) error {

	//onvifAddr := serverIp + ":80"
	onvifAddr := serverIp + ":" + strconv.Itoa(port)
	dev, err := goonvif.NewDevice(onvifAddr)
	if err != nil {
		Logger.Errorf("init onvif device error:%s", err.Error())
		return err
	}
	dev.Authenticate(user, pass)

	err, profile := getDeviceProfile(serverIp, channel)
	if err != nil {
		Logger.Errorf("get Device Profile error:%s", err.Error())
		return err
	}

	ptzSetPreset := PTZ.SetPreset{
		XMLName:      "SetPreset",
		ProfileToken: (onvif.ReferenceToken)(profile),
		PresetToken:  (onvif.ReferenceToken)(strconv.Itoa(presetIndex)),
		PresetName:   (xsd.String)(presetName),
	}
	ptzSetPresetRes, err := dev.CallMethod(ptzSetPreset)
	if ptzSetPresetRes != nil {
		defer ptzSetPresetRes.Body.Close()
	}

	if err != nil {
		return err
	}

	body, err := ioutil.ReadAll(ptzSetPresetRes.Body)
	if err != nil {
		Logger.Errorf("ReadAll onvif device error:%s", err.Error())
		return err
	}

	setRes := &protos.SetPresetRes{}
	xml.Unmarshal(body, setRes)

	if setRes.Body.SetPresetResponse.PresetToken == (onvif.ReferenceToken)(strconv.Itoa(presetIndex)) {
		return nil
	} else {
		Logger.Errorf("SetPresetResponse onvif device error")
		return errors.New("SetPresetResponse error")
	}
}

func RemoveOnvifDevicePreset(serverIp string, port int, user string, pass string, channel int, presetIndex int) error {

	//onvifAddr := serverIp + ":80"
	onvifAddr := serverIp + ":" + strconv.Itoa(port)
	dev, err := goonvif.NewDevice(onvifAddr)
	if err != nil {
		Logger.Errorf("init onvif device error:%s", err.Error())
		return err
	}
	dev.Authenticate(user, pass)

	err, profile := getDeviceProfile(serverIp, channel)
	if err != nil {
		Logger.Errorf("get Device Profile error:%s", err.Error())
		return err
	}

	ptzRemovePreset := PTZ.RemovePreset{
		XMLName:      "RemovePreset",
		ProfileToken: (onvif.ReferenceToken)(profile),
		PresetToken:  (onvif.ReferenceToken)(strconv.Itoa(presetIndex)),
	}
	ptzRemovePresetRes, err := dev.CallMethod(ptzRemovePreset)
	if ptzRemovePresetRes != nil {
		defer ptzRemovePresetRes.Body.Close()
	}

	if err != nil {
		return err
	}

	_, err = ioutil.ReadAll(ptzRemovePresetRes.Body)
	if err != nil {
		Logger.Errorf("ReadAll onvif device error:%s", err.Error())
		return err
	}

	return nil
}

func GotoOnvifDevicePreset(serverIp string, port int, user string, pass string, channel int, presetIndex int) error {

	//onvifAddr := serverIp + ":80"
	onvifAddr := serverIp + ":" + strconv.Itoa(port)
	dev, err := goonvif.NewDevice(onvifAddr)
	if err != nil {
		Logger.Errorf("init onvif device error:%s", err.Error())
		return err
	}
	dev.Authenticate(user, pass)

	err, profile := getDeviceProfile(serverIp, channel)
	if err != nil {
		Logger.Errorf("get Device Profile error:%s", err.Error())
		return err
	}

	ptzGotoPreset := PTZ.GotoPreset{
		XMLName:      "GotoPreset",
		ProfileToken: (onvif.ReferenceToken)(profile),
		PresetToken:  (onvif.ReferenceToken)(strconv.Itoa(presetIndex)),
		//		Speed:        strconv.Itoa(speed), ////////////////////////////////
	}
	ptzGotoPresetRes, err := dev.CallMethod(ptzGotoPreset)
	if ptzGotoPresetRes != nil {
		defer ptzGotoPresetRes.Body.Close()
	}

	if err != nil {
		return err
	}

	_, err = ioutil.ReadAll(ptzGotoPresetRes.Body)
	if err != nil {
		Logger.Errorf("ReadAll onvif device error:%s", err.Error())
		return err
	}

	return nil
}

/*
type ContinuousMove struct {
	XMLName      string               `xml:"tptz:ContinuousMove"`
	ProfileToken onvif.ReferenceToken `xml:"tptz:ProfileToken"`
	Velocity     onvif.PTZSpeed       `xml:"tptz:Velocity"`
	//	Timeout      xsd.Duration         `xml:"tptz:Timeout"` /////////////////////需要注释掉，否则摄像头报错TimeoutNotSupported
}
*/
func SetOnvifContinuousMoveStart(serverIp string, port int, user string, pass string, channel int, cmd string, speed int) error {

	//onvifAddr := serverIp + ":80"
	onvifAddr := serverIp + ":" + strconv.Itoa(port)
	dev, err := goonvif.NewDevice(onvifAddr)
	if err != nil {
		Logger.Errorf("init onvif device error:%s", err.Error())
		return err
	}
	dev.Authenticate(user, pass)

	err, profile := getDeviceProfile(serverIp, channel)
	if err != nil {
		Logger.Errorf("get Device Profile error:%s", err.Error())
		return err
	}

	panTilt := onvif.Vector2D{}
	zoom := onvif.Vector1D{}
	ptzSpeed := onvif.PTZSpeed{}

	if cmd == "up" {
		panTilt.X = 0.0
		panTilt.Y = (float64)(speed+1) * 0.1
		ptzSpeed.PanTilt = panTilt
	} else if cmd == "down" {
		panTilt.X = 0.0
		panTilt.Y = 0.0 - (float64)(speed+1)*0.1
		ptzSpeed.PanTilt = panTilt
	} else if cmd == "left" {
		panTilt.X = 0.0 - (float64)(speed+1)*0.1
		panTilt.Y = 0.0
		ptzSpeed.PanTilt = panTilt
	} else if cmd == "right" {
		panTilt.X = (float64)(speed+1) * 0.1
		panTilt.Y = 0.0
		ptzSpeed.PanTilt = panTilt
	} else if cmd == "zoomIn" {
		zoom.X = (float64)(speed+1) * 0.1
		ptzSpeed.Zoom = zoom
	} else if cmd == "zoomOut" {
		zoom.X = 0.0 - (float64)(speed+1)*0.1
		ptzSpeed.Zoom = zoom
	} else if cmd == "focusAdd" {
		return nil
	} else if cmd == "focusDec" {
		return nil
	} else if cmd == "irisAdd" {
		return nil
	} else if cmd == "irisDec" {
		return nil
	}

	ptzContinuousMove := PTZ.ContinuousMove{
		XMLName:      "ContinuousMove",
		ProfileToken: (onvif.ReferenceToken)(profile),
		Velocity:     ptzSpeed,
	}
	ptzContinuousMoveRes, err := dev.CallMethod(ptzContinuousMove)
	if ptzContinuousMoveRes != nil {
		defer ptzContinuousMoveRes.Body.Close()
	}

	if err != nil {
		return err
	}

	_, err = ioutil.ReadAll(ptzContinuousMoveRes.Body)
	if err != nil {
		Logger.Errorf("ReadAll ptz ContinuousMove Res error:%s", err.Error())
		return err
	}

	return nil
}

func SetOnvifContinuousMoveStop(serverIp string, port int, user string, pass string, channel int, cmd string) error {

	//onvifAddr := serverIp + ":80"
	onvifAddr := serverIp + ":" + strconv.Itoa(port)
	dev, err := goonvif.NewDevice(onvifAddr)
	if err != nil {
		Logger.Errorf("init onvif device error:%s", err.Error())
		return err
	}
	dev.Authenticate(user, pass)

	err, profile := getDeviceProfile(serverIp, channel)
	if err != nil {
		Logger.Errorf("get Device Profile error:%s", err.Error())
		return err
	}

	var panTilt bool
	var zoom bool

	if (cmd == "up") || (cmd == "down") || (cmd == "left") || (cmd == "right") {
		panTilt = true
		zoom = false
	} else if (cmd == "zoomIn") || (cmd == "zoomOut") {
		panTilt = false
		zoom = true
	} else {
		return nil
	}

	ptzStop := PTZ.Stop{
		XMLName:      "Stop",
		ProfileToken: (onvif.ReferenceToken)(profile),
		PanTilt:      (xsd.Boolean)(panTilt),
		Zoom:         (xsd.Boolean)(zoom),
	}
	ptzStopRes, err := dev.CallMethod(ptzStop)
	if ptzStopRes != nil {
		defer ptzStopRes.Body.Close()
	}

	if err != nil {
		return err
	}

	_, err = ioutil.ReadAll(ptzStopRes.Body)
	if err != nil {
		Logger.Errorf("ReadAll ptz ptzStop Res error:%s", err.Error())
		return err
	}

	return nil
}

func SetOnvifAuxiliaryCommand(serverIp string, port int, user string, pass string, cmd string) error {

	//onvifAddr := serverIp + ":80"
	onvifAddr := serverIp + ":" + strconv.Itoa(port)
	dev, err := goonvif.NewDevice(onvifAddr)
	if err != nil {
		Logger.Errorf("init onvif device error:%s", err.Error())
		return err
	}
	dev.Authenticate(user, pass)

	auxiliaryCommand := Device.SendAuxiliaryCommand{
		XMLName:          "SendAuxiliaryCommand",
		AuxiliaryCommand: onvif.AuxiliaryData(cmd),
	}
	auxiliaryCommandRes, err := dev.CallMethod(auxiliaryCommand)
	if auxiliaryCommandRes != nil {
		defer auxiliaryCommandRes.Body.Close()
	}

	if err != nil {
		return err
	}

	body, err := ioutil.ReadAll(auxiliaryCommandRes.Body)
	if err != nil {
		Logger.Errorf("ReadAll AuxiliaryCommand Res error:%s", err.Error())
		return err
	}

	fmt.Println("AuxiliaryCommand Res:", string(body))
	/*
		getRes := &protos.SetAuxiliaryRes{}
		err = xml.Unmarshal(body, getRes)
		if err != nil {
			return err
		}
	*/
	return nil
}

/*
type GetProfilesResponse struct {
	//	Profiles onvif.Profile
	Profiles []onvif.Profile //修改为[]，有多个
}
*/
func GetOnvifProfiles(serverIp string, port int, user string, pass string) error {

	//onvifAddr := serverIp + ":80"
	onvifAddr := serverIp + ":" + strconv.Itoa(port)
	//	dev, err := goonvif.NewDevice(onvifAddr)
	dev, err := goonvif.NewDeviceWithAuth(onvifAddr, user, pass)
	if err != nil {
		Logger.Errorf("init onvif device error:%s", err.Error())
		return err
	}
	dev.Authenticate(user, pass)

	profiles_req := Media.GetProfiles{}
	profiles_resp, err := dev.CallMethod(profiles_req)
	if profiles_resp != nil {
		defer profiles_resp.Body.Close()
	}

	if err != nil {
		fmt.Println("resp error!", err)
		return err
	}

	body, err := ioutil.ReadAll(profiles_resp.Body)
	if err != nil {
		Logger.Errorf("ReadAll onvif device error:%s", err.Error())
		return err
	}

	//	fmt.Println(string(body)) ////////////////////

	getRes := &protos.GetProfilesRes{}
	err = xml.Unmarshal(body, getRes)
	if err != nil {
		return err
	}

	profiles := &ChannelProfiles{Profiles: make([]ProfileTokens, 0)}
	for _, profile := range getRes.Body.GetProfilesResp.Profiles {
		//		fmt.Println(string(profile.Token))
		token := ProfileTokens{}
		token.ProfileToken = string(profile.Token)
		token.VideoSourceConfigurationToken = string(profile.VideoSourceConfiguration.SourceToken)
		//		fmt.Println(token.ProfileToken, token.VideoSourceConfigurationToken) /////////
		profiles.Profiles = append(profiles.Profiles, token)
	}
	//	fmt.Println(profiles)        /////////
	return addDeviceProfiles(serverIp, profiles)

	/*

	   ProfileToken001
	   ProfileToken002
	   ProfileToken003
	   ProfileToken004
	   ProfileToken005
	   ProfileToken009
	   ProfileToken010
	   ProfileToken011
	   ProfileToken012
	   ProfileToken013

	   MediaProfile000
	   MediaProfile001

	*/

}

func GetOnvifSnapshotUri(serverIp string, port int, user string, pass string, channel int) (error, string) {

	//onvifAddr := serverIp + ":80"
	onvifAddr := serverIp + ":" + strconv.Itoa(port)
	dev, err := goonvif.NewDevice(onvifAddr)
	if err != nil {
		Logger.Errorf("init onvif device error:%s", err.Error())
		return err, ""
	}
	dev.Authenticate(user, pass)

	//	fmt.Println("-----", serverIp, channel) ///
	err, profile := getDeviceProfile(serverIp, channel)
	if err != nil {
		Logger.Errorf("get Device Profile error:%s", err.Error())
		return err, ""
	}

	getSnapshotUri := Media.GetSnapshotUri{
		XMLName:      "GetSnapshotUri",
		ProfileToken: (onvif.ReferenceToken)(profile),
	}

	getSnapshotUriRes, err := dev.CallMethod(getSnapshotUri)
	if getSnapshotUriRes != nil {
		defer getSnapshotUriRes.Body.Close()
	}

	if err != nil {
		fmt.Println("resp error!", err)
		return err, ""
	}

	body, err := ioutil.ReadAll(getSnapshotUriRes.Body)
	if err != nil {
		Logger.Errorf("ReadAll getSnapshotUriRes error:%s", err.Error())
		return err, ""
	}

	//fmt.Println("------------------\n")
	//fmt.Println(string(body))

	getRes := &protos.GetSnapshotUriRes{}
	xml.Unmarshal(body, getRes)

	return nil, (string)(getRes.Body.GetSnapshotResp.MediaUri.Uri)
}

/*
event types.go中
type CreatePullPointSubscription struct {
	XMLName string `xml:"tev:CreatePullPointSubscription"`
	Filter  FilterType `xml:"tev:Filter"`
	InitialTerminationTime AbsoluteOrRelativeTimeType `xml:"tev:InitialTerminationTime"`
	SubscriptionPolicy     SubscriptionPolicy `xml:"tev:SubscriptionPolicy"`
}
换成
type FilterTypeNew struct {
	XMLName    string `xml:"Filter"`
	Dialect    string `xml:"Dialect,attr"`
	Expression string `xml:"TopicExpression"`
}
type CreatePullPointSubscription struct {
	XMLName                string             `xml:"CreatePullPointSubscription"`
	Xmlns                  string             `xml:"xmlns,attr"`
	Filter                 FilterTypeNew      `xml:"Filter"`
	InitialTerminationTime string             `xml:"InitialTerminationTime"`
	SubscriptionPolicy     SubscriptionPolicy `xml:"tev:SubscriptionPolicy"`
}

device.go中

endpoint = dev.endpoints["Event"]
换成
endpoint = dev.endpoints["Events"]

*/

func CreateOnvifSubscription(serverIp string, port int, user string, pass string) (error, string) {

	//onvifAddr := serverIp + ":80"
	onvifAddr := serverIp + ":" + strconv.Itoa(port)
	dev, err := goonvif.NewDevice(onvifAddr)
	if err != nil {
		Logger.Errorf("init onvif device error:%s", err.Error())
		return err, ""
	}
	dev.Authenticate(user, pass)

	createSubscription := Event.CreatePullPointSubscription{
		XMLName: "CreatePullPointSubscription",
		Xmlns:   "http://www.onvif.org/ver10/events/wsdl",
		Filter:  Event.FilterTypeNew{Dialect: "http://www.onvif.org/ver10/tev/topicExpression/ConcreteSet", Expression: "tns1:RuleEngine//."},
		//		InitialTerminationTime: "PT600S",
		InitialTerminationTime: "PT5M",
		SubscriptionPolicy:     Event.SubscriptionPolicy{ChangedOnly: true}, /////////////
	}

	createSubscriptionRes, err := dev.CallMethod(createSubscription)
	if createSubscriptionRes != nil {
		defer createSubscriptionRes.Body.Close()
	}

	if err != nil {
		fmt.Println("resp error!", err)
		return err, ""
	}

	body, err := ioutil.ReadAll(createSubscriptionRes.Body)
	if err != nil {
		Logger.Errorf("ReadAll createSubscriptionRes error:%s", err.Error())
		return err, ""
	}

	getRes := &protos.CreatePullPointSubscriptionRes{}
	err = xml.Unmarshal(body, getRes)
	if err != nil {
		return err, ""
	}

	//fmt.Println("------------------\n")
	//	fmt.Println(string(body))                                                              ///////////
	fmt.Println(getRes.Body.CreatePullPointSubscriptionResp.SubscriptionReference.Address) /////////////

	return nil, getRes.Body.CreatePullPointSubscriptionResp.SubscriptionReference.Address
}

/*
type PullMessages struct {
	XMLName      string       `xml:"tev:PullMessages"`
	Timeout      xsd.Duration `xml:"tev:Timeout"`
	MessageLimit xsd.Int      `xml:"tev:MessageLimit"`
}
换成
type PullMessages struct {
	XMLName      string       `xml:"tev:PullMessages"`
	Xmlns        string       `xml:"xmlns,attr"` ///////////////add
	Timeout      xsd.Duration `xml:"tev:Timeout"`
	MessageLimit xsd.Int      `xml:"tev:MessageLimit"`
}

device.go中新增
func (dev device) callAuthorizedMethod(endpoint string, method interface{}) (*http.Response, error) {
	//add
	if (headKey != "") && (headVal != "") {
		soap.AddHeadAttr(headKey, headVal)
	}
}

var headKey string
var headVal string

func (dev device) SetDeviceHeadAttr(key, val string) error {

	headKey = key
	headVal = val
	return nil
}


soapBuilder.go中新增
func (msg *SoapMessage) AddHeadAttr(key, val string) {

	attrStr := fmt.Sprintf("<%s>%s</%s>", key, val, key)
	msg.AddStringHeaderContent(string(attrStr))
}

*/

func PullOnvifMessages(serverIp string, port int, user string, pass string, eventPath string) (error, string) {

	//onvifAddr := serverIp + ":80"
	onvifAddr := serverIp + ":" + strconv.Itoa(port)
	dev, err := goonvif.NewDevice(onvifAddr)
	if err != nil {
		Logger.Errorf("init onvif device error:%s", err.Error())
		return err, ""
	}
	dev.Authenticate(user, pass)

	pullMessages := Event.PullMessages{
		XMLName:      "PullMessages",
		Xmlns:        "http://www.onvif.org/ver10/events/wsdl",
		Timeout:      "PT1M",
		MessageLimit: 1024,
	}

	//	dev.SetDeviceHeadAttr("To", eventPath) //////////////need add
	pullMessagesRes, err := dev.CallMethod(pullMessages)
	if pullMessagesRes != nil {
		defer pullMessagesRes.Body.Close()
	}

	if err != nil {
		fmt.Println("resp error!", err)
		return err, ""
	}

	body, err := ioutil.ReadAll(pullMessagesRes.Body)
	if err != nil {
		Logger.Errorf("ReadAll pullMessagesRes error:%s", err.Error())
		return err, ""
	}

	fmt.Println("------------------\n")
	fmt.Println(string(body))

	return nil, ""

	/*	getRes := &protos.CreatePullPointSubscriptionRes{}
		err = xml.Unmarshal(body, getRes)
		if err != nil {
			return err, ""
		}

		//	fmt.Println(getRes.Body.CreatePullPointSubscriptionResp.CurrentTime)

		return nil, getRes.Body.CreatePullPointSubscriptionResp.SubscriptionReference.Address
	*/
}

/*
onvif.go
type OSDPosConfiguration struct {
	Type      string                       `xml:"onvif:Type"`
	Pos       Vector                       `xml:"onvif:Pos"`
	Extension OSDPosConfigurationExtension `xml:"onvif:Extension"`
}
换成
type OSDPosConfiguration struct {
	Type      string                       `xml:"onvif:Type"`
	Pos       VectorStr                    `xml:"onvif:Pos"`
	Extension OSDPosConfigurationExtension `xml:"onvif:Extension"`
}
增加：
type VectorStr struct {
	X string `xml:"x,attr"`
	Y string `xml:"y,attr"`
}

onvif.OSDConfiguration 改为
type OSDs struct {
	DeviceEntity                  `xml:"token,attr"`
	VideoSourceConfigurationToken OSDReference              `xml:"VideoSourceConfigurationToken"`
	Type                          OSDType                   `xml:"Type"`
	Position                      OSDPosConfiguration       `xml:"Position"`
	TextString                    OSDTextConfiguration      `xml:"TextString"`
	Image                         OSDImgConfiguration       `xml:"Image"`
	Extension                     OSDConfigurationExtension `xml:"Extension"`
}

OSDPosConfiguration和OSDTextConfiguration中所有”onvif:“去掉


type GetOSDsResponse struct {
	//	OSDs onvif.OSDConfiguration
	OSDs []onvif.OSDs //修改为[]，可能有多个
}
*/
func GetOnvifOSDs(serverIp string, port int, user string, pass string, channel int) (error, []protos.OSDInfo) {

	osdInfos := make([]protos.OSDInfo, 0)

	//onvifAddr := serverIp + ":80"
	onvifAddr := serverIp + ":" + strconv.Itoa(port)
	dev, err := goonvif.NewDevice(onvifAddr)
	if err != nil {
		Logger.Errorf("init onvif device error:%s", err.Error())
		return err, osdInfos
	}
	dev.Authenticate(user, pass)

	err, videoSourceToken := getVideoSourceToken(serverIp, channel)
	if err != nil {
		Logger.Errorf("get Device VideoSourceToken error:%s", err.Error())
		return err, osdInfos
	}

	getOSDs := Media.GetOSDs{
		XMLName:            "GetOSDs",
		ConfigurationToken: (onvif.ReferenceToken)(videoSourceToken),
	}

	getOSDsRes, err := dev.CallMethod(getOSDs)
	if getOSDsRes != nil {
		defer getOSDsRes.Body.Close()
	}

	if err != nil {
		fmt.Println("resp error!", err)
		return err, osdInfos
	}

	body, err := ioutil.ReadAll(getOSDsRes.Body)
	if err != nil {
		Logger.Errorf("ReadAll getOSDsRes error:%s", err.Error())
		return err, osdInfos
	}

	//	fmt.Println("----------------") ///////////////////////
	//	fmt.Println(string(body)) ///////////////////////

	getRes := &protos.GetOSDsRes{}
	xml.Unmarshal(body, getRes)

	for _, osd := range getRes.Body.GetOSDsResp.OSDs {
		if (osd.Type == "Text") && (osd.TextString.Type == "Plain") {

			osdInfo := protos.OSDInfo{}
			osdInfo.OsdToken = string(osd.DeviceEntity.Token)
			osdInfo.PosX = osd.Position.Pos.X
			osdInfo.PosY = osd.Position.Pos.Y
			osdInfo.Text = string(osd.TextString.PlainText)
			osdInfos = append(osdInfos, osdInfo)
			//			fmt.Println(osdInfo) ////////////
		}
	}

	return nil, osdInfos
}

/*
onvif.go中
CreateOSD 换成
type CreateOSD struct {
	XMLName string     `xml:"trt:CreateOSD"`
	OSD     onvif.OSDs `xml:"trt:OSD"`
}

CreateOSDResponse 换成
type CreateOSDResponse struct {
	OSDToken onvif.ReferenceToken `xml:"OSDToken"`
}

type OSDColor struct {
	Transparent int `xml:"Transparent,attr"`

	Color Color `xml:"onvif:Color"`
}
type Color struct {
	X          float64    `xml:"X,attr"`
	Y          float64    `xml:"Y,attr"`
	Z          float64    `xml:"Z,attr"`
	Colorspace xsd.AnyURI `xml:"Colorspace,attr"`
}
换成
type OSDColor1 struct {
	Color Color1 `xml:"Color"`
}
type Color1 struct {
	X          string     `xml:"X,attr"`
	Y          string     `xml:"Y,attr"`
	Z          string     `xml:"Z,attr"`
	Colorspace xsd.AnyURI `xml:"Colorspace,attr"`
}
*/
func CreateOnvifOSD(serverIp string, port int, user string, pass string, channel int, posX string, posY string, text string) (error, string) {

	//onvifAddr := serverIp + ":80"
	onvifAddr := serverIp + ":" + strconv.Itoa(port)
	dev, err := goonvif.NewDevice(onvifAddr)
	if err != nil {
		Logger.Errorf("init onvif device error:%s", err.Error())
		return err, ""
	}
	dev.Authenticate(user, pass)

	//err, videoSourceToken := getVideoSourceToken(serverIp, channel)
	//if err != nil {
	//	Logger.Errorf("get Device VideoSourceToken error:%s", err.Error())
	//	return err, ""
	//}

	osd := onvif.OSDs{}
	//osd.VideoSourceConfigurationToken = (onvif.OSDReference)(videoSourceToken)
	osd.VideoSourceConfigurationToken = (onvif.OSDReference)("VideoSourceToken")
	osd.Type = (onvif.OSDType)("Text")
	osd.Position = onvif.OSDPosConfiguration{Type: "Custom", Pos: onvif.VectorStr{X: posX, Y: posY}}
	//	osd.TextString = onvif.OSDTextConfiguration{Type: "Plain", PlainText: (xsd.String)(text)}
	osd.TextString = onvif.OSDTextConfiguration{Type: "Plain", PlainText: (xsd.String)(text), FontSize: 32, FontColor: onvif.OSDColor1{Color: onvif.Color1{X: "0.00", Y: "0.00", Z: "0.00", Colorspace: (xsd.AnyURI)("http://www.onvif.org/ver10/colorspace/YCbCr")}}, Extension: "<ChannelName>true</ChannelName>"}

	createOSD := Media.CreateOSD{
		XMLName: "CreateOSD",
		OSD:     osd,
	}

	createOSDRes, err := dev.CallMethod(createOSD)
	if createOSDRes != nil {
		defer createOSDRes.Body.Close()
	}

	if err != nil {
		fmt.Println("resp error!", err)
		return err, ""
	}

	body, err := ioutil.ReadAll(createOSDRes.Body)
	if err != nil {
		Logger.Errorf("ReadAll createOSDRes error:%s", err.Error())
		return err, ""
	}

	//fmt.Println("----------------", videoSourceToken) ///////////////////////
	//fmt.Println(string(body))                         ///////////////////////

	createRes := &protos.CreateOSDsRes{}
	xml.Unmarshal(body, createRes)

	if createRes.Body.CreateOSDsResp.OSDToken == "" {
		fmt.Println("create fail") ///////////////////////
		return errors.New("create fail"), ""
	}

	fmt.Println(string(createRes.Body.CreateOSDsResp.OSDToken)) ///////////////////////
	return nil, string(createRes.Body.CreateOSDsResp.OSDToken)
}

/*
onvif.go中
SetOSD 换成
type SetOSD struct {
	XMLName string     `xml:"trt:SetOSD"`
	OSD     onvif.OSDs `xml:"trt:OSD"`
}
*/
func SetOnvifOSD(serverIp string, port int, user string, pass string, channel int, posX string, posY string, text string, osdToken string) error {

	//onvifAddr := serverIp + ":80"
	onvifAddr := serverIp + ":" + strconv.Itoa(port)
	dev, err := goonvif.NewDevice(onvifAddr)
	if err != nil {
		Logger.Errorf("init onvif device error:%s", err.Error())
		return err
	}
	dev.Authenticate(user, pass)

	//err, videoSourceToken := getVideoSourceToken(serverIp, channel)
	//if err != nil {
	//	Logger.Errorf("get Device VideoSourceToken error:%s", err.Error())
	//	return err
	//}

	osd := onvif.OSDs{}
	osd.DeviceEntity = onvif.DeviceEntity{Token: (onvif.ReferenceToken)(osdToken)}
	//osd.VideoSourceConfigurationToken = (onvif.OSDReference)(videoSourceToken)
	osd.VideoSourceConfigurationToken = (onvif.OSDReference)("VideoSourceToken")
	osd.Type = (onvif.OSDType)("Text")
	osd.Position = onvif.OSDPosConfiguration{Type: "Custom", Pos: onvif.VectorStr{X: posX, Y: posY}}
	//	osd.TextString = onvif.OSDTextConfiguration{Type: "Plain", PlainText: (xsd.String)(text)}
	osd.TextString = onvif.OSDTextConfiguration{Type: "Plain", PlainText: (xsd.String)(text), FontSize: 32, FontColor: onvif.OSDColor1{Color: onvif.Color1{X: "0.00", Y: "0.00", Z: "0.00", Colorspace: (xsd.AnyURI)("http://www.onvif.org/ver10/colorspace/YCbCr")}}, Extension: "<ChannelName>true</ChannelName>"}

	setOSD := Media.SetOSD{
		XMLName: "SetOSD",
		OSD:     osd,
	}

	setOSDRes, err := dev.CallMethod(setOSD)
	if setOSDRes != nil {
		defer setOSDRes.Body.Close()
	}

	if err != nil {
		fmt.Println("resp error!", err)
		return err
	}

	//	body, err := ioutil.ReadAll(setOSDRes.Body)
	_, err = ioutil.ReadAll(setOSDRes.Body)
	if err != nil {
		Logger.Errorf("ReadAll setOSDRes error:%s", err.Error())
		return err
	}

	//	fmt.Println(string(body)) ///////////////////////
	return nil
}

func DeleteOnvifOSD(serverIp string, port int, user string, pass string, osdToken string) error {

	//onvifAddr := serverIp + ":80"
	onvifAddr := serverIp + ":" + strconv.Itoa(port)
	dev, err := goonvif.NewDevice(onvifAddr)
	if err != nil {
		Logger.Errorf("init onvif device error:%s", err.Error())
		return err
	}
	dev.Authenticate(user, pass)

	deleteOSD := Media.DeleteOSD{
		XMLName:  "DeleteOSD",
		OSDToken: (onvif.ReferenceToken)(osdToken),
	}

	deleteOSDRes, err := dev.CallMethod(deleteOSD)
	if deleteOSDRes != nil {
		defer deleteOSDRes.Body.Close()
	}

	if err != nil {
		fmt.Println("resp error!", err)
		return err
	}

	//	body, err := ioutil.ReadAll(deleteOSDRes.Body)
	_, err = ioutil.ReadAll(deleteOSDRes.Body)
	if err != nil {
		Logger.Errorf("ReadAll deleteOSDRes error:%s", err.Error())
		return err
	}

	//	fmt.Println(string(body)) ///////////////////////
	return nil
}

//----------------------------------------------------------------------- new fun

func GetOnvifStreamUri(serverIp string, port int, user string, pass string, channel int) (error, string) {

	//onvifAddr := serverIp + ":80"
	onvifAddr := serverIp + ":" + strconv.Itoa(port)
	dev, err := goonvif.NewDevice(onvifAddr)
	if err != nil {
		Logger.Errorf("init onvif device error:%s", err.Error())
		return err, ""
	}
	dev.Authenticate(user, pass)

	err, profile := getDeviceProfile(serverIp, channel)
	if err != nil {
		Logger.Errorf("get Device Profile error:%s", err.Error())
		return err, ""
	}

	getStreamUri := Media.GetStreamUri{
		//		XMLName:      "GetStreamUri",
		ProfileToken: onvif.ReferenceToken(profile),
		StreamSetup:  onvif.StreamSetup{Stream: "RTP-Unicast", Transport: onvif.Transport{Protocol: "RTSP"}},
	}

	getStreamUriRes, err := dev.CallMethod(getStreamUri)
	if getStreamUriRes != nil {
		defer getStreamUriRes.Body.Close()
	}

	if err != nil {
		fmt.Println("resp error!", err)
		return err, ""
	}

	body, err := ioutil.ReadAll(getStreamUriRes.Body)
	if err != nil {
		Logger.Errorf("ReadAll getStreamUriRes error:%s", err.Error())
		return err, ""
	}

	//	fmt.Println(string(body)) ////////////////////

	getRes := &protos.GetStreamUriRes{}
	xml.Unmarshal(body, getRes)

	//rtsp://192.168.1.151:554/Streaming/Channels/101?transportmode=unicast&profile=Profile_1
	ret := strings.Split(string(getRes.Body.GetStreamResp.MediaUri.Uri), "://")
	if len(ret) < 2 {
		return errors.New("get stream uri format error"), ""
	}

	//需改造为rtsp://admin:hh123456@192.168.1.151:554/Streaming/Channels/101?transportmode=unicast&profile=Profile_1
	lastUri := "rtsp://" + user + ":" + pass + "@" + ret[1]

	return nil, lastUri
}

/*
Device.go中var Xlmns = map[string]string中添加：
"tse":     "http://www.onvif.org/ver10/search/wsdl"
"trp":     "http://www.onvif.org/ver10/replay/wsdl"
*/
func GetOnvifRecordingSummary(serverIp string, port int, user string, pass string) (error, string, string, int) {

	//onvifAddr := serverIp + ":80"
	onvifAddr := serverIp + ":" + strconv.Itoa(port)
	dev, err := goonvif.NewDevice(onvifAddr)
	if err != nil {
		Logger.Errorf("init onvif device error:%s", err.Error())
		return err, "", "", 0
	}
	dev.Authenticate(user, pass)

	getRecordingSummary := Search.GetRecordingSummary{}

	getRecordingSummaryRes, err := dev.CallMethod(getRecordingSummary)
	if getRecordingSummaryRes != nil {
		defer getRecordingSummaryRes.Body.Close()
	}

	if err != nil {
		fmt.Println("resp error!", err)
		return err, "", "", 0
	}

	body, err := ioutil.ReadAll(getRecordingSummaryRes.Body)
	if err != nil {
		Logger.Errorf("ReadAll getRecordingSummaryRes error:%s", err.Error())
		return err, "", "", 0
	}

	//	fmt.Println(string(body)) ////////////////////

	getRes := &protos.GetRecordingSummaryRes{}
	xml.Unmarshal(body, getRes)

	//	fmt.Println(getRes.Body.GetRecordingSummaryResp.RecordingSummary) ////////////////////

	// 2020-05-21T03:55:18Z 2020-05-22T06:19:22Z 1
	return nil, getRes.Body.GetRecordingSummaryResp.RecordingSummary.DataFrom, getRes.Body.GetRecordingSummaryResp.RecordingSummary.DataUntil, getRes.Body.GetRecordingSummaryResp.RecordingSummary.NumberRecordings
}

func FindOnvifRecordings(serverIp string, port int, user string, pass string) (error, []string) {

	searchTokens := make([]string, 0)

	//onvifAddr := serverIp + ":80"
	onvifAddr := serverIp + ":" + strconv.Itoa(port)
	dev, err := goonvif.NewDevice(onvifAddr)
	if err != nil {
		Logger.Errorf("init onvif device error:%s", err.Error())
		return err, searchTokens
	}
	dev.Authenticate(user, pass)

	findRecordings := Search.FindRecordings{
		MaxMatches:    0,
		KeepAliveTime: "PT10S",
	}

	findRecordingsRes, err := dev.CallMethod(findRecordings)
	if findRecordingsRes != nil {
		defer findRecordingsRes.Body.Close()
	}

	if err != nil {
		fmt.Println("resp error!", err)
		return err, searchTokens
	}

	body, err := ioutil.ReadAll(findRecordingsRes.Body)
	if err != nil {
		Logger.Errorf("ReadAll findRecordingsRes error:%s", err.Error())
		return err, searchTokens
	}

	//	fmt.Println(string(body)) ////////////////////

	getRes := &protos.FindRecordingsRes{}
	xml.Unmarshal(body, getRes)

	return nil, getRes.Body.FindRecordingsResp.SearchToken
}

func GetOnvifRecordingSearchResults(serverIp string, port int, user string, pass string, searchToken string) (error, string, string, string) {

	//onvifAddr := serverIp + ":80"
	onvifAddr := serverIp + ":" + strconv.Itoa(port)
	dev, err := goonvif.NewDevice(onvifAddr)
	if err != nil {
		Logger.Errorf("init onvif device error:%s", err.Error())
		return err, "", "", ""
	}
	dev.Authenticate(user, pass)

	getRecordingSearchResults := Search.GetRecordingSearchResults{
		SearchToken: searchToken,
	}

	getRecordingSearchResultsRes, err := dev.CallMethod(getRecordingSearchResults)
	if getRecordingSearchResultsRes != nil {
		defer getRecordingSearchResultsRes.Body.Close()
	}

	if err != nil {
		fmt.Println("resp error!", err)
		return err, "", "", ""
	}

	body, err := ioutil.ReadAll(getRecordingSearchResultsRes.Body)
	if err != nil {
		Logger.Errorf("ReadAll getRecordingSearchResultsRes error:%s", err.Error())
		return err, "", "", ""
	}

	getRes := &protos.GetRecordingSearchResultsRes{}
	err = xml.Unmarshal(body, getRes) /////////////////////

	//	fmt.Println(getRes) ////////////////////

	//	return nil, getRes.Body.FindRecordingsResp.SearchToken
	recordingToken := getRes.Body.GetRecordingSearchResultsResp.ResultList.RecordingInfo.RecordingToken
	earliestRecording := getRes.Body.GetRecordingSearchResultsResp.ResultList.RecordingInfo.EarliestRecording
	latestRecording := getRes.Body.GetRecordingSearchResultsResp.ResultList.RecordingInfo.LatestRecording

	return nil, recordingToken, earliestRecording, latestRecording
}

func GetOnvifReplayUri(serverIp string, port int, user string, pass string, recordingToken string) (error, string) {

	//onvifAddr := serverIp + ":80"
	onvifAddr := serverIp + ":" + strconv.Itoa(port)
	dev, err := goonvif.NewDevice(onvifAddr)
	if err != nil {
		Logger.Errorf("init onvif device error:%s", err.Error())
		return err, ""
	}
	dev.Authenticate(user, pass)

	getReplayUri := Replay.GetReplayUri{
		RecordingToken: recordingToken,
		StreamSetup:    onvif.StreamSetup{Stream: "RTP-Unicast", Transport: onvif.Transport{Protocol: "RTSP"}},
	}

	getReplayUriRes, err := dev.CallMethod(getReplayUri)
	if getReplayUriRes != nil {
		defer getReplayUriRes.Body.Close()
	}

	if err != nil {
		fmt.Println("resp error!", err)
		return err, ""
	}

	body, err := ioutil.ReadAll(getReplayUriRes.Body)
	if err != nil {
		Logger.Errorf("ReadAll getReplayUriRes error:%s", err.Error())
		return err, ""
	}

	//	fmt.Println(string(body)) ////////////////////

	getRes := &protos.GetReplayUriRes{}
	xml.Unmarshal(body, getRes)

	//rtsp://192.168.1.151:554/Streaming/Tracks/101?transportmode=unicast&replaymode=onvifreplay
	ret := strings.Split(getRes.Body.GetReplayUriResp.ReplayUri, "://")
	if len(ret) < 2 {
		return errors.New("get stream uri format error"), ""
	}

	//需改造为rtsp://admin:hh123456@192.168.1.151:554/Streaming/Tracks/101?transportmode=unicast&replaymode=onvifreplay
	//播放时还需加上&starttime=2020-05-28T09:48:24Z
	lastUri := "rtsp://" + user + ":" + pass + "@" + ret[1]

	return nil, lastUri
}

func GetDeviceGetCapabilities(serverIp string, port int) (error, []string) {

	serviceNames := make([]string, 0)

	//onvifAddr := serverIp + ":80"
	onvifAddr := serverIp + ":" + strconv.Itoa(port)
	dev, err := goonvif.NewDevice(onvifAddr)
	if err != nil {
		Logger.Errorf("init onvif device error:%s", err.Error())
		return err, serviceNames
	}

	services := dev.GetServices()

	for k, _ := range services {
		serviceNames = append(serviceNames, k)
	}

	return nil, serviceNames
}

func init() {

	myDeviceProfiles = make(map[string]*ChannelProfiles)

	//GetOnvifProfiles("192.168.1.161", 80, "admin", "yy123456") //可以获取到通道1为MediaProfile000
	//_, uri := GetOnvifSnapshotUri("192.168.1.161", 80, "admin", "yy123456", 1)
	//fmt.Println("------", uri)
	/*	_, eventPath := CreateOnvifSubscription("192.168.1.130", "admin", "admin123456") //
		for i := 0; i <= 1000; i++ {
			PullOnvifMessages("192.168.1.130", "admin", "admin123456", eventPath) //
			fmt.Println("--time", time.Now().Format(easygo.TIME_FORMAT_DB))       //
		}
	*/

	//	GetOnvifProfiles("192.168.1.130", "admin", "admin123456")
	//	GetOnvifOSDs("192.168.1.130", "admin", "admin123456", 0)
	//	CreateOnvifOSD("192.168.1.130", "admin", "admin123456", 0, "0.5", "0.5", "测试osd22222")
	//	SetOnvifOSD("192.168.1.130", "admin", "admin123456", 0, "0.5", "-0.3", "测试osd566", "OSD002")
	//	DeleteOnvifOSD("192.168.1.130", "admin", "admin123456", "OSD001")

	//	GetOnvifProfiles("192.168.1.68", "admin", "hh123456")
	//	DeleteOnvifOSD("192.168.1.68", "admin", "hh123456", "OsdToken_103")  //温湿度不能删
	//	CreateOnvifOSD("192.168.1.68", "admin", "hh123456", 0, "-0.3", "-0.5", "测试osd")
	//	GetOnvifOSDs("192.168.1.68", "admin", "hh123456", 0)
	/*	GetOnvifProfiles("192.168.1.160", "admin", "a12345678")
		GetOnvifOSDs("192.168.1.160", "admin", "a12345678", 0)
		fmt.Println("------")
		GetOnvifOSDs("192.168.1.160", "admin", "a12345678", 1)
		fmt.Println("------")
		GetOnvifOSDs("192.168.1.160", "admin", "a12345678", 2)
		fmt.Println("------")
		GetOnvifOSDs("192.168.1.160", "admin", "a12345678", 3)
		fmt.Println("------")
		GetOnvifOSDs("192.168.1.160", "admin", "a12345678", 4)
		fmt.Println("------")
		GetOnvifOSDs("192.168.1.160", "admin", "a12345678", 5)
		fmt.Println("------")
		//	SetOnvifOSD("192.168.1.68", "admin", "hh123456", 0, "0.3", "0.5", "测试osd", "OsdToken_100")
		os.Exit(1) ///////////
	*/

	//--------------------------------------------------------------------------
	/*
		//	GetOnvifDeviceCode("192.168.1.151", "admin", "hh123456")
		//	GetOnvifProfiles("192.168.1.151", "admin", "hh123456")
		//	_, uri := GetOnvifStreamUri("192.168.1.151", "admin", "hh123456", 0)
		//	fmt.Println("------", uri)

		_, services := GetDeviceGetCapabilities("192.168.1.151")
		for _, service := range services {
			fmt.Println("------service", service)
		}

		_, from, until, recordNum := GetOnvifRecordingSummary("192.168.1.151", "admin", "hh123456")
		fmt.Println("------GetOnvifRecordingSummary", from, until, recordNum)

		_, tokens := FindOnvifRecordings("192.168.1.151", "admin", "hh123456")
		for _, token := range tokens {
			fmt.Println("------token: ", token)
			_, RecordingInform, earliestRecording, latestRecording := GetOnvifRecordingSearchResults("192.168.1.151", "admin", "hh123456", token)
			fmt.Println("------RecordingInform: ", RecordingInform)
			fmt.Println("------earliestRecording: ", earliestRecording)
			fmt.Println("------latestRecording: ", latestRecording)
			_, uri := GetOnvifReplayUri("192.168.1.151", "admin", "hh123456", RecordingInform)
			fmt.Println("------ReplayUri", uri)
		}

		os.Exit(1) ///////////
	*/
}
