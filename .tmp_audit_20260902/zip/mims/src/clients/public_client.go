package clients

import (
	//	"bytes"

	//	"errors"
	"fmt"

	//	"io"
	"io/ioutil"
	//	"mime/multipart"
	"net/http"
	"os"
	"os/exec"
	"strings"

	"biliver.com/easygo"
)

var (
	Logger   = easygo.Logger
	Configer = easygo.EConfig
)

//func UrlFileDownload(url string, filePath string, userName string, passwd string) error {
func UrlFileDownload(url string, filePath string) error {

	req, err := http.NewRequest("GET", url, nil)
	//	req.SetBasicAuth(userName, passwd)

	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")

	cli := &http.Client{}
	resp, err := cli.Do(req)

	if err != nil {
		return err
	}

	defer resp.Body.Close()
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	err = ioutil.WriteFile(filePath, body, 0666)

	return nil
}

func StartProcess2File(command string, filePath string) error {

	//	t1 := time.Now().UnixNano() //
	args := strings.Split(command, " ")
	cmd := exec.Command(args[0], args[1:]...)

	// 重定向标准输出到文件
	stdout, err := os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer stdout.Close()
	cmd.Stdout = stdout
	// 执行命令
	err = cmd.Run()
	//	err = cmd.Start()
	if err != nil {
		return err
	}
	//	t2 := time.Now().UnixNano()
	//	fmt.Println(t2 - t1)

	//	cmd.Wait()

	return nil
}

func UrlFileDownloadWithCmd(url string, filePath string, userName string, passwd string) error {

	//	cmdStr := fmt.Sprintf("curl --digest -u %s:%s -X GET \"%s\" > %s", userName, passwd, url, filePath)
	cmdStr := fmt.Sprintf("curl --digest -u %s:%s %s", userName, passwd, url)
	//	fmt.Println("cmd:", cmdStr)
	return StartProcess2File(cmdStr, filePath)

}
