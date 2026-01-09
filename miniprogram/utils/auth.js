// utils/auth.js - 认证工具
const TOKEN_KEY = 'familymed_token'
const USER_INFO_KEY = 'familymed_userinfo'

/**
 * Token 管理
 */
class AuthManager {
  /**
   * 获取 Token
   */
  getToken() {
    return wx.getStorageSync(TOKEN_KEY)
  }

  /**
   * 设置 Token
   */
  setToken(token) {
    wx.setStorageSync(TOKEN_KEY, token)
  }

  /**
   * 清除 Token
   */
  clearToken() {
    wx.removeStorageSync(TOKEN_KEY)
  }

  /**
   * 检查是否已登录
   */
  isLoggedIn() {
    return !!this.getToken()
  }

  /**
   * 获取用户信息
   */
  getUserInfo() {
    return wx.getStorageSync(USER_INFO_KEY)
  }

  /**
   * 设置用户信息
   */
  setUserInfo(userInfo) {
    wx.setStorageSync(USER_INFO_KEY, userInfo)
  }

  /**
   * 清除用户信息
   */
  clearUserInfo() {
    wx.removeStorageSync(USER_INFO_KEY)
  }

  /**
   * 微信登录
   */
  async wxLogin() {
    try {
      // 1. 调用 wx.login 获取 code
      const loginRes = await new Promise((resolve, reject) => {
        wx.login({
          success: resolve,
          fail: reject
        })
      })

      if (!loginRes.code) {
        throw new Error('获取登录凭证失败')
      }

      console.log('[Auth] 获取到 code:', loginRes.code)

      // 2. 调用后端登录接口
      const request = require('./request.js')
      const res = await request.post('/auth/login', {
        code: loginRes.code
      })

      // 3. 保存 Token 和用户信息
      this.setToken(res.data.token)
      this.setUserInfo(res.data.user_info)

      // 4. 更新全局数据
      const app = getApp()
      app.globalData.token = res.data.token
      app.globalData.userInfo = res.data.user_info

      console.log('[Auth] 登录成功:', res.data.user_info)

      return res.data
    } catch (error) {
      console.error('[Auth] 登录失败:', error)
      wx.showToast({
        title: '登录失败',
        icon: 'none'
      })
      throw error
    }
  }

  /**
   * 登出
   */
  logout() {
    this.clearToken()
    this.clearUserInfo()

    // 清空全局数据
    const app = getApp()
    app.globalData.token = null
    app.globalData.userInfo = null

    // 跳转到登录页
    wx.reLaunch({
      url: '/pages/login/login'
    })
  }

  /**
   * 检查登录状态
   */
  async checkAuth() {
    if (!this.isLoggedIn()) {
      wx.reLaunch({
        url: '/pages/login/login'
      })
      return false
    }
    return true
  }
}

module.exports = new AuthManager()
