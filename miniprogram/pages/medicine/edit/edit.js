// pages/medicine/edit/edit.js
Page({
  data: {
    id: null,
    formData: {
      barcode: '',
      name: '',
      commonName: '',
      specification: '',
      expiryDate: '',
      quantity: 1,
      usage: '',
      notes: ''
    },
    types: ['西药', '中成药', '中药材', '保健品', '医疗器械'],
    typeIndex: null,
    locations: [
        { id: 1, name: '客厅药箱' },
        { id: 2, name: '卧室抽屉' },
        { id: 3, name: '冷藏' }
    ],
    locationIndex: null,
    units: ['盒', '瓶', '袋', '粒', '包', '支'],
    unitIndex: 0
  },

  onLoad(options) {
    if (options.id) {
        this.setData({ id: options.id });
        this.loadData(options.id);
    }
  },

  loadData(id) {
      wx.showLoading({ title: '加载中' });
      // Mock fetch
      setTimeout(() => {
          this.setData({
              formData: {
                  barcode: '6901234567890',
                  name: '布洛芬缓释胶囊',
                  commonName: 'Ibuprofen',
                  specification: '0.3g*24粒',
                  expiryDate: '2026-05-20',
                  quantity: 18,
                  usage: '口服',
                  notes: ''
              },
              typeIndex: 0,
              locationIndex: 0,
              unitIndex: 3
          });
          wx.hideLoading();
      }, 500);
  },

  handleScan() {
    wx.scanCode({
      success: (res) => {
        this.setData({
          'formData.barcode': res.result
        });
        wx.showToast({ title: '扫描成功', icon: 'success' });
      }
    });
  },

  handleDateChange(e) {
    this.setData({
      'formData.expiryDate': e.detail.value
    });
  },

  handleTypeChange(e) {
    this.setData({
      typeIndex: e.detail.value
    });
  },

  handleLocationChange(e) {
    this.setData({
      locationIndex: e.detail.value
    });
  },

  handleUnitChange(e) {
    this.setData({
      unitIndex: e.detail.value
    });
  },

  decreaseQuantity() {
    if (this.data.formData.quantity > 1) {
      this.setData({
        'formData.quantity': this.data.formData.quantity - 1
      });
    }
  },

  increaseQuantity() {
    this.setData({
      'formData.quantity': this.data.formData.quantity + 1
    });
  },
  
  handleQuantityInput(e) {
      const val = parseInt(e.detail.value);
      this.setData({
          'formData.quantity': isNaN(val) ? 1 : val
      });
  },

  handleSubmit(e) {
    const data = e.detail.value;
    const { formData, typeIndex, locationIndex, unitIndex, types, locations, units } = this.data;
    
    // Validation
    if (!data.name) {
      wx.showToast({ title: '请输入药品名称', icon: 'none' });
      return;
    }

    // Construct submit data
    const submitData = {
      id: this.data.id,
      ...formData,
      ...data,
      type: typeIndex !== null ? types[typeIndex] : '',
      locationId: locations[locationIndex].id,
      unit: units[unitIndex]
    };

    console.log('Update Data:', submitData);
    
    wx.showLoading({ title: '保存中...' });
    
    setTimeout(() => {
      wx.hideLoading();
      wx.showToast({ title: '更新成功', icon: 'success' });
      setTimeout(() => {
        wx.navigateBack();
      }, 1500);
    }, 1000);
  }
});