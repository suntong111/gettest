package clients

import (
	"encoding/json"
	"errors"
	"io/ioutil"
	"net/http"
	"protos"
	//"fmt"
	//"bytes"
	//"io"
	//"mime/multipart"
	//"os"
	//"biliver.com/easygo"
)

//------------------------------------------------------------------------------

func LiveStatCheck(liveUrl string, liveStream *protos.LiveStream) error {

	destUrl := "http://" + liveUrl + "/stat/livestat"

	resp, err := http.Get(destUrl)

	if err != nil {
		return err
	}

	defer resp.Body.Close()

	if resp.StatusCode == 200 {

		body, err := ioutil.ReadAll(resp.Body)
		if err != nil {
			return err
		}

		err = json.Unmarshal(body, liveStream)
		if err != nil {
			return err
		}
		return nil
	}

	return errors.New("response error")

}
