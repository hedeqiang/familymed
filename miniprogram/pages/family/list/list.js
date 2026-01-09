// pages/family/list/list.js
Page({
  data: {
    currentFamily: {
      id: 'FAM8882',
      name: '温馨小家'
    },
    medicineCount: 42,
    members: [
      { id: 1, nickname: '我', avatar: '', role: 'owner', relation: '本人' },
      { id: 2, nickname: '妈妈', avatar: '', role: 'admin', relation: '母亲' },
      { id: 3, nickname: '爸爸', avatar: '', role: 'member', relation: '父亲' }
    ],
    isOwner: true
  },

  onLoad() {
    // Mock load data
  },

  handleInvite() {
    wx.showActionSheet({
      itemList: ['分享微信好友', '生成邀请码'],
      success: (res) => {
        wx.showToast({ title: '邀请已发送', icon: 'success' });
      }
    });
  },

  handleMemberAction(e) {
    if (!this.data.isOwner) return;
    
    wx.showActionSheet({
      itemList: ['设置管理员', '修改备注', '移出家庭'],
      itemColor: '#333333',
      success: (res) => {
        if (res.tapIndex === 2) {
           // Remove
           wx.showModal({
             title: '提示',
             content: '确定要移出该成员吗？',
             confirmColor: '#EF4444',
             success: (r) => {
               if(r.confirm) {
                 wx.showToast({ title: '已移出', icon: 'success' });
               }
             }
           })
        }
      }
    });
  },

  handleCreateFamily() {
    wx.showModal({
      title: '创建家庭',
      editable: true,
      placeholderText: '请输入家庭名称',
      success: (res) => {
        if (res.confirm && res.content) {
          wx.showToast({ title: '创建成功', icon: 'success' });
        }
      }
    });
  },

  handleSwitchFamily() {
    wx.showActionSheet({
      itemList: ['温馨小家', '老家药箱'],
      success: (res) => {
        wx.showToast({ title: '切换成功', icon: 'success' });
      }
    });
  }
});
