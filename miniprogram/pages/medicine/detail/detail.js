// pages/medicine/detail/detail.js
Page({
  data: {
    id: null,
    medicine: null,
    loading: true
  },

  onLoad(options) {
    if (options.id) {
      this.setData({ id: options.id });
      this.loadDetail(options.id);
    }
  },

  loadDetail(id) {
    // Mock data
    setTimeout(() => {
      const mockData = {
        id: id,
        name: '布洛芬缓释胶囊',
        commonName: 'Ibuprofen Sustained Release Capsules',
        image: '', // placeholder
        isPrescription: false,
        type: '西药',
        specification: '0.3g*24粒/盒',
        manufacturer: '中美天津史克制药有限公司',
        approvalNumber: '国药准字H20013062',
        usage: '口服。成人一次1粒，一日2次（早晚各一次）。',
        indications: '用于缓解轻至中度疼痛如头痛、关节痛、偏头痛、牙痛、肌肉痛、神经痛、痛经。也用于普通感冒或流行性感冒引起的发热。',
        notes: '请在饭后服用，以减少胃肠道刺激。',
        
        location: '客厅药箱',
        quantity: 18,
        unit: '粒',
        expiryDate: '2026-05-20',
        
        isExpiring: false,
        isExpired: false,
        statusText: '正常',
        daysLeft: 130
      };
      
      this.setData({
        medicine: mockData,
        loading: false
      });
    }, 500);
  },

  handleEdit() {
    wx.navigateTo({
      url: `/pages/medicine/edit/edit?id=${this.data.id}`
    });
  },

  handleUse() {
    wx.showActionSheet({
      itemList: ['服用1粒', '服用2粒', '自定义数量'],
      success: (res) => {
        // Handle logic
        wx.showToast({ title: '记录成功', icon: 'success' });
      }
    });
  },

  handleDelete() {
    wx.showModal({
      title: '确认删除',
      content: '删除后无法恢复，确定要删除这个药品吗？',
      confirmColor: '#EF4444',
      success: (res) => {
        if (res.confirm) {
          wx.showToast({ title: '已删除', icon: 'success' });
          setTimeout(() => wx.navigateBack(), 1500);
        }
      }
    });
  }
});