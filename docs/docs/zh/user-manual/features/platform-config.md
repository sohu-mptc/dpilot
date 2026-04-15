# 平台配置

本文档介绍“外部平台怎么接进 DPILOT”。

这里说的平台配置，指的是 Dify、DPilot、N8N 等工作流平台的接入信息。DPILOT 服务自身的数据库、JWT、日志配置，请看 [配置指南](../configuration.md)。

## 这页解决什么问题

当你已经把 DPILOT 服务跑起来后，下一步通常是把外部工作流能力接进来。平台配置页负责解决下面几件事：

- 查看 DPILOT 当前使用的数据库信息
- 配置 Dify 平台连接
- 配置 DPILOT 执行引擎所需的 Dify 数据库信息
- 配置 N8N 平台连接

这些配置完成后，才能在 `job.yaml` 的 `workflow_functions` 中声明要调用的工作流能力，并在 `projection` 中调用。

## 页面结构

平台配置页面包含三个部分：

- **DPILOT 数据库**：只读展示当前服务启动时使用的数据库配置
- **Dify 配置**：配置 Dify 平台访问地址
- **N8N 配置**：配置 N8N 平台访问地址

如果你希望使用 DPILOT 自带的工作流执行引擎来执行 Dify 工作流，还需要补充 Dify 数据库相关信息。

## 什么时候需要配哪些内容

### 只想调用 Dify 工作流

只配置 Dify 平台域名即可。这个场景下，你是把 Dify 当作外部工作流平台来调用。

### 想使用 DPILOT 工作流执行引擎执行 Dify 工作流

除了 Dify 域名之外，还需要配置 Dify 数据库相关信息。因为 DPILOT 执行引擎需要读取对应工作流定义和运行所需的数据。

### 想调用 N8N 工作流

只需要配置 N8N 平台域名即可。

## DPILOT 数据库

这个区域是只读的，用来帮助你确认当前服务到底接到了哪套数据库。展示内容通常包括：

- 数据库类型
- 主机地址
- 端口
- 用户名
- 脱敏后的密码
- 连接超时
- SSL 模式

这些信息来自服务启动时加载的 `.env` 或环境变量，不是在这个页面里编辑的。

## Dify 配置

### 前置条件

- 已部署 Dify 平台
- 已知 Dify 平台访问地址
- 如果要使用 DPILOT 执行引擎，还需要拥有 Dify 数据库访问权限

### 基础接入

如果你只是要在作业中调用 Dify 工作流函数，先填写 Dify 平台域名并保存。

![platform-config-1.png](platform-config-1.png)

### 使用 DPILOT 执行引擎时的额外配置

如果你希望由 DPILOT 执行 Dify 工作流，而不是直接把请求转发给 Dify，还需要补充 Dify 数据库连接信息。

![platform-config-2.png](platform-config-2.png)

## N8N 配置

### 前置条件

- 已部署 N8N 平台
- 已知 N8N 平台访问地址

### 配置方式

如果你要在作业中调用 N8N 工作流函数，只需要填写 N8N 域名并保存。

![platform-config-3.png](platform-config-3.png)

## 配置完成后怎么验证

建议按下面顺序验证：

1. 先在平台配置页完成保存
2. 在 [Job 配置文件](./job-structure.md) 中声明对应的 `workflow_functions`
3. 再在 `projection` 中引用这些函数并运行作业验证调用结果

## 配置说明

- 平台配置会加密存储在 DPILOT 数据库中
- 可以同时配置 Dify、DPILOT、N8N
- 在作业中声明 `workflow_functions` 时再决定具体使用哪个平台
- 修改配置后，建议先测试连接再保存或立即验证函数调用

## 相关页面

- 想把函数写进作业：看 [Job 配置文件](./job-structure.md)
