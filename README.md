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
- **配置管理**: Viper

### 前端
- **平台**: 微信小程序(原生开发)

### AI服务
- **OCR**: 阿里云/百度云
- **LLM**: OpenAI/文心一言/通义千问

## 📁 项目结构

```
FamilyMed/
├── cmd/                    # 应用入口
│   └── api/               # API服务
├── internal/              # 私有应用代码
│   ├── handler/           # HTTP处理器
│   ├── service/           # 业务逻辑层
│   ├── repository/        # 数据访问层
│   ├── model/             # 数据模型
│   ├── middleware/        # 中间件
│   └── config/            # 配置管理
├── pkg/                   # 公共库
│   ├── database/          # 数据库连接
│   ├── response/          # 统一响应
│   └── utils/             # 工具函数
├── scripts/               # 脚本文件
│   └── db/migrations/     # 数据库迁移
├── configs/               # 配置文件
├── docs/                  # 文档
└── test/                  # 测试文件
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
make migrate
```

### 配置文件

复制配置模板并修改:
```bash
cp configs/config.yaml configs/config.dev.yaml
# 编辑 config.dev.yaml 填入你的配置
```

### 运行项目

```bash
# 开发模式
make run

# 或者
go run cmd/api/main.go
```

服务将在 `http://localhost:8080` 启动

### 测试接口

```bash
curl http://localhost:8080/api/v1/ping
```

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
style: 代码格式化
refactor: 重构
test: 测试相关
chore: 构建/工具相关
```

### API接口规范

所有接口返回统一格式:
```json
{
  "code": 0,
  "message": "success",
  "data": {},
  "timestamp": 1704787200
}
```

## 📊 里程碑

- **M1 - MVP版本** (2026.03.15)
  - [x] 项目基础设施
  - [ ] 用户认证
  - [ ] 药品管理(CRUD + OCR识别)
  - [ ] 位置管理
  - [ ] 过期提醒

- **M2 - 核心功能** (2026.05.01)
  - [ ] 家庭共享
  - [ ] 服药提醒
  - [ ] 用药记录

- **M3 - AI增强** (2026.06.15)
  - [ ] AI智能问答
  - [ ] 药物相互作用检查

- **M4 - 健康管理** (2026.08.01)
  - [ ] 健康数据记录
  - [ ] 健康报告生成

## 📝 文档

- [产品需求文档 (PRD)](docs/PRD_家庭药箱管家.md)
- [执行规划](https://github.com/hedeqiang/.claude/plans/)
- [API文档](api/openapi.yaml) (待完成)

## 🤝 贡献

欢迎提交 Issue 和 Pull Request!

## 📄 许可证

MIT License

## 👥 团队

- 产品经理: [待定]
- 后端开发: [待定]
- 前端开发: [待定]
- UI设计: [待定]

## 📞 联系方式

- Email: [待定]
- 微信: [待定]

---

⭐ 如果这个项目对你有帮助,请给个Star支持一下!
