# 作业 API 参考重构 Spec

## 文档目标

本文档用于规划 `docs/docs/api-reference/` 下“作业”相关 API 参考页的信息架构。

本次规划基于以下代码：

- 路由入口：`server/pkg/core/httpserver/http_server.go`
- 处理逻辑：`server/pkg/core/httpserver/handlers/job_handler.go`
- 相关数据结构：
  - `server/pkg/core/storage/dpilotdb/pgmodels/job.go`
  - `server/pkg/core/models/job_execution_progress.go`

## 路由范围

`http_server.go` 中与“作业”直接相关的接口共有 8 个，均位于受 JWT 保护的 `/v1/api` 路由组下：

- `GET /jobs`
- `POST /jobs`
- `PUT /jobs/:id`
- `DELETE /jobs/:id`
- `POST /jobs/:id/status`
- `POST /jobs/batch-delete`
- `GET /jobs/:jobId/progress`
- `GET /jobs/:jobId/progress-list`

## 设计结论

建议“作业”相关 API 文档拆成 **4 个一级目录**，而不是只放在单个 `jobs.md` 中。

这样拆分的原因：

- 接口职责已经自然分成“资源管理”“运行控制”“执行进度”三类
- 团队隔离、认证、状态枚举是多接口共享规则，适合单独抽到“概览”
- 后续如果继续补充作业详情、校验、重试、日志等接口，这个结构仍然能扩展

## 一级目录规划

### 1. 概览与通用约定

建议目录名：

- `jobs/overview.md`

内容概要：

- 作业 API 的能力边界
- 基础路径：`/v1/api`
- 鉴权方式：JWT 认证
- 团队上下文头：`X-Current-Team`
- 作业资源模型说明
  - `id`
  - `title`
  - `content`
  - `created_by`
  - `created_at`
  - `updated_at`
  - `status`
  - `team_name`
- 状态枚举说明
  - `0` = 停止
  - `1` = 运行
- 通用行为说明
  - 当前团队存在时，列表按团队过滤
  - 修改、删除、查看进度都受团队权限校验约束
  - 运行中的作业不能更新内容
- 错误响应风格
  - `400` 参数错误/业务校验失败
  - `403` 团队无权限
  - `404` 作业不存在
  - `500` 服务端处理失败

适合收录的接口：

- 不直接承载具体接口，而是作为整组“作业 API”的入口页

### 2. 作业管理

建议目录名：

- `jobs/management.md`

内容概要：

- 创建、查询、更新、删除、批量删除这组接口
- 请求参数与响应体说明
- 分页与状态过滤规则
- `content` 字段为作业配置文本，创建和更新时会触发配置校验
- 批量删除的部分成功语义
  - `success_count`
  - `failed_count`
  - `failed_jobs`

适合收录的接口：

- `GET /jobs`
- `POST /jobs`
- `PUT /jobs/:id`
- `DELETE /jobs/:id`
- `POST /jobs/batch-delete`

建议页面内部小节顺序：

1. 获取作业列表
2. 创建作业
3. 更新作业
4. 删除单个作业
5. 批量删除作业

### 3. 作业运行控制

建议目录名：

- `jobs/lifecycle.md`

内容概要：

- 作业启动与停止接口
- 状态变更请求体说明
- 状态值合法范围
- 启停接口的权限约束
- 与“更新作业内容”之间的关系
  - 内容更新要求作业不是运行态
  - 启停是单独的控制面接口，不和更新接口混写

适合收录的接口：

- `POST /jobs/:id/status`

建议页面重点说明：

- 请求体：`{ "status": 0 | 1 }`
- 成功响应语义是“状态已更新为停止/运行”
- 常见错误：
  - 作业 ID 非法
  - 作业不存在
  - 状态值不合法
  - 跨团队无权限

### 4. 作业执行进度

建议目录名：

- `jobs/progress.md`

内容概要：

- 单个 projection 进度查询
- 某作业全部 projection 进度列表查询
- 进度数据模型说明
  - `job_id`
  - `projection_id`
  - `total_rows`
  - `pending_rows`
  - `loading_rows`
  - `processing_rows`
  - `completed_rows`
  - `success_rows`
  - `failed_rows`
  - `created_at`
  - `updated_at`
- `projectionId` 查询参数的含义与默认值 `0`
- 空结果语义差异
  - 单个进度接口可能返回 `data: null`
  - 进度列表接口无数据时返回 `data: []`

适合收录的接口：

- `GET /jobs/:jobId/progress`
- `GET /jobs/:jobId/progress-list`

建议页面内部小节顺序：

1. 获取指定 projection 的执行进度
2. 获取作业全部 projection 的执行进度
3. 进度字段释义

## 不建议的拆分方式

### 不建议只保留一个 `jobs.md`

原因：

- 8 个接口放在单页里会把“管理”和“监控”混在一起
- 状态控制接口虽然只有 1 个，但语义上属于独立能力，不宜塞进 CRUD 小节
- 后续扩展后单页会迅速膨胀

### 不建议按 HTTP 方法拆页

例如分成“GET 类接口”“POST 类接口”“PUT/DELETE 类接口”。

原因：

- 不符合用户认知
- 用户关心的是“我想管理作业”还是“我想看进度”，不是接口动词

## 推荐目录结构

建议最终在 `docs/docs/api-reference/` 下形成如下结构：

```text
api-reference/
└── jobs/
    ├── overview.md
    ├── management.md
    ├── lifecycle.md
    └── progress.md
```

## 每页写作边界

为避免 API 文档和用户手册重复，建议边界如下：

- API 参考页只描述接口契约
  - 路径
  - 方法
  - 请求头
  - 路径参数
  - 查询参数
  - 请求体
  - 响应体
  - 错误码
- 作业原理、YAML 结构、使用场景、最佳实践，继续放在用户手册
- 如果需要解释 `content` 的 YAML 格式，API 页只给链接，不在接口页重复展开

## 后续落地建议

如果这版信息架构没问题，下一步可以按下面顺序继续：

1. 先创建 `jobs/overview.md`
2. 再补 `jobs/management.md`
3. 然后补 `jobs/lifecycle.md`
4. 最后补 `jobs/progress.md`

这样可以先把“通用约定 + CRUD 主链路”定下来，再补运行控制和监控接口。
