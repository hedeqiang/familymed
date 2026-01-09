# 家庭药箱管家 - 微信小程序

## 项目简介

家庭药箱管家是一款基于微信小程序的智能药品管理应用,通过 AI 技术帮助家庭科学、安全、便捷地管理家庭用药。

## 技术栈

- **框架**: 微信小程序原生开发
- **语言**: WXML + WXSS + JavaScript
- **后端**: Go + Gin (已完成)
- **数据库**: MySQL 8.0 + Redis 7.0

## 项目结构

```
miniprogram/
├── pages/              # 页面
│   ├── index/         # 首页 ✅
│   ├── login/         # 登录页 ✅
│   ├── medicine/      # 药品模块
│   │   ├── list/     # 药品列表
│   │   ├── add/      # 添加药品
│   │   ├── detail/   # 药品详情
│   │   ├── recognize/# 拍照识别
│   │   └── edit/     # 编辑药品
│   ├── location/      # 位置管理
│   │   ├── list/     # 位置列表
│   │   └── edit/     # 编辑位置
│   └── mine/          # 我的
├── components/        # 组件
├── utils/             # 工具函数 ✅
│   ├── request.js    # HTTP 请求封装
│   └── auth.js       # 认证工具
├── api/               # API 接口 ✅
│   ├── auth.js
│   ├── medicine.js
│   └── location.js
├── config/            # 配置 ✅
│   └── api.js
└── styles/            # 全局样式 ✅
    ├── theme.wxss
    └── common.wxss
```

## 已完成功能

### ✅ 基础设施
- [x] 项目结构搭建
- [x] 全局配置 (app.json, app.js, app.wxss)
- [x] 主题样式系统
- [x] HTTP 请求封装
- [x] 认证工具

### ✅ 核心页面
- [x] 登录页面 - 现代化紫色渐变设计
- [x] 首页 - 卡片式布局,统计概览

### ✅ API 接口
- [x] 认证 API
- [x] 药品 API (识别、搜索、CRUD)
- [x] 位置 API

## 开发指南

### 环境要求

- 微信开发者工具 v1.06+
- Node.js 16+ (用于 npm 包管理)

### 快速开始

1. **使用微信开发者工具打开项目**
   ```
   打开微信开发者工具 → 导入项目 → 选择 miniprogram 目录
   ```

2. **配置后端 API**
   ```javascript
   // config/api.js
   const API_CONFIG = {
     dev: {
       baseURL: 'http://localhost:8080/api/v1',  // 修改为你的后端地址
       timeout: 10000
     }
   }
   ```

3. **启动后端服务**
   ```bash
   # 在项目根目录
   go run cmd/api/main.go
   ```

4. **编译运行小程序**
   - 点击微信开发者工具的"编译"按钮
   - 选择"真机调试"或"预览"

### 设计特点

#### 颜色方案
- 主色调: `#2E7D32` (健康绿)
- 辅助色: `#1976D2` (专业蓝)
- 警示色: `#FF9800` (橙色 - 即将过期), `#F44336` (红色 - 已过期)

#### 登录页面
- 紫色渐变背景 (#667eea → #764ba2)
- 浮动圆形装饰动画
- 玻璃态卡片设计
- 平滑过渡动画

#### 首页
- 绿色渐变顶部区域
- 三色渐变快捷卡片
- 统计数据可视化
- 药品列表卡片式布局

### API 对接示例

```javascript
// 获取药品列表
const medicineApi = require('../../api/medicine.js')

medicineApi.getMedicineList(familyId, {
  page: 1,
  pageSize: 20,
  status: 2,  // 即将过期
  keyword: '布洛芬'
}).then(res => {
  console.log('药品列表:', res.data)
})

// 拍照识别
medicineApi.recognizeMedicine(imagePath).then(res => {
  console.log('识别结果:', res.data)
})
```

## 待实现功能

### 🔲 M1 MVP (当前阶段)
- [ ] 药品列表页面
- [ ] 添加药品页面
- [ ] 药品详情页面
- [ ] 拍照识别页面
- [ ] 位置管理页面
- [ ] 我的页面

### 🔲 M2 核心功能
- [ ] 家庭共享
- [ ] 服药提醒
- [ ] 用药记录

### 🔲 M3 AI 增强
- [ ] AI 智能问答
- [ ] 药物相互作用检查

## 注意事项

1. **登录流程**: 需要配置微信小程序 AppID 和后端 AppSecret
2. **图片上传**: 需要配置域名白名单
3. **权限申请**: 需要申请相机、相册等权限
4. **Token 管理**: Token 有效期 720 小时(30天),过期自动跳转登录

## 参考文档

- [微信小程序官方文档](https://developers.weixin.qq.com/miniprogram/dev/framework/)
- [后端 API 文档](../docs/PRD_家庭药箱管家.md)

## License

MIT
