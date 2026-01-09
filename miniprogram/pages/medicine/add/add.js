// pages/medicine/add/add.js
Page({
  data: {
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
      if (options.scanResult) {
          // Handle scan result from previous page if any
          this.setData({
              'formData.barcode': options.scanResult
          });
          this.searchByBarcode(options.scanResult);
      }
  },

  handleScan() {
    wx.scanCode({
      success: (res) => {
        this.setData({
          'formData.barcode': res.result
        });
        wx.showToast({ title: '扫描成功', icon: 'success' });
        this.searchByBarcode(res.result);
      }
    });
  },

  searchByBarcode(barcode) {
      wx.showLoading({ title: '查询药品信息...' });
      // Mock fetch
      setTimeout(() => {
          wx.hideLoading();
          // Mock result for demo
          if (barcode) {
             this.setData({
                 'formData.name': '布洛芬缓释胶囊',
                 'formData.commonName': 'Ibuprofen',
                 'formData.specification': '0.3g*24粒',
                 typeIndex: 0, // 西药
                 unitIndex: 0 // 盒
             });
             wx.showToast({ title: '已自动填写信息', icon: 'none' });
          }
      }, 1000);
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
    if (!formData.expiryDate) {
      wx.showToast({ title: '请选择有效期', icon: 'none' });
      return;
    }
    if (locationIndex === null) {
      wx.showToast({ title: '请选择存放位置', icon: 'none' });
      return;
    }

    // Construct submit data
    const submitData = {
      ...formData,
      ...data, // Form inputs
      type: typeIndex !== null ? types[typeIndex] : '',
      locationId: locations[locationIndex].id,
      unit: units[unitIndex]
    };

    console.log('Submit Data:', submitData);
    
    wx.showLoading({ title: '保存中...' });
    
    setTimeout(() => {
      wx.hideLoading();
      wx.showToast({ title: '添加成功', icon: 'success' });
      setTimeout(() => {
        wx.navigateBack();
      }, 1500);
    }, 1000);
  }
});