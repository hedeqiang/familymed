// pages/ai/chat/chat.js
Page({
  data: {
    userInfo: {},
    messages: [
      { id: 1, role: 'ai', content: '您好！我是您的AI用药助手。我可以帮您解答药品说明书、查询药物相互作用、或提供健康建议。请问有什么可以帮您？' }
    ],
    inputValue: '',
    isTyping: false,
    toView: 'msg-0'
  },

  onLoad() {
    const userInfo = wx.getStorageSync('userInfo');
    this.setData({ userInfo });
  },

  onInput(e) {
    this.setData({ inputValue: e.detail.value });
  },

  handleSend() {
    const content = this.data.inputValue.trim();
    if (!content) return;

    // Add user message
    const userMsg = { id: Date.now(), role: 'user', content };
    const messages = [...this.data.messages, userMsg];
    
    this.setData({
      messages,
      inputValue: '',
      toView: `msg-${messages.length - 1}`,
      isTyping: true
    });

    // Mock AI reply
    setTimeout(() => {
      this.generateReply(content);
    }, 1500);
  },

  generateReply(query) {
    let reply = '抱歉，我还在学习中。';
    if (query.includes('感冒')) {
        reply = '感冒期间请多喝温水，注意休息。如果发烧超过38.5度，建议服用退烧药（如布洛芬）。请问需要为您查找家中的感冒药吗？';
    } else if (query.includes('布洛芬')) {
        reply = '布洛芬主要用于缓解轻至中度疼痛如头痛、关节痛，也用于感冒引起的发热。成人一次1粒，一日2次。饭后服用可减少胃肠刺激。';
    } else if (query.includes('冲突') || query.includes('一起吃')) {
        reply = '正在为您分析药物相互作用... \n经检查，布洛芬与您正在服用的阿司匹林可能存在相互作用，建议间隔2小时以上服用，或咨询医生。';
    }

    const aiMsg = { id: Date.now(), role: 'ai', content: reply };
    const messages = [...this.data.messages, aiMsg];
    
    this.setData({
      messages,
      isTyping: false,
      toView: `msg-${messages.length - 1}`
    });
  }
});
