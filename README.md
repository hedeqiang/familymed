# 家庭药箱管家 (FamilyMed)

基于AI技术的智能家庭用药安全管理工具

## 📋 项目简介

家庭药箱管家是一款面向C端用户的智能药品管理小程序,通过AI技术帮助家庭科学、安全、便捷地管理家庭用药。

### 核心功能

- 🔍 **智能识别**: 拍照即可识别药品信息
- 🛡️ **安全用药**: AI分析药品相互作用,规避用药风险
- ⏰ **智能提醒**: 过期预警+用药提醒
- 👨‍👩‍👧‍👦 **家庭档案**: 全家健康数据一站式管理
- 📍 **位置管理**: 快速定位药品存放位置
- 💊 **健康顾问**: AI智能问答,解决用药疑惑

## 🛠 技术栈

### 后端
- **语言**: Go 1.21+
- **框架**: Gin
- **ORM**: GORM
- **数据库**: MySQL 8.0 + Redis 7.0
- **认证**: JWT
- **定时任务**: robfig/cron
- **微信SDK**: silenceper/wechat

### AI服务
- **LLM**: 支持多Provider (OpenAI GPT-4o / 智谱GLM-4V / 通义千问VL)
- **OCR**: 基于LLM Vision能力

## 📁 项目架构

```
FamilyMed/
├── cmd/
│   └── api/                    # API服务入口
│       └── main.go             # 应用启动入口
├── internal/                   # 私有应用代码
│   ├── app/                    # 应用层
│   │   └── app.go              # 应用生命周期管理
│   ├── router/                 # 路由层(模块化)
│   │   ├── router.go           # 路由主入口
│   │   ├── auth_routes.go      # 认证路由
│   │   ├── user_routes.go      # 用户路由
│   │   ├── medicine_routes.go  # 药品路由
│   │   ├── family_routes.go    # 家庭路由
│   │   └── health_routes.go    # 健康检查路由
│   ├── handler/                # HTTP处理器层
│   │   ├── auth_handler.go
│   │   ├── medicine_handler.go
│   │   └── location_handler.go
│   ├── service/                # 业务逻辑层
│   │   ├── user_service.go
│   │   ├── medicine_service.go
│   │   ├── location_service.go
│   │   ├── ocr_service.go
│   │   └── llm/                # LLM服务(多Provider)
│   │       ├── llm_service.go
│   │       ├── client.go
│   │       ├── provider_openai.go
│   │       ├── provider_zhipu.go
│   │       └── provider_qwen.go
│   ├── repository/             # 数据访问层
│   │   ├── user_repo.go
│   │   ├── medicine_repo.go
│   │   ├── location_repo.go
│   │   └── family_repo.go
│   ├── entity/                 # 数据库实体
│   │   ├── user.go
│   │   ├── medicine.go
│   │   ├── location.go
│   │   └── family.go
│   ├── dto/                    # 数据传输对象
│   │   ├── request/            # 请求DTO
│   │   │   ├── user_request.go
│   │   │   ├── medicine_request.go
│   │   │   └── location_request.go
│   │   └── response/           # 响应DTO
│   │       ├── user_response.go
│   │       ├── medicine_response.go
│   │       └── location_response.go
│   ├── middleware/             # 中间件
│   │   ├── auth.go             # JWT认证
│   │   ├── cors.go             # 跨域处理
│   │   ├── logger.go           # 日志记录
│   │   └── recovery.go         # 异常恢复
│   ├── scheduler/              # 定时任务
│   │   ├── scheduler.go        # 调度器框架
│   │   └── medicine_expiry_job.go  # 药品过期检查
│   └── config/                 # 配置管理
│       └── config.go
├── pkg/                        # 公共库
│   ├── database/               # 数据库连接池
│   │   ├── mysql.go
│   │   └── redis.go
│   ├── response/               # 统一响应格式
│   │   └── response.go
│   └── utils/                  # 工具函数
│       └── jwt.go
├── scripts/                    # 脚本文件
│   └── db/migrations/          # 数据库迁移(11个表)
├── configs/                    # 配置文件
│   └── config.yaml
└── docs/                       # 文档
    └── PRD_家庭药箱管家.md
```

## 🚀 快速开始

### 环境要求

- Go 1.21+
- MySQL 8.0+
- Redis 7.0+

### 安装依赖

```bash
go mod download
```

### 配置数据库

1. 创建数据库:
```sql
CREATE DATABASE familymed CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

2. 运行数据库迁移:
```bash
mysql -u root -p familymed < scripts/db/migrations/001_create_users_table.sql
mysql -u root -p familymed < scripts/db/migrations/002_create_families_table.sql
# ... 执行所有迁移文件
```

### 配置文件

编辑 `configs/config.yaml`:

```yaml
server:
  port: 8080
  mode: debug

database:
  mysql:
    host: localhost
    port: 3306
    database: familymed
    username: root
    password: ""
  redis:
    host: localhost
    port: 6379

jwt:
  secret: "your-secret-key"
  expire_hours: 720

wechat:
  mini_program:
    app_id: ""
    app_secret: ""

ai:
  llm:
    provider: openai  # openai/zhipu/qwen
    api_key: ""
    model: gpt-4o
    base_url: "https://api.openai.com/v1"
```

### 运行项目

```bash
# 编译
go build -o bin/familymed ./cmd/api

# 运行
./bin/familymed

# 或直接运行
go run cmd/api/main.go
```

服务将在 `http://localhost:8080` 启动

### 测试接口

```bash
# 健康检查
curl http://localhost:8080/api/v1/ping
```

## 📡 API接口

### 认证相关
- `POST /api/v1/auth/login` - 微信登录

### 用户相关
- `GET /api/v1/user/profile` - 获取用户信息
- `PUT /api/v1/user/profile` - 更新用户信息

### 药品相关
- `POST /api/v1/medicines/recognize` - OCR识别药品
- `GET /api/v1/medicines/search` - 搜索药品库
- `GET /api/v1/medicines/barcode` - 条形码查询

### 家庭药品管理
- `GET /api/v1/family/:family_id/medicines` - 获取药品列表
- `POST /api/v1/family/:family_id/medicines` - 添加药品
- `GET /api/v1/family/:family_id/medicines/expiring` - 获取即将过期药品
- `GET /api/v1/family/:family_id/medicines/:medicine_id` - 获取药品详情
- `PUT /api/v1/family/:family_id/medicines/:medicine_id` - 更新药品
- `DELETE /api/v1/family/:family_id/medicines/:medicine_id` - 删除药品

### 位置管理
- `GET /api/v1/family/:family_id/locations` - 获取位置列表
- `GET /api/v1/family/:family_id/locations/tree` - 获取位置树
- `POST /api/v1/family/:family_id/locations` - 创建位置
- `GET /api/v1/family/:family_id/locations/:location_id` - 获取位置详情
- `PUT /api/v1/family/:family_id/locations/:location_id` - 更新位置
- `DELETE /api/v1/family/:family_id/locations/:location_id` - 删除位置

### 响应格式

```json
{
  "code": 0,
  "message": "success",
  "data": {},
  "timestamp": 1704787200
}
```

## 🏗 架构特点

### 分层架构
- **应用层**: 应用生命周期管理,依赖注入
- **路由层**: 模块化路由,职责清晰
- **处理层**: HTTP请求处理,参数验证
- **服务层**: 业务逻辑封装
- **数据层**: 数据访问抽象

### 设计模式
- **Facade模式**: Application封装复杂初始化
- **Strategy模式**: LLM多Provider支持
- **Factory模式**: Provider创建
- **Repository模式**: 数据访问层抽象

### 核心功能

#### LLM服务
- 支持多Provider切换(OpenAI/智谱/通义千问)
- 统一接口设计
- 支持文本对话和视觉理解
- 配置化管理

#### OCR识别
- 基于LLM Vision能力
- 支持药品信息提取
- 结构化数据输出

#### 定时任务
- 药品过期检查(每天2:00执行)
- 支持秒级Cron表达式
- 异常恢复机制

## 📖 开发指南

### 代码规范
- 遵循 [Effective Go](https://golang.org/doc/effective_go.html)
- 使用 `gofmt` 格式化代码
- 提交前运行 `go vet` 检查

### Git提交规范
```
feat: 新功能
fix: 修复bug
docs: 文档更新
refactor: 重构
```

### 添加新路由
1. 在 `internal/router/` 创建对应模块路由文件
2. 在 `router.go` 的 `registerAPIRoutes` 中注册
3. 实现对应的 Handler

### 添加新服务
1. 在 `internal/service/` 创建服务文件
2. 定义服务接口
3. 实现业务逻辑
4. 在 Handler 中调用

## 📊 开发进度

### M1 - MVP版本 ✅
- ✅ 项目基础设施
- ✅ 用户认证(JWT + 微信登录)
- ✅ 药品管理(CRUD + OCR识别)
- ✅ 位置管理(树形结构)
- ✅ 过期提醒(定时任务)
- ✅ LLM服务(多Provider)

### M2 - 核心功能
- ⬜ 家庭共享
- ⬜ 服药提醒
- ⬜ 用药记录

### M3 - AI增强
- ⬜ AI智能问答
- ⬜ 药物相互作用检查

### M4 - 健康管理
- ⬜ 健康数据记录
- ⬜ 健康报告生成

## 📝 文档

- [产品需求文档 (PRD)](docs/PRD_家庭药箱管家.md)

## 📄 许可证

MIT License
