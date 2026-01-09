// pages/location/list/list.js
Page({
  data: {
    locations: [],
    loading: true
  },

  onLoad() {
    this.loadData();
  },

  onPullDownRefresh() {
    this.loadData().then(() => {
        wx.stopPullDownRefresh();
    });
  },

  loadData() {
    return new Promise((resolve) => {
        // Mock data
        setTimeout(() => {
          this.setData({
            locations: [
              { id: 1, name: '客厅药箱', icon: '🏠', colorClass: 'green', description: '电视柜下层抽屉', medicineCount: 12 },
              { id: 2, name: '卧室抽屉', icon: '🛏', colorClass: 'blue', description: '床头柜', medicineCount: 5 },
              { id: 3, name: '随身包', icon: '🎒', colorClass: 'orange', description: '每日携带', medicineCount: 2 },
              { id: 4, name: '冷藏', icon: '❄️', colorClass: 'purple', description: '冰箱上层', medicineCount: 1 },
            ],
            loading: false
          });
          resolve();
        }, 300);
    });
  },

  handleAdd() {
    wx.navigateTo({
      url: '/pages/location/edit/edit',
    });
  },

  handleEdit(e) {
    const id = e.currentTarget.dataset.id;
    wx.navigateTo({
      url: `/pages/location/edit/edit?id=${id}`,
    });
  }
});