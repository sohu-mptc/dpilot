# 如何选择 Dify 和 DPILOT

在 DPILOT 中接入 Dify workflow 时，`workflow_functions` 可以通过 `platform` 选择由 Dify 执行，或由 DPILOT 执行。

这两个选择面向的是同一类工作流：工作流仍然在 Dify Web 端编排，输入变量、节点连接和最终输出也仍然遵循 Dify workflow 的设计方式。主要差异不在“如何构建工作流”，而在“由谁来执行工作流”。

因此，选择前先明确一个前提：无论最终使用 `platform: dify` 还是 `platform: dpilot`，工作流的最终输出都应该满足 DPILOT 的适配要求，尤其是建议只输出一个稳定的业务结果字段。

## 两种执行方式的共同点

Dify 和 DPILOT 在工作流设计层面的差异很小。

共同点包括：

1. 工作流都在 Dify Web 端创建和编排
2. Start 节点输入仍然应该与源数据字段保持一致
3. 中间节点仍然按照 Dify workflow 的方式组织
4. 末端输出仍然需要符合 DPILOT 的结果读取约束

也就是说，同一个工作流通常不需要重建。多数情况下，只需要调整 `workflow_functions` 中的 `platform`，就可以在两种执行方式之间切换。

## 什么时候选择 Dify

如果工作流仍处于开发、验证或频繁调试阶段，优先使用 `platform: dify`。

Dify 的优势主要体现在兼容性和可观测性上：

1. 使用 Dify 原生执行引擎，可以完整支持 Dify Web 端提供的各类节点和组件
2. 每次工作流执行都会进入 Dify 工作流的“日志”模块，便于查看完整执行链路和定位问题
3. 危险操作由 Dify 沙箱隔离，更适合开放给不完全可信的用户编写和执行

但 Dify 也更适合中低并发、可接受较重执行开销的场景。需要注意下面这些限制：

1. 执行粒度是整个 workflow。中途失败后通常需要从头重新执行，已经完成的节点结果难以复用
2. 调用侧缺少面向作业场景的流量控制，高并发下容易给 Dify 服务带来压力
3. 执行链路中包含较多平台逻辑和数据库读写，单次执行成本相对更高
4. 在高并发、大数据量任务中，Dify 数据库可能成为瓶颈，进而影响工作流执行性能

## 什么时候选择 DPILOT

如果工作流已经稳定，并且作业需要处理较高并发或较大数据量，建议切换到 `platform: dpilot`。

DPILOT 的优势主要体现在执行效率和作业调度能力上：

1. 工作流执行引擎由 Go 实现，执行路径更轻，冗余操作和数据库 IO 更少
2. 调度粒度下沉到工作流节点，可以支持节点级别的断点重试，失败重跑时不必浪费已经完成的部分
3. 支持作业侧流量控制，并且工作流执行中间结果不落库，更适合高并发、大数据量处理

选择 DPILOT 执行时，也要接受一些约束：

1. 当前只支持 Dify workflow 的常用节点类型，不保证覆盖 Dify Web 端的全部组件
2. 工作流运行过程主要通过 DPILOT 日志排查，调试体验不如直接使用 Dify 日志直观
3. 节点逻辑在 DPILOT 进程内执行，需要确保工作流使用者可信，避免恶意或高风险操作

## 推荐使用路径

推荐的落地方式是分阶段切换：

1. 先在 Dify Web 端开发 workflow
2. 使用 `platform: dify` 接入 DPILOT，并在真实或接近真实的数据上运行一段时间
3. 通过 Dify 的“日志”模块完成调试，确认输入、输出、异常分支都稳定
4. 工作流稳定后，把 `workflow_functions` 中对应函数的 `platform` 从 `dify` 改为 `dpilot`

示例：

```yaml
workflow_functions:
  - name: article_category
    platform: dify
    appid: your-dify-appid
```

稳定后切换为：

```yaml
workflow_functions:
  - name: article_category
    platform: dpilot
    appid: your-dify-appid
```

这个路径可以先利用 Dify 的完整组件能力和调试体验，把工作流逻辑验证清楚；等工作流进入稳定运行阶段，再使用 DPILOT 的执行效率、断点重试和流量控制能力承接生产作业。
