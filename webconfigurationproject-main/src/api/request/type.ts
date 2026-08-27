import { AxiosRequestConfig, AxiosResponse } from 'axios'

//定义每个请求的拦截器的interface
export interface MYRequestInterceptors<T = AxiosResponse> {
  //requestInterceptor?: (config: AxiosRequestConfig) => AxiosRequestConfig
  requestInterceptor?: (config: any) => any
  requestInterceptorCatch?: (error: any) => any
  responseInterceptor?: (res: T) => T
  responseInterceptorCatch?: (error: any) => any
}

//将自定义的拦截器参数与默认的axios参数混合
export interface MYRequestConfig<T = AxiosResponse> extends AxiosRequestConfig {
  interceptors?: MYRequestInterceptors<T>
  showLoading?: boolean
}
