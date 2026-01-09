// pages/health/index/index.js
Page({
  data: {
    members: [
      { id: 1, name: '我', avatar: '' },
      { id: 2, name: '爸爸', avatar: '' },
      { id: 3, name: '妈妈', avatar: '' }
    ],
    currentMember: 1,
    records: [
      { id: 1, type: 'bp', label: '血压', value: '128/85', unit: 'mmHg', time: '今天 08:00', icon: '❤️' },
      { id: 2, type: 'sugar', label: '血糖', value: '5.8', unit: 'mmol/L', time: '昨天 空腹', icon: '🩸' },
      { id: 3, type: 'weight', label: '体重', value: '72.5', unit: 'kg', time: '周一', icon: '⚖️' }
    ]
  },

  onLoad() {
    // Mock load
  },

  switchMember(e) {
    this.setData({ currentMember: e.currentTarget.dataset.id });
    wx.showToast({ title: '切换成功', icon: 'none' });
  },

  addRecord() {
    wx.showActionSheet({
      itemList: ['记录血压', '记录血糖', '记录体重', '记录体温'],
      success: (res) => {
        wx.showToast({ title: '功能开发中', icon: 'none' });
      }
    });
  }
});
