// pages/location/edit/edit.js
Page({
  data: {
    isEdit: false,
    id: null,
    name: '',
    description: '',
    selectedIcon: '📦',
    icons: ['📦', '🏠', '🛏', '🎒', '❄️', '🚗', '👶', '🏢', '🧴', '🩹']
  },

  onLoad(options) {
    if (options.id) {
      this.setData({
        isEdit: true,
        id: options.id
      });
      wx.setNavigationBarTitle({ title: '编辑位置' });
      this.loadData(options.id);
    }
  },

  loadData(id) {
    // Mock data
    this.setData({
      name: '客厅药箱',
      description: '电视柜下层抽屉',
      selectedIcon: '🏠'
    });
  },

  selectIcon(e) {
    this.setData({
      selectedIcon: e.currentTarget.dataset.icon
    });
  },

  handleDelete() {
    wx.showModal({
      title: '删除位置',
      content: '删除后，该位置下的药品将变为"未分类"，确定删除吗？',
      confirmColor: '#EF4444',
      success: (res) => {
        if (res.confirm) {
          wx.showToast({ title: '已删除', icon: 'success' });
          setTimeout(() => wx.navigateBack(), 1500);
        }
      }
    });
  },

  handleSubmit(e) {
    const { name, description } = e.detail.value;
    if (!name) {
      wx.showToast({ title: '请输入位置名称', icon: 'none' });
      return;
    }
    
    // Save logic
    console.log('Save Location:', {
        id: this.data.id,
        name,
        description,
        icon: this.data.selectedIcon
    });

    wx.showToast({ title: '保存成功', icon: 'success' });
    setTimeout(() => wx.navigateBack(), 1500);
  }
});