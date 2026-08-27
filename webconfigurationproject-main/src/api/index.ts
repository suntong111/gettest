import MYRequest from './request'
import { BASE_URL, TIME_OUT } from './request/config'

const myRequest = new MYRequest({
  baseURL: BASE_URL,
  timeout: TIME_OUT,
  //自定义拦截器
  interceptors: {
    requestInterceptor: (config) => {
      //console.log('请求成功的拦截')
      return config
    },
    requestInterceptorCatch: (err) => {
      //console.log('请求失败的拦截')
      return err
    },
    responseInterceptor: (res) => {
      //console.log('相应成功的拦截')
      return res
    },
    responseInterceptorCatch: (err) => {
      //console.log('响应失败的拦截')
      return err
    }
  }
})

export default myRequest
