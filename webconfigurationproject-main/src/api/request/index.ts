import axios from 'axios'
import type { AxiosInstance } from 'axios'
import router from '@/router'
import type { MYRequestInterceptors, MYRequestConfig } from './type'
import { ElMessage } from 'element-plus'
import { LoadingInstance } from 'element-plus/lib/components/loading/src/loading'
import localCache from '@/utils/cache'
import translate from '@/utils/translate'

class MYRequest {
  instance: AxiosInstance
  interceptors?: MYRequestInterceptors
  loading?: LoadingInstance
  constructor(config: MYRequestConfig) {
    this.instance = axios.create(config)
    this.interceptors = config.interceptors

    //每个实例对应的拦截器
    this.instance.interceptors.request.use(
      this.interceptors?.requestInterceptor,
      this.interceptors?.requestInterceptorCatch
    )
    this.instance.interceptors.response.use(
      this.interceptors?.responseInterceptor,
      this.interceptors?.responseInterceptorCatch
    )

    //所有实例都有的拦截器
    this.instance.interceptors.request.use(
      (res) => {
        const token = localCache.getCache('token')
        if (token && res.headers) {
          res.headers.token = token
        }
        return res
      },
      (err) => {
        return err
      }
    )
    this.instance.interceptors.response.use(
      (res: any) => {
        if (res.status && res.status === 200) {
          //只返回需要的数据
          return res.data
        } else if (res?.response?.status === 418) {
          //token失效
          ElMessage.warning('登录状态失效，请重新登录')
          localCache.clearCache()
          router.replace('/login')
          return Promise.reject(res)
        } else {
          //其他错误
          const msg = res?.response?.data?.msg ?? '网络请求失败'
          if (!msg.includes('Open file failed')) {
            //如果是组态文件获取失败，不弹出错误提示，在接口调用处处理
            ElMessage.error(msg)
          }
          return Promise.reject(res)
        }
      },
      (err) => {
        console.log('err', err)
        return err
      }
    )
  }
  request<T>(config: MYRequestConfig<T>): Promise<T> {
    return new Promise((resolve, reject) => {
      //每个请求对应的request拦截器
      if (config.interceptors?.requestInterceptor) {
        config = config.interceptors.requestInterceptor(config)
      }
      this.instance
        .request<any, T>(config)
        .then((res) => {
          //每个请求对应的response拦截器
          if (config.interceptors?.responseInterceptor) {
            res = config.interceptors.responseInterceptor(res)
          }
          resolve(res)
        })
        .catch((err) => {
          reject(err)
          return err
        })
    })
  }

  get<T>(config: MYRequestConfig<T>): Promise<T> {
    return this.request<T>({ ...config, method: 'GET' })
  }

  post<T>(config: MYRequestConfig<T>): Promise<T> {
    return this.request<T>({ ...config, method: 'POST' })
  }

  put<T>(config: MYRequestConfig<T>): Promise<T> {
    return this.request<T>({ ...config, method: 'PUT' })
  }

  delete<T>(config: MYRequestConfig<T>): Promise<T> {
    return this.request<T>({ ...config, method: 'DELETE' })
  }
}

export default MYRequest
