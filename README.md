# BlogFlow - 现代化博客管理系统

一个功能完整的博客管理系统，提供优雅的写作体验和强大的内容管理功能。

## 🚀 功能特性

### 核心功能
- **Markdown写作**：支持实时预览的Markdown编辑器
- **内容管理**：文章分类、标签管理、草稿保存
- **用户认证**：注册、登录、会话管理
- **AI助手**：集成AI写作辅助功能
- **响应式设计**：适配桌面和移动设备

### 技术栈

#### Backend (Go)
- **框架**：Gin Web Framework
- **数据库**：MySQL + GORM
- **认证**：JWT Token
- **API文档**：Swagger/OpenAPI
- **中间件**：CORS、日志、错误处理

#### Frontend (Vue.js)
- **框架**：Vue 3 + Composition API
- **构建工具**：Vite
- **路由**：Vue Router 4
- **样式**：CSS3 + 响应式设计
- **HTTP客户端**：Axios

## 📦 项目结构

```
blogflow/
├── backend/              # Go后端服务
│   ├── cmd/            # 应用入口
│   ├── configs/        # 配置文件
│   ├── internal/       # 内部包
│   │   ├── api/        # API路由
│   │   ├── model/      # 数据模型
│   │   ├── service/    # 业务逻辑
│   │   └── repository/ # 数据访问
│   └── pkg/           # 公共包
├── frontend/           # Vue前端应用
│   ├── src/
│   │   ├── api/        # API接口
│   │   ├── assets/     # 静态资源
│   │   ├── components/ # 组件
│   │   ├── views/      # 页面
│   │   └── utils/      # 工具函数
│   └── public/         # 公共资源
├── docs/               # 项目文档
└── .gitignore         # Git忽略文件
```

## 🛠️ 快速开始

### 环境要求

- Go 1.19+
- Node.js 16+
- MySQL 8.0+
- Git

### 安装步骤

1. **克隆项目**
   ```bash
   git clone <your-repo-url>
   cd blogflow
   ```

2. **配置后端**
   ```bash
   cd backend
   cp configs/config.yaml.example configs/config.yaml
   # 编辑配置文件，配置数据库连接等信息
   go mod download
   go run cmd/server/main.go
   ```

3. **配置前端**
   ```bash
   cd ../frontend
   npm install
   npm run dev
   ```

4. **访问应用**
   - 前端：http://localhost:3000
   - 后端API：http://localhost:8080
   - API文档：http://localhost:8080/swagger/index.html

## 📖 API文档

启动后端服务后，访问 `/swagger/index.html` 查看完整的API文档。

### 主要API端点

#### 认证相关
- `POST /api/v1/auth/register` - 用户注册
- `POST /api/v1/auth/login` - 用户登录
- `POST /api/v1/auth/logout` - 用户登出
- `GET /api/v1/auth/profile` - 获取用户信息

#### 内容管理
- `GET /api/v1/content/posts` - 获取文章列表
- `POST /api/v1/content/posts` - 创建文章
- `PUT /api/v1/content/posts/:id` - 更新文章
- `DELETE /api/v1/content/posts/:id` - 删除文章
- `GET /api/v1/content/categories` - 获取分类列表

#### AI功能
- `POST /api/v1/ai/generate` - AI生成内容
- `POST /api/v1/ai/improve` - AI优化内容

## 🔧 开发指南

### 添加新功能

1. **后端**
   - 在 `internal/model/entity` 定义数据模型
   - 在 `internal/repository` 实现数据访问
   - 在 `internal/service` 实现业务逻辑
   - 在 `internal/api` 添加API路由

2. **前端**
   - 在 `src/views` 创建新页面
   - 在 `src/components` 创建组件
   - 在 `src/api` 添加API调用

### 代码规范

- 遵循Go官方代码规范
- 使用ESLint和Prettier格式化前端代码
- 编写单元测试和集成测试

## 🤝 贡献指南

1. Fork 本仓库
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 创建 Pull Request

## 📄 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情

## 📞 联系我们

- 项目地址：[GitHub Repository](https://github.com/your-username/blogflow)
- 问题反馈：[Issues](https://github.com/your-username/blogflow/issues)
- 邮箱：3181088318@qq.com

---

**Built with ❤️ using Claude Code And Codex**