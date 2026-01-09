// pages/settings/reminder/reminder.js
Page({
  data: {
    settings: {
      enableExpiry: true,
      enableIntake: false,
      enableWechat: true
    },
    daysRange: [
      { value: 7, label: '提前7天' },
      { value: 15, label: '提前15天' },
      { value: 30, label: '提前30天' },
      { value: 60, label: '提前60天' }
    ],
    daysIndex: 2
  },

  toggleExpiry(e) {
    this.setData({ 'settings.enableExpiry': e.detail.value });
  },

  toggleIntake(e) {
    this.setData({ 'settings.enableIntake': e.detail.value });
  },

  toggleWechat(e) {
    if (e.detail.value) {
      // Request subscription message permission
      wx.requestSubscribeMessage({
        tmplIds: [''], // Mock template ID
        complete: () => {
             this.setData({ 'settings.enableWechat': e.detail.value });
        }
      });
    } else {
      this.setData({ 'settings.enableWechat': false });
    }
  },

  handleDaysChange(e) {
    this.setData({ daysIndex: e.detail.value });
  }
});
