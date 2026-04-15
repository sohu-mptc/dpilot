# 作业管理

本文档介绍如何在 DPILOT 控制台中创建、启动、停止和跟踪作业。

## 这页解决什么问题

当你已经准备好了平台配置、函数和 `job.yaml` 内容后，这一页回答的是最后一步：如何把作业真正放到控制台里运行起来，并持续观察执行状态。

DPILOT 当前主要通过两个页面完成这件事：

- **作业管理**：创建、编辑、启动、停止和删除作业
- **作业跟踪**：实时查看作业执行进度

## 使用前建议先完成什么

建议你先具备下面这些前置条件：

- 已完成 [平台配置](./platform-config.md)
- 已准备好 [Job 配置文件](./job-structure.md)

## 作业管理页面可以做什么

### 创建和编辑作业

“作业管理”页面用于维护作业的标题和配置内容。

常见操作包括：

- 新建作业
- 编辑作业配置
- 查看已有作业列表
- 删除单个作业
- 批量删除作业

![job-management-1.png](job-management-1.png)

### 启动和停止作业

作业被创建后，并不会自动执行。只有在你显式点击“启动”后，作业状态变为“运行中”，DPILOT 才会开始处理数据。

这意味着：

- 创建作业，只是把配置保存到平台中
- 启动作业，才表示开始真正执行
- 停止作业，表示后续不再继续处理

![job-management-2.png](job-management-2.png)

## 作业跟踪页面可以做什么

“作业跟踪”页面用于实时观察执行状态，而不是修改配置。

### 查看进度

1. 进入“作业跟踪”页面
2. 选择要查看的作业
3. 查看统计概览、总体进度和分区进度

页面中通常会展示：

- 总行数
- 待处理行数
- 已完成行数
- 成功行数
- 失败行数
- 各分区的详细处理状态

### 自动刷新

为了便于观察运行中的作业，页面支持：

- 手动刷新
- 按 1 秒 / 2 秒 / 5 秒 / 10 秒间隔自动刷新

## 作业状态

| 状态 | 说明 |
| --- | --- |
| 运行中 | 作业已启动，正在执行或等待调度 |
| 已停止 | 作业已停止，不再继续执行 |

## 进度状态说明

- 正常执行中：进度条表现为正常运行状态
- 全部完成：进度条表现为完成状态
- 部分失败：存在失败行时，页面会显示异常提示

## 什么时候看“作业运行原理”

如果你关心的是：

- 为什么作业必须手动启动
- 为什么有些作业更适合持续运行
- `incremental_field` 和 `rownum_order_field` 有什么区别
- 并发和分页是怎么影响运行行为的

那么应继续阅读 [作业运行原理](./job-running-principles.md)。

## 通过 API 管理

### 获取作业列表

```bash
curl "http://localhost:10030/api/v1/jobs?page=1&page_size=10&status=1" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

### 创建作业

```bash
curl -X POST http://localhost:10030/api/v1/jobs \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "情感分析作业",
    "content": "source:\n  type: postgres\n  ip: 10.23.192.124\n  ..."
  }'
```

### 更新作业

```bash
curl -X PUT http://localhost:10030/api/v1/jobs/{id} \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "新标题",
    "content": "新的配置内容"
  }'
```

### 更新作业状态

```bash
# 启动: status=1, 停止: status=0
curl -X PUT http://localhost:10030/api/v1/jobs/{id}/status \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"status": 1}'
```

### 删除作业

```bash
curl -X DELETE http://localhost:10030/api/v1/jobs/{id} \
  -H "Authorization: Bearer YOUR_TOKEN"
```

### 批量删除作业

```bash
curl -X POST http://localhost:10030/api/v1/jobs/batch-delete \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"ids": [1, 2, 3]}'
```

### 获取作业执行进度

```bash
curl http://localhost:10030/api/v1/jobs/{id}/progress \
  -H "Authorization: Bearer YOUR_TOKEN"
```
