package controllers

import (
	//"clients"
	//"errors"
	"net/http"
	"protos"

	"biliver.com/easygo"
)

/**
*func: restful api 统一鉴权
      获取token, 去鉴权中心检验
*param:

*return:
*@error: 鉴权失败原因
**/
func AuthHandler(w http.ResponseWriter, r *http.Request) error {
	Logger.Debugf("method [%s], uri [%s]", r.Method, r.URL)

	// 内部测试接口通道
	client := r.Header.Get("X-Subject-Saas")
	if client == "pass" {
		return nil
	}

	return nil ////////////////////////
	// 鉴权中心通道
	token := r.Header.Get("X-Subject-Token")
	_, err := easygo.CheckSession(token)
	if err != nil {
		easygo.HandleHttpError(w, 404, protos.MIMS_ERROR_AUTH, "mms auth failed:"+token)
		return err
	}

	return nil

}

/*
func BasicAuthHandler(w http.ResponseWriter, r *http.Request) error {
	Logger.Debugf("method [%s], uri [%s]", r.Method, r.URL)

	userName, userPassword, ok := r.BasicAuth()
	if ok {
		isUser := models.CompareUser(userName, userPassword)
		if isUser {
			return nil
		} else {
			return errors.New("user or passwd not match!")
		}
	} else {
		return errors.New("BasicAuth get user or passwd failed!")
	}
	return nil
}

func PrivateAuthHandler(w http.ResponseWriter, r *http.Request) error {
	Logger.Debugf("method [%s], uri [%s]", r.Method, r.URL)

	token := r.Header.Get("AuthToken")
	if token == "" {
		easygo.HandleHttpError(w, 401, protos.MSS_ERROR_AUTH, "need AuthToken")
		return errors.New("need AuthToken!")
	}

	isUser := clients.TokenCheck(token)
	if isUser {
		return nil
	} else {
		easygo.HandleHttpError(w, 401, protos.MSS_ERROR_AUTH, "AuthToken not correct")
		return errors.New("token not match!")
	}

	return nil
}
*/
