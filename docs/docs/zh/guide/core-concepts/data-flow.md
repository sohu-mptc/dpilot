# 数据流向

完整的数据流向如下：

```
Source (读取) → Transform (转换) → Sink (写入)
    ↓                  ↓                ↓
  批量数据      Projection +      结果数据
              Workflow Functions
```

完整的数据处理流程：

```
1. 从 Source 读取数据
   ↓
2. 根据 Transform 配置进行处理
   ├─ projection 字段映射
   ├─ 工作流函数处理/转换数据
   └─ 大表分页或增量处理
   ↓
3. 写入到 Sink
```

在 DPILOT 中，这条流向不仅是传统的数据同步过程，也是 AI 工作流参与的数据处理链路。

- `Source` 负责提供批量或持续数据
- `Transform` 负责字段映射、过滤、计算和工作流函数调用
- `Sink` 负责承接处理后的结构化结果

其中最关键的是 `projection`。它既可以完成普通字段处理，也可以通过 `Workflow as Function` 调用 AI 工作流，把分类、提取、摘要、审核、打标等能力直接并入当前数据处理过程。
