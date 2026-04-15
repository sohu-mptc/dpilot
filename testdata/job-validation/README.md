# DPILOT Job Validation Fixtures

本目录保存长期维护的 `job.yaml` 校验测试夹具，供前端 validator、后端校验和浏览器级 E2E 共用。

目录约定：

- `invalid/`：应触发拦截或需要持续观察的异常/边界用例
- `normal.json`：辅助说明数据源配置的参考样例

当前分类：

- `01` 到 `24`、`26`、`29` 到 `35`：当前实现应在创建作业阶段直接拦截
- `18`：依赖可达性检查拦截
- `25`：当前实现会在前端阶段拦截复合 `rownum_order_field`
- `27`、`36`、`37`：观察类，用于记录当前实现和文档边界的差异
- `38` 到 `45`：依赖平台配置或启动前连通性检查的环境型用例；适合在后端单测中做强校验、在 E2E 中做观察

说明：

- 用例大多复用 `testdata/job-validation/normal.json` 的数据库连接，避免无关噪音
- `18_unreachable_datasource.yaml` 刻意制造连接失败
- `01_yaml_syntax_error.yaml` 是故意损坏的 YAML，不能被正常解析

建议测试维度：

- 前端 YAML 校验
- 后端 `CreateJob` / `UpdateJob` 校验
- 作业启动前校验
- 作业运行期行为

用例列表：

- `01_yaml_syntax_error.yaml`: YAML 语法损坏
- `02_missing_source.yaml`: 缺少 `source`
- `03_missing_sink.yaml`: 缺少 `sink`
- `04_empty_transforms.yaml`: `transforms` 为空数组
- `05_source_invalid_type.yaml`: `source.type` 非法
- `06_sink_invalid_port.yaml`: `sink.port` 越界
- `07_source_missing_username.yaml`: `source.username` 为空
- `08_transform_nil_item.yaml`: `transforms` 中有空元素
- `09_transform_missing_source_table.yaml`: 缺少 `source_table`
- `10_transform_missing_sink_table.yaml`: 缺少 `sink_table`
- `11_transform_empty_projection.yaml`: `projection` 为空
- `12_transform_invalid_incremental_field.yaml`: `incremental_field` 含非法字符
- `13_transform_invalid_rownum_order_field.yaml`: `rownum_order_field` 含非法字符
- `14_workflow_nil_item.yaml`: `workflow_functions` 中有空元素
- `15_workflow_invalid_platform.yaml`: `platform` 非法
- `16_workflow_empty_appid.yaml`: `appid` 为空
- `17_projection_undefined_function.yaml`: `projection` 使用未定义函数
- `18_unreachable_datasource.yaml`: 数据源端口不可达
- `19_missing_paging_mode_corner.yaml`: 未配置 `incremental_field` / `rownum_order_field`
- `20_both_paging_modes_corner.yaml`: 同时配置两种分页模式
- `21_invalid_incremental_order_corner.yaml`: `incremental_order` 非 `ASC/DESC`
- `22_invalid_table_name_corner.yaml`: 表名格式不符合文档约束
- `23_workflow_invalid_name_corner.yaml`: 工作流函数名含非法字符
- `24_duplicate_workflow_name_corner.yaml`: 重复定义同名工作流函数
- `25_rownum_composite_key_corner.yaml`: `rownum_order_field` 使用复合键表达式
- `26_missing_password_corner.yaml`: 数据源密码为空
- `27_incremental_missing_order.yaml`: 配置 `incremental_field` 但缺少 `incremental_order`
- `28_invalid_datasource_host.yaml`: `source` / `sink` 的 `ip` 或 hostname 格式非法
- `29_projection_invalid_field_name.yaml`: `projection` 中普通字段名含非法字符
- `30_projection_invalid_alias_name.yaml`: `projection` 中函数别名含非法字符
- `31_projection_function_missing_alias.yaml`: `projection` 中函数调用缺少 `as alias`
- `32_projection_unbalanced_parenthesis.yaml`: `projection` 中函数调用括号不匹配
- `33_projection_empty_function_arg.yaml`: `projection` 中函数参数为空
- `34_projection_invalid_function_arg_name.yaml`: `projection` 中函数参数字段名含非法字符
- `35_projection_empty_item_between_commas.yaml`: `projection` 中逗号之间存在空项
- `36_projection_function_multiple_args.yaml`: `projection` 使用多参数函数调用（观察类）
- `37_projection_nested_function_call.yaml`: `projection` 使用嵌套函数调用（观察类）
- `38_n8n_platform_url_not_configured_on_submit.yaml`: 未配置 N8N `platform_url` 时，提交包含 `platform: n8n` 的作业
- `39_n8n_platform_url_not_configured_on_start.yaml`: 未配置 N8N `platform_url` 时，启动包含 `platform: n8n` 的作业
- `40_dify_platform_url_not_configured_on_submit.yaml`: 未配置 Dify `platform_url` 时，提交包含 `platform: dify` 的作业
- `41_dify_platform_url_not_configured_on_start.yaml`: 未配置 Dify `platform_url` 时，启动包含 `platform: dify` 的作业
- `42_dpilot_platform_url_not_configured_on_submit.yaml`: 未配置 Dify `platform_url` 时，提交包含 `platform: dpilot` 的作业
- `43_dpilot_platform_url_not_configured_on_start.yaml`: 未配置 Dify `platform_url` 时，启动包含 `platform: dpilot` 的作业
- `44_start_source_unreachable.yaml`: 启动时 `source` 端口不可达
- `45_start_sink_unreachable.yaml`: 启动时 `sink` 端口不可达
