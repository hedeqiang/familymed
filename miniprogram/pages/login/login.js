// pages/login/login.js
const auth = require('../../utils/auth.js')

Page({
  data: {
    isLoading: false
  },

  onLoad() {
    // 检查是否已登录
    if (auth.isLoggedIn()) {
      this.redirectToHome()
    }
  },

  /**
   * 微信登录
   */
  async handleLogin() {
    if (this.data.isLoading) return

    this.setData({ isLoading: true })

    try {
      await auth.wxLogin()

      // 登录成功,跳转首页
      wx.showToast({
        title: '登录成功',
        icon: 'success',
        duration: 1500
      })

      setTimeout(() => {
        this.redirectToHome()
      }, 1500)
    } catch (err) {
      console.error('[Login] 登录失败:', err)
      this.setData({ isLoading: false })
    }
  },

  /**
   * 跳转首页
   */
  redirectToHome() {
    wx.switchTab({
      url: '/pages/index/index'
    })
  }
})
