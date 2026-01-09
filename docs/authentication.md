# 认证说明

## 认证机制

家庭药箱管家API使用 **JWT (JSON Web Token)** 进行用户认证和授权。

## 认证流程

### 1. 微信小程序登录

```
用户端                    后端服务器                  微信服务器
  |                          |                          |
  |--wx.login()------------->|                          |
  |<--返回code---------------|                          |
  |                          |                          |
  |--POST /auth/login------->|                          |
  |  (code)                  |                          |
  |                          |--code2session----------->|
  |                          |<--openid+session_key-----|
  |                          |                          |
  |                          |--生成JWT Token---------->|
  |                          |  (包含user_id, openid)   |
  |                          |                          |
  |<--返回Token--------------|                          |
  |  {token, user_info}      |                          |
  |                          |                          |
  |--保存Token到本地-------->|                          |
```

### 2. 登录接口

**端点**: `POST /api/v1/auth/login`

**请求示例**:
```json
{
  "code": "0x1a2b3c4d5e6f"
}
```

**响应示例**:
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": 1,
      "openid": "oABC123...",
      "nickname": "用户昵称",
      "avatar": "https://...",
      "phone": "138****1234",
      "created_at": "2026-01-09T10:00:00Z"
    }
  },
  "timestamp": 1704835200
}
```

**错误响应**:
```json
{
  "code": 1000,
  "message": "微信登录失败: invalid code",
  "timestamp": 1704835200
}
```

### 3. Token信息

**Token结构**:
```go
type Claims struct {
    UserID uint   `json:"user_id"`
    OpenID string `json:"openid"`
    jwt.RegisteredClaims
}
```

**Token属性**:
- **算法**: HMAC-SHA256
- **有效期**: 720小时 (30天)
- **刷新机制**: 过期后需要重新登录
- **存储位置**: 客户端本地存储

## 使用Token

### 1. 在请求头中携带Token

所有需要认证的API请求都必须在HTTP Header中携带Token:

```
Authorization: Bearer {token}
```

**完整示例**:
```http
GET /api/v1/user/profile HTTP/1.1
Host: api.familymed.com
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
Content-Type: application/json
```

### 2. 小程序请求示例

```javascript
// utils/request.js
const request = (url, options = {}) => {
  const token = wx.getStorageSync('token');

  return new Promise((resolve, reject) => {
    wx.request({
      url: `${API_BASE_URL}${url}`,
      method: options.method || 'GET',
      data: options.data || {},
      header: {
        'Content-Type': 'application/json',
        'Authorization': token ? `Bearer ${token}` : ''
      },
      success: (res) => {
        if (res.statusCode === 401) {
          // Token无效或过期
          wx.removeStorageSync('token');
          wx.reLaunch({ url: '/pages/login/index' });
          reject(new Error('登录已过期'));
          return;
        }

        const { code, message, data } = res.data;
        if (code === 0) {
          resolve(data);
        } else {
          wx.showToast({ title: message, icon: 'none' });
          reject(new Error(message));
        }
      },
      fail: reject
    });
  });
};

// 使用示例
request('/user/profile', { method: 'GET' })
  .then(user => console.log(user))
  .catch(err => console.error(err));
```

### 3. 需要认证的接口列表

| 模块 | 接口 | 方法 | 认证 |
|------|------|------|-----|
| 认证 | `/auth/login` | POST | ❌ |
| 用户 | `/user/profile` | GET | ✅ |
| 用户 | `/user/profile` | PUT | ✅ |
| 药品 | `/medicines/recognize` | POST | ✅ |
| 药品 | `/medicines/search` | GET | ✅ |
| 药品 | `/medicines/barcode` | GET | ✅ |
| 药品 | `/family/{id}/medicines` | GET | ✅ |
| 药品 | `/family/{id}/medicines` | POST | ✅ |
| 药品 | `/family/{id}/medicines/{medId}` | GET | ✅ |
| 药品 | `/family/{id}/medicines/{medId}` | PUT | ✅ |
| 药品 | `/family/{id}/medicines/{medId}` | DELETE | ✅ |
| 药品 | `/family/{id}/medicines/expiring` | GET | ✅ |
| 位置 | `/family/{id}/locations` | GET | ✅ |
| 位置 | `/family/{id}/locations` | POST | ✅ |
| 位置 | `/family/{id}/locations/tree` | GET | ✅ |
| 位置 | `/family/{id}/locations/{locId}` | GET | ✅ |
| 位置 | `/family/{id}/locations/{locId}` | PUT | ✅ |
| 位置 | `/family/{id}/locations/{locId}` | DELETE | ✅ |

## Token过期处理

### 1. 检测Token过期

**方式一**: 监听HTTP 401状态码
```javascript
if (res.statusCode === 401) {
  // Token无效或过期
  handleTokenExpired();
}
```

**方式二**: 检测业务错误码
```javascript
if (res.data.code === 2003 || res.data.code === 2004) {
  // 2003: Token无效
  // 2004: Token已过期
  handleTokenExpired();
}
```

### 2. 过期处理流程

```javascript
function handleTokenExpired() {
  // 1. 清除本地Token
  wx.removeStorageSync('token');

  // 2. 跳转到登录页
  wx.reLaunch({
    url: '/pages/login/index'
  });

  // 3. 提示用户
  wx.showToast({
    title: '登录已过期,请重新登录',
    icon: 'none'
  });
}
```

### 3. Token自动刷新 (可选)

由于当前Token有效期为30天,暂不实现自动刷新。如需要,可以:

```javascript
// 在App.onLaunch中检查Token剩余时间
const tokenExpireTime = wx.getStorageSync('token_expire_time');
const now = Date.now();
const remainDays = (tokenExpireTime - now) / (1000 * 60 * 60 * 24);

if (remainDays < 3) {
  // 剩余不足3天,提示用户
  wx.showModal({
    title: '提示',
    content: '登录即将过期,是否重新登录?',
    success: (res) => {
      if (res.confirm) {
        // 重新登录
        reLogin();
      }
    }
  });
}
```

## 安全最佳实践

### 1. Token存储

✅ **推荐做法**:
- 使用 `wx.setStorageSync('token', token)` 存储在本地
- 小程序的Storage是隔离的,相对安全

❌ **不推荐**:
- 不要将Token存储在全局变量中(app重启会丢失)
- 不要将Token打印到控制台

### 2. Token传输

✅ **推荐做法**:
- 使用HTTPS加密传输
- 在Authorization Header中传递
- 生产环境强制使用HTTPS

❌ **不推荐**:
- 不要在URL参数中传递Token
- 不要在Cookie中存储Token(小程序不支持)

### 3. Token保护

✅ **推荐做法**:
```javascript
// 请求拦截器
const request = (url, options) => {
  const token = wx.getStorageSync('token');

  // 检查Token是否存在
  if (!token && url !== '/auth/login') {
    wx.reLaunch({ url: '/pages/login/index' });
    return Promise.reject(new Error('未登录'));
  }

  // 添加Token到请求头
  return wx.request({
    ...options,
    url: API_BASE_URL + url,
    header: {
      ...options.header,
      'Authorization': `Bearer ${token}`
    }
  });
};
```

### 4. 敏感操作二次验证

对于删除、修改等敏感操作,建议:

```javascript
// 删除药品前二次确认
wx.showModal({
  title: '确认删除',
  content: '确定要删除这个药品吗?',
  success: (res) => {
    if (res.confirm) {
      request(`/family/${familyId}/medicines/${medicineId}`, {
        method: 'DELETE'
      });
    }
  }
});
```

## Swagger UI中使用Token

### 1. 访问Swagger UI

开发环境访问: `http://localhost:8080/swagger/index.html`

### 2. 授权步骤

1. 点击页面右上角的 **Authorize** 按钮
2. 在弹出的对话框中输入Token:
   ```
   Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
   ```
3. 点击 **Authorize** 确认
4. 之后所有需要认证的接口请求都会自动携带Token

### 3. 获取测试Token

可以通过以下方式获取测试Token:

**方法一**: 调用登录接口
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"code": "test_code"}'
```

**方法二**: 直接在Swagger UI中调用登录接口

## 常见问题

### Q1: Token放在哪里?

A:
- 小程序端: 使用 `wx.setStorageSync('token', token)` 存储
- HTTP请求: 在 `Authorization` Header中携带,格式为 `Bearer {token}`

### Q2: Token有效期是多久?

A:
- 有效期: 720小时 (30天)
- 过期后需要重新调用 `/auth/login` 接口获取新Token

### Q3: 如何判断Token是否有效?

A:
- 服务器会在每次请求时验证Token
- 如果Token无效或过期,返回HTTP 401状态码或错误码2003/2004
- 客户端应监听这些错误并跳转登录页

### Q4: 可以手动刷新Token吗?

A:
- 当前版本不支持Token刷新
- Token过期后需要重新登录
- 未来版本可能会添加刷新Token的接口

### Q5: 多端登录会怎样?

A:
- 每次登录都会生成新的Token
- 新Token生成后,旧Token仍然有效(直到过期)
- 建议实现单点登录(SSO)时,在后端维护Token黑名单

### Q6: 忘记退出登录怎么办?

A:
- Token会在30天后自动过期
- 用户可以在设置中点击"退出登录"主动清除Token
- 建议在敏感操作前再次验证身份

## 退出登录

### 实现方式

```javascript
// pages/profile/index.js
onLogout() {
  wx.showModal({
    title: '退出登录',
    content: '确定要退出登录吗?',
    success: (res) => {
      if (res.confirm) {
        // 1. 清除本地Token
        wx.removeStorageSync('token');

        // 2. 清除用户信息
        wx.removeStorageSync('userInfo');

        // 3. 跳转到登录页
        wx.reLaunch({
          url: '/pages/login/index'
        });

        // 4. 提示
        wx.showToast({
          title: '已退出登录',
          icon: 'success'
        });
      }
    }
  });
}
```

**注意**: 当前版本退出登录仅在客户端清除Token,服务器端Token仍然有效。未来可以添加Token撤销机制。

## 版本历史

- v1.0 (2026-01-09): 初始版本,JWT认证机制说明
