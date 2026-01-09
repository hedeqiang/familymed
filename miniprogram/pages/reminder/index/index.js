// pages/reminder/index/index.js
Page({
  data: {
    calendar: [],
    reminders: [],
    completedCount: 0,
    totalCount: 0,
    percentage: 0
  },

  onLoad() {
    this.initCalendar();
    this.loadReminders();
  },

  onShow() {
    // Refresh data if coming back from Add page
    this.loadReminders();
  },

  initCalendar() {
    const days = ['日', '一', '二', '三', '四', '五', '六'];
    const today = new Date();
    const calendar = [];
    
    // Generate previous 2 days, today, and next 4 days
    for (let i = -2; i <= 4; i++) {
      const date = new Date(today);
      date.setDate(today.getDate() + i);
      calendar.push({
        week: days[date.getDay()],
        day: date.getDate(),
        isToday: i === 0,
        date: date
      });
    }
    
    this.setData({ calendar });
  },

  loadReminders() {
    // Mock data
    const reminders = [
      { id: 1, time: '08:00', medicineName: '氨氯地平片', userName: '爸爸', dosage: '1片', condition: '饭后', status: 'done' },
      { id: 2, time: '08:00', medicineName: '二甲双胍片', userName: '爸爸', dosage: '1片', condition: '饭后', status: 'done' },
      { id: 3, time: '12:00', medicineName: '维生素C片', userName: '我', dosage: '1片', condition: '午餐后', status: 'pending' },
      { id: 4, time: '20:00', medicineName: '二甲双胍片', userName: '爸爸', dosage: '1片', condition: '饭后', status: 'pending' }
    ];

    this.calculateStats(reminders);
    this.setData({ reminders });
  },

  calculateStats(reminders) {
    const total = reminders.length;
    const completed = reminders.filter(r => r.status === 'done').length;
    const percentage = total === 0 ? 0 : Math.round((completed / total) * 100);
    
    this.setData({
      totalCount: total,
      completedCount: completed,
      percentage
    });
  },

  toggleStatus(e) {
    const id = e.currentTarget.dataset.id;
    const reminders = this.data.reminders.map(r => {
      if (r.id === id) {
        const newStatus = r.status === 'done' ? 'pending' : 'done';
        wx.showToast({
          title: newStatus === 'done' ? '已服用' : '已取消',
          icon: newStatus === 'done' ? 'success' : 'none'
        });
        return { ...r, status: newStatus };
      }
      return r;
    });

    this.calculateStats(reminders);
    this.setData({ reminders });
  },

  goToAdd() {
    wx.navigateTo({
      url: '/pages/reminder/add/add'
    });
  }
});
