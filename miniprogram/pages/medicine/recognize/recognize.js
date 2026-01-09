// pages/medicine/recognize/recognize.js
Page({
  data: {
  },

  onLoad() {
    this.ctx = wx.createCameraContext();
  },

  takePhoto() {
    this.ctx.takePhoto({
      quality: 'high',
      success: (res) => {
        const tempImagePath = res.tempImagePath;
        this.processImage(tempImagePath);
      }
    });
  },

  handleAlbum() {
    wx.chooseImage({
      count: 1,
      sizeType: ['original', 'compressed'],
      sourceType: ['album'],
      success: (res) => {
        const tempImagePath = res.tempFilePaths[0];
        this.processImage(tempImagePath);
      }
    });
  },

  processImage(path) {
    wx.showLoading({ title: '识别中...' });
    
    // Mock OCR / Recognition
    setTimeout(() => {
        wx.hideLoading();
        // Assume we recognized a barcode or text
        const mockBarcode = '6901234567890';
        
        wx.showToast({ title: '识别成功', icon: 'success' });
        
        setTimeout(() => {
            wx.redirectTo({
              url: `/pages/medicine/add/add?scanResult=${mockBarcode}`,
            });
        }, 1000);
    }, 1500);
  },

  handleClose() {
    wx.navigateBack();
  },

  error(e) {
    console.log(e.detail);
    wx.showToast({ title: '无法访问摄像头', icon: 'none' });
  }
});