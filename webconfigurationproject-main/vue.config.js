const { defineConfig } = require('@vue/cli-service')
module.exports = defineConfig({
  transpileDependencies: true,
  chainWebpack: (config) => {
    config.plugin('html').tap((args) => {
      args[0].title = 'Web组态式AI智能监控系统'
      return args
    })
    config.optimization.minimizer('terser').tap((args) => {
      args[0].terserOptions = {
        compress: {
          warnings: false,
          drop_console: true,
          drop_debugger: true,
          pure_funcs: ['console.log']
        }
      }
      return args
    })
  },
  devServer: {
    proxy: {
      '/webMims': {
        target: 'http://127.0.0.1:8092',
        changeOrigin: true,
        secure: false // 如果是https接口，需要配置这个参数
      },
      '/vdm': {
        // target: 'https://192.168.1.186:28087',
        target: 'http://127.0.0.1:16662',
        changeOrigin: true,
        secure: false // 如果是https接口，需要配置这个参数
      }
    },
    client: {
      overlay: {
        //打开编译错误的全屏遮罩层(默认即为打开状态)
        errors: true,
        //关闭编译警告的全屏遮罩层
        warnings: false,
        //关闭运行错误的全屏遮罩层(例如 network error)
        runtimeErrors: false
      }
    }
  },
  productionSourceMap: process.env.NODE_ENV === 'development'
})
