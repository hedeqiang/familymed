// pages/medicine/list/list.js
Page({
  data: {
    searchKey: '',
    currentTab: 'all',
    medicines: [],
    hasMore: true,
    isLoading: false,
    page: 1,
  },

  onLoad(options) {
    this.loadData(true);
  },

  onPullDownRefresh() {
    this.loadData(true).then(() => {
      wx.stopPullDownRefresh();
    });
  },

  onReachBottom() {
    if (this.data.hasMore && !this.data.isLoading) {
      this.loadData(false);
    }
  },

  // Mock data loading
  loadData(refresh = false) {
    if (this.data.isLoading) return Promise.resolve();
    
    this.setData({ isLoading: true });
    
    return new Promise((resolve) => {
      setTimeout(() => {
        const newItems = this.generateMockData(this.data.currentTab, 10);
        
        this.setData({
          medicines: refresh ? newItems : [...this.data.medicines, ...newItems],
          hasMore: this.data.medicines.length < 30, // Mock limit
          isLoading: false,
          page: refresh ? 2 : this.data.page + 1
        });
        resolve();
      }, 500);
    });
  },

  generateMockData(type, count) {
    const items = [];
    const names = ['布洛芬缓释胶囊', '阿莫西林胶囊', '维生素C片', '999感冒灵', '连花清瘟胶囊', '蒙脱石散'];
    const locations = ['客厅药箱', '卧室抽屉', '厨房柜子'];
    
    for (let i = 0; i < count; i++) {
      const isExpiring = Math.random() > 0.8;
      const isExpired = Math.random() > 0.9;
      const quantity = Math.floor(Math.random() * 20);
      
      items.push({
        id: Date.now() + i,
        name: names[Math.floor(Math.random() * names.length)],
        specification: '0.3g*24粒',
        quantity: quantity,
        unit: '盒',
        location: locations[Math.floor(Math.random() * locations.length)],
        expiryDate: '2026-05-20',
        isExpiring: type === 'expiring' || isExpiring,
        isExpired: type === 'expired' || isExpired,
        image: '' // placeholder will show
      });
    }
    
    // Filter based on tab if needed (simple mock)
    if (type === 'expiring') {
        items.forEach(i => i.isExpiring = true);
    }
    if (type === 'expired') {
        items.forEach(i => i.isExpired = true);
    }
    if (type === 'low_stock') {
        items.forEach(i => i.quantity = 1);
    }

    return items;
  },

  onSearchInput(e) {
    this.setData({ searchKey: e.detail.value });
    // Debounce search in real app
  },

  clearSearch() {
    this.setData({ searchKey: '' });
  },

  switchTab(e) {
    const tab = e.currentTarget.dataset.tab;
    if (tab !== this.data.currentTab) {
      this.setData({ currentTab: tab, medicines: [] });
      this.loadData(true);
    }
  },

  goToDetail(e) {
    const id = e.currentTarget.dataset.id;
    wx.navigateTo({
      url: `/pages/medicine/detail/detail?id=${id}`,
    });
  },

  goToAdd() {
    wx.showActionSheet({
        itemList: ['扫码添加', '拍照识别', '手动输入'],
        success: (res) => {
            if (res.tapIndex === 0) {
                // Scan
            } else if (res.tapIndex === 1) {
                wx.navigateTo({ url: '/pages/medicine/recognize/recognize' });
            } else {
                wx.navigateTo({ url: '/pages/medicine/add/add' });
            }
        }
    })
  },
  
  handleScan() {
      // Scan logic
  }
});