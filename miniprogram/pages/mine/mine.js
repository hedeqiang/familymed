// pages/mine/mine.js
Page({
  data: {
    userInfo: {},
    stats: {
      medicineCount: 0,
      expiringCount: 0,
      familyCount: 0
    },
    isDarkMode: false
  },

  onLoad() {
    this.checkLoginStatus();
    // In real app, load settings
  },

  onShow() {
    if (this.data.userInfo.id) {
      this.loadStats();
    }
  },

  checkLoginStatus() {
    // Mock login check
    const userInfo = wx.getStorageSync('userInfo');
    if (userInfo) {
      this.setData({ userInfo });
      this.loadStats();
    } else {
        // Mock default user for preview if not logged in
        this.setData({
            userInfo: {
                id: '888888',
                nickname: '我的药箱',
                avatar: ''
            }
        });
        this.loadStats();
    }
  },

  loadStats() {
    // Mock API call
    setTimeout(() => {
      this.setData({
        stats: {
          medicineCount: 42,
          expiringCount: 3,
          familyCount: 2
        }
      });
    }, 200);
  },

  handleEditProfile() {
    if (!this.data.userInfo.id) {
      wx.navigateTo({ url: '/pages/login/login' });
      return;
    }
    // Navigate to profile edit
    wx.navigateTo({ url: '/pages/user/profile/profile' });
  },

  navigateTo(e) {
    const url = e.currentTarget.dataset.url;
    wx.navigateTo({
      url: url,
      fail: () => {
          wx.showToast({ title: '功能开发中', icon: 'none' });
      }
    });
  },

  toggleDarkMode(e) {
    this.setData({ isDarkMode: e.detail.value });
    wx.showToast({ title: e.detail.value ? '已开启深色模式' : '已关闭深色模式', icon: 'none' });
  },

  handleLogout() {
    wx.showModal({
      title: '提示',
      content: '确定要退出登录吗？',
      success: (res) => {
        if (res.confirm) {
          this.setData({ userInfo: {}, stats: {} });
          wx.removeStorageSync('userInfo');
          wx.reLaunch({ url: '/pages/login/login' });
        }
      }
    });
  }
});