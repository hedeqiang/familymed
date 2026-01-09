// utils/request.js - HTTP 请求封装
const config = require('../config/api.js')

/**
 * HTTP 请求管理器
 */
class RequestManager {
  constructor() {
    this.baseURL = config.baseURL
    this.timeout = config.timeout || 10000
  }

  /**
   * 通用请求方法
   */
  async request(options) {
    const auth = require('./auth.js')
    const {
      url,
      method = 'GET',
      data = {},
      header = {},
      showLoading = false,
      loadingText = '加载中...'
    } = options

    // 显示 loading
    if (showLoading) {
      wx.showLoading({
        title: loadingText,
        mask: true
      })
    }

    try {
      // 构建完整 URL
      const fullURL = url.startsWith('http') ? url : this.baseURL + url

      // 构建请求头
      const requestHeader = {
        'Content-Type': 'application/json',
        ...header
      }

      // 添加 Token
      const token = auth.getToken()
      if (token) {
        requestHeader['Authorization'] = `Bearer ${token}`
      }

      // 发起请求
      const res = await new Promise((resolve, reject) => {
        wx.request({
          url: fullURL,
          method,
          data,
          header: requestHeader,
          timeout: this.timeout,
          success: resolve,
          fail: reject
        })
      })

      // 隐藏 loading
      if (showLoading) {
        wx.hideLoading()
      }

      // 处理响应
      return this.handleResponse(res)
    } catch (error) {
      // 隐藏 loading
      if (showLoading) {
        wx.hideLoading()
      }

      // 处理错误
      return this.handleError(error)
    }
  }

  /**
   * 处理响应
   */
  handleResponse(res) {
    const auth = require('./auth.js')
    const { statusCode, data } = res

    // HTTP 状态码错误
    if (statusCode === 401) {
      wx.showToast({
        title: '登录已过期',
        icon: 'none'
      })
      auth.logout()
      return Promise.reject(new Error('未登录'))
    }

    if (statusCode !== 200) {
      wx.showToast({
        title: '网络错误',
        icon: 'none'
      })
      return Promise.reject(new Error(`HTTP ${statusCode}`))
    }

    // 业务错误码
    if (data.code !== 0) {
      // 特殊错误码处理
      if (data.code === 2004) {
        // Token 过期
        wx.showToast({
          title: 'Token已过期',
          icon: 'none'
        })
        auth.logout()
        return Promise.reject(new Error('Token已过期'))
      }

      // 通用错误提示
      wx.showToast({
        title: data.message || '请求失败',
        icon: 'none'
      })
      return Promise.reject(new Error(data.message))
    }

    // 返回成功数据
    return Promise.resolve(data)
  }

  /**
   * 处理错误
   */
  handleError(error) {
    console.error('[Request] 请求失败:', error)

    let message = '网络异常，请稍后重试'

    if (error.errMsg) {
      if (error.errMsg.includes('timeout')) {
        message = '请求超时，请检查网络'
      } else if (error.errMsg.includes('fail')) {
        message = '网络连接失败'
      }
    }

    wx.showToast({
      title: message,
      icon: 'none'
    })

    return Promise.reject(error)
  }

  /**
   * GET 请求
   */
  get(url, data, options = {}) {
    return this.request({
      url,
      method: 'GET',
      data,
      ...options
    })
  }

  /**
   * POST 请求
   */
  post(url, data, options = {}) {
    return this.request({
      url,
      method: 'POST',
      data,
      ...options
    })
  }

  /**
   * PUT 请求
   */
  put(url, data, options = {}) {
    return this.request({
      url,
      method: 'PUT',
      data,
      ...options
    })
  }

  /**
   * DELETE 请求
   */
  delete(url, data, options = {}) {
    return this.request({
      url,
      method: 'DELETE',
      data,
      ...options
    })
  }

  /**
   * 上传文件
   */
  async upload(url, filePath, options = {}) {
    const auth = require('./auth.js')
    const {
      name = 'file',
      formData = {},
      showLoading = true
    } = options

    if (showLoading) {
      wx.showLoading({
        title: '上传中...',
        mask: true
      })
    }

    try {
      const token = auth.getToken()

      const res = await new Promise((resolve, reject) => {
        wx.uploadFile({
          url: this.baseURL + url,
          filePath,
          name,
          formData,
          header: {
            'Authorization': token ? `Bearer ${token}` : ''
          },
          success: resolve,
          fail: reject
        })
      })

      if (showLoading) {
        wx.hideLoading()
      }

      // 解析响应
      const data = JSON.parse(res.data)

      if (data.code !== 0) {
        wx.showToast({
          title: data.message || '上传失败',
          icon: 'none'
        })
        return Promise.reject(new Error(data.message))
      }

      return Promise.resolve(data)
    } catch (error) {
      if (showLoading) {
        wx.hideLoading()
      }
      console.error('[Request] 上传失败:', error)
      wx.showToast({
        title: '上传失败',
        icon: 'none'
      })
      return Promise.reject(error)
    }
  }
}

module.exports = new RequestManager()
