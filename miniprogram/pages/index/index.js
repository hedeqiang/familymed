// pages/index/index.js
const auth = require('../../utils/auth.js')
const medicineApi = require('../../api/medicine.js')

Page({
  data: {
    userInfo: null,
    currentFamily: null,
    expiringMedicines: [],
    recentMedicines: [],
    stats: {
      total: 0,
      expiring: 0,
      expired: 0
    },
    isLoading: true
  },

  onLoad() {
    this.checkAuth()
  },

  onShow() {
    // 每次显示页面时刷新数据
    if (this.data.userInfo) {
      this.loadData()
    }
  },

  /**
   * 检查登录状态
   */
  async checkAuth() {
    const isLoggedIn = await auth.checkAuth()
    if (!isLoggedIn) return

    const userInfo = auth.getUserInfo()
    const app = getApp()
    const currentFamily = app.getCurrentFamily()

    this.setData({
      userInfo,
      currentFamily
    })

    this.loadData()
  },

  /**
   * 加载数据
   */
  async loadData() {
    this.setData({ isLoading: true })

    try {
      // TODO: 获取默认家庭ID (M2实现)
      const familyId = 1

      // Mock Data for now to ensure display
      this.setData({
        expiringMedicines: [
            {id: 1, name: '阿莫西林胶囊', spec: '0.25g*24粒', quantity: 1, unit: '盒', days_to_expire: 5},
            {id: 2, name: '板蓝根颗粒', spec: '10g*20袋', quantity: 2, unit: '袋', days_to_expire: 12}
        ],
        recentMedicines: [
            {id: 3, name: '布洛芬缓释胶囊', spec: '0.3g*24粒', location_name: '客厅药箱'},
            {id: 4, name: '维生素C泡腾片', spec: '1g*20片', location_name: '书房抽屉'}
        ],
        stats: {
          total: 42,
          expiring: 2,
          expired: 0 
        }
      })
    } catch (err) {
      console.error('[Index] 加载数据失败:', err)
    } finally {
      this.setData({ isLoading: false })
    }
  },

  /**
   * 下拉刷新
   */
  onPullDownRefresh() {
    this.loadData().then(() => {
      wx.stopPullDownRefresh()
    })
  },

  /**
   * 跳转到扫码添加
   */
  handleScanAdd() {
    wx.scanCode({
      success: (res) => {
        if (res.result) {
          wx.navigateTo({
            url: `/pages/medicine/add/add?scanResult=${res.result}`
          })
        }
      }
    })
  },

  /**
   * 跳转到拍照识别
   */
  handleCameraAdd() {
    wx.navigateTo({
      url: '/pages/medicine/recognize/recognize'
    })
  },

  /**
   * 跳转到搜索
   */
  handleSearch() {
    wx.navigateTo({
      url: '/pages/medicine/list/list?showSearch=1'
    })
  },

  /**
   * 跳转到AI助手
   */
  handleAIChat() {
    wx.navigateTo({
      url: '/pages/ai/chat/chat'
    })
  },

  /**
   * 查看药品详情
   */
  handleMedicineDetail(e) {
    const { id } = e.currentTarget.dataset
    const familyId = 1 // TODO: 从全局获取

    wx.navigateTo({
      url: `/pages/medicine/detail/detail?familyId=${familyId}&medicineId=${id}`
    })
  },

  /**
   * 查看所有即将过期
   */
  handleViewExpiring() {
    wx.navigateTo({
      url: '/pages/medicine/list/list?status=2'
    })
  }
})