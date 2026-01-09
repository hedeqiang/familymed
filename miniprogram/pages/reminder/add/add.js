// pages/reminder/add/add.js
Page({
  data: {
    medicineName: '',
    users: [
      { id: 1, name: '我' },
      { id: 2, name: '爸爸' },
      { id: 3, name: '妈妈' }
    ],
    userIndex: 0,
    frequencies: ['每天', '每周', '每月', '自定义'],
    freqIndex: 0,
    times: ['08:00', '20:00'],
    units: ['片', '粒', '包', 'ml', '滴'],
    unitIndex: 0,
    conditions: ['饭后', '饭前', '空腹', '随餐'],
    condition: '饭后',
    
    // Internal
    editingTimeIndex: -1,
    tempTime: '08:00'
  },

  selectMedicine() {
    // Navigate to medicine list to pick one
    wx.showActionSheet({
        itemList: ['氨氯地平片', '二甲双胍片', '布洛芬缓释胶囊'],
        success: (res) => {
            const meds = ['氨氯地平片', '二甲双胍片', '布洛芬缓释胶囊'];
            this.setData({ medicineName: meds[res.tapIndex] });
        }
    });
  },

  handleUserChange(e) {
    this.setData({ userIndex: e.detail.value });
  },

  handleFreqChange(e) {
    this.setData({ freqIndex: e.detail.value });
  },

  handleUnitChange(e) {
    this.setData({ unitIndex: e.detail.value });
  },

  selectCondition(e) {
    this.setData({ condition: e.currentTarget.dataset.value });
  },

  addTime() {
    this.setData({ 
        tempTime: '08:00',
        editingTimeIndex: -1 
    });
    // Programmatically open picker is hard in pure JS without wxml binding trick
    // For now we just simulate adding a default time or use a bound picker
    const newTimes = [...this.data.times, '12:00'];
    this.setData({ times: newTimes });
    wx.showToast({ title: '已添加，点击可修改', icon: 'none' });
  },

  editTime(e) {
    const index = e.currentTarget.dataset.index;
    this.setData({ 
        editingTimeIndex: index,
        tempTime: this.data.times[index]
    });
    // In real scenario, trigger picker. 
    // Here we show action sheet for demo
    wx.showActionSheet({
        itemList: ['08:00', '12:00', '18:00', '20:00', '删除'],
        success: (res) => {
            if (res.tapIndex === 4) {
                this.removeTime({ currentTarget: { dataset: { index } } });
            } else {
                const choices = ['08:00', '12:00', '18:00', '20:00'];
                const newTimes = this.data.times;
                newTimes[index] = choices[res.tapIndex];
                this.setData({ times: newTimes });
            }
        }
    })
  },

  removeTime(e) {
    const index = e.currentTarget.dataset.index;
    const newTimes = this.data.times.filter((_, i) => i !== index);
    this.setData({ times: newTimes });
  },

  handleSubmit(e) {
    const { medicineName, userIndex } = this.data;
    if (!medicineName) {
      wx.showToast({ title: '请选择药品', icon: 'none' });
      return;
    }
    if (this.data.times.length === 0) {
      wx.showToast({ title: '请至少添加一个时间', icon: 'none' });
      return;
    }

    wx.showLoading({ title: '保存中' });
    setTimeout(() => {
      wx.hideLoading();
      wx.showToast({ title: '创建成功', icon: 'success' });
      setTimeout(() => wx.navigateBack(), 1500);
    }, 1000);
  }
});
