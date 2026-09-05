package clients

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"mime/multipart"
	"net/http"
	"os"
	"protos"
	//"biliver.com/easygo"
)

//------------------------------------------------------------------------------

func ImsPhotoTest(imsUrl, algType, cid, threshold, filename string, detResult *protos.ImsDetectionResult) error {
	bodyBuf := &bytes.Buffer{}
	bodyWriter := multipart.NewWriter(bodyBuf)

	fileWriter, err := bodyWriter.CreateFormFile("uploadfile", filename)
	if err != nil {
		return err
	}

	pFile, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer pFile.Close()

	_, err = io.Copy(fileWriter, pFile)
	if err != nil {
		return err
	}

	if threshold == "" {
		threshold = "0.5"
	}

	bodyWriter.WriteField("algType", algType)
	bodyWriter.WriteField("threshold", threshold)

	contentType := bodyWriter.FormDataContentType()
	bodyWriter.Close()

	url := "http://" + imsUrl + "/ims/test" + "?id=" + cid
	resp, err := http.Post(url, contentType, bodyBuf)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	code := resp.StatusCode
	if code != 200 {
		body, _ := ioutil.ReadAll(resp.Body)
		return errors.New(fmt.Sprintf("code:%d, %s", code, string(body)))
	}
	body, _ := ioutil.ReadAll(resp.Body)

	err = json.Unmarshal(body, detResult)
	if err != nil {

		return err
	}

	return nil
}

//------------------------------------------------------------------------------
