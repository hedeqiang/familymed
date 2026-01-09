// app.js - 小程序入口
App({
  globalData: {
    userInfo: null,
    currentFamily: null,
    token: null,
    serverUrl: ''
  },

  onLaunch(options) {
    console.log('[App] 小程序启动', options)

    // 检查更新
    this.checkUpdate()

    // 初始化应用
    this.initApp()
  },

  onShow(options) {
    console.log('[App] 小程序显示', options)
  },

  onHide() {
    console.log('[App] 小程序隐藏')
  },

  onError(msg) {
    console.error('[App] 小程序错误:', msg)
  },

  /**
   * 初始化应用
   */
  initApp() {
    try {
      // 加载环境配置
      const config = require('./config/api.js')
      this.globalData.serverUrl = config.baseURL

      // 检查登录状态
      const auth = require('./utils/auth.js')
      if (auth.isLoggedIn()) {
        const userInfo = auth.getUserInfo()
        if (userInfo) {
          this.globalData.userInfo = userInfo
          this.globalData.token = auth.getToken()
          console.log('[App] 已登录用户:', userInfo.nickname)
        }
      } else {
        console.log('[App] 未登录，等待用户登录')
      }
    } catch (err) {
      console.error('[App] 初始化失败:', err)
    }
  },

  /**
   * 检查小程序更新
   */
  checkUpdate() {
    const updateManager = wx.getUpdateManager()

    updateManager.onCheckForUpdate((res) => {
      if (res.hasUpdate) {
        console.log('[App] 发现新版本')
      }
    })

    updateManager.onUpdateReady(() => {
      wx.showModal({
        title: '更新提示',
        content: '新版本已准备好，是否重启应用？',
        success(res) {
          if (res.confirm) {
            updateManager.applyUpdate()
          }
        }
      })
    })

    updateManager.onUpdateFailed(() => {
      console.error('[App] 新版本下载失败')
    })
  },

  /**
   * 获取用户信息
   */
  getUserInfo() {
    return this.globalData.userInfo
  },

  /**
   * 设置用户信息
   */
  setUserInfo(userInfo) {
    this.globalData.userInfo = userInfo
  },

  /**
   * 获取当前家庭
   */
  getCurrentFamily() {
    return this.globalData.currentFamily
  },

  /**
   * 设置当前家庭
   */
  setCurrentFamily(family) {
    this.globalData.currentFamily = family
    wx.setStorageSync('current_family', family)
  }
})
