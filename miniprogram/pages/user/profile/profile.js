// pages/user/profile/profile.js
Page({
  data: {
    avatarUrl: '',
    nickname: ''
  },

  onLoad() {
    const userInfo = wx.getStorageSync('userInfo');
    if (userInfo) {
      this.setData({
        avatarUrl: userInfo.avatar || '',
        nickname: userInfo.nickname || ''
      });
    }
  },

  onChooseAvatar(e) {
    const { avatarUrl } = e.detail;
    this.setData({ avatarUrl });
  },

  onNicknameChange(e) {
    this.setData({ nickname: e.detail.value });
  },

  handleSave() {
    const { avatarUrl, nickname } = this.data;
    if (!nickname) {
      wx.showToast({ title: '请输入昵称', icon: 'none' });
      return;
    }

    // Save to storage (Mock API)
    const userInfo = {
      id: '888888', // Mock ID
      avatar: avatarUrl,
      nickname: nickname
    };
    
    wx.setStorageSync('userInfo', userInfo);
    wx.showToast({ title: '保存成功', icon: 'success' });
    
    setTimeout(() => {
      wx.navigateBack();
    }, 1500);
  }
});
