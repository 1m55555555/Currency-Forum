# Currency Forum 部署与接口文档

## Docker Compose 一键启动

```bash
docker compose up --build
```

启动后包含三个服务：

- `app`: Go 后端服务，监听 `http://localhost:3000`
- `mysql`: MySQL 8.4，默认数据库 `test`
- `redis`: Redis 7.4

## 常用访问地址

- 演示页面: `http://localhost:3000/`
- Swagger 文档: `http://localhost:3000/docs`
- OpenAPI 文件: `http://localhost:3000/openapi.yaml`
- 健康检查: `http://localhost:3000/healthz`

## 面试表述

这个项目补充了容器化部署和接口文档能力：

- 使用 `Dockerfile` 构建 Go 服务镜像
- 使用 `docker-compose.yml` 编排应用、MySQL、Redis
- 通过环境变量覆盖容器内数据库和 Redis 配置
- 提供 OpenAPI 3.0 接口描述
- 提供 Swagger UI 页面，方便查看和调试接口
