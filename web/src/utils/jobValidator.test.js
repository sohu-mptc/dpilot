import { describe, it, expect } from 'vitest';
import { validateJobContent } from './jobValidator';

// Complete valid example from documentation
const validJobYaml = `source:
  type: mysql
  ip: 10.23.192.124
  port: 3307
  username: dpilot
  password: dpilot123

sink:
  type: postgres
  ip: 10.23.192.124
  port: 5433
  username: dpilot
  password: dpilot123

transforms:
  - source_table: users.students
    sink_table: users.students_backup
    projection: "id, name, age, class, score"
    incremental_field: id
    description: "学生表全量备份"
`;

const validJobWithFunctions = `source:
  type: postgres
  ip: 10.23.192.124
  port: 5433
  username: dpilot
  password: dpilot123

sink:
  type: doris
  ip: 10.23.250.85
  port: 9030
  username: mediaai_rw
  password: aiKimFPw1Qz1RTJw

transforms:
  - source_table: users.exam_scores
    sink_table: users.exam_scores_processed
    projection: "id, student_id, subject, calculate_final_score(score) as final_score"
    filter: "score >= 60"
    incremental_field: id
    incremental_order: ASC
    description: "考试成绩标准化处理"

workflow_functions:
  - name: calculate_final_score
    platform: dify
    appid: df5edd35-956d-4c50-920f-61cd1cc144d0
`;

describe('jobValidator', () => {
  describe('YAML 格式校验', () => {
    it('应该拒绝空内容', () => {
      const issues = validateJobContent('');
      expect(issues.length).toBeGreaterThan(0);
      expect(issues[0].code).toContain('job_content_required');
    });

    it('应该拒绝只有空白的内容', () => {
      const issues = validateJobContent('   \n  \t  ');
      expect(issues.length).toBeGreaterThan(0);
      expect(issues[0].code).toContain('job_content_required');
    });

    it('应该拒绝非法 YAML 格式', () => {
      const issues = validateJobContent('invalid: yaml: - bad');
      expect(issues.length).toBeGreaterThan(0);
      expect(issues[0].code).toContain('yaml_invalid');
    });
  });

  describe('基本字段校验', () => {
    it('应该拒绝缺少 source 的配置', () => {
      const yaml = `sink:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "*"
    incremental_field: id
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('source_required'))).toBe(true);
    });

    it('应该拒绝缺少 sink 的配置', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "*"
    incremental_field: id
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('sink_required'))).toBe(true);
    });

    it('应该拒绝缺少 transforms 的配置', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('transforms_required'))).toBe(true);
    });

    it('应该拒绝空 transforms 数组', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms: []
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('transforms_required'))).toBe(true);
    });
  });

  describe('数据源校验', () => {
    it('应该拒绝缺少 type 的 source', () => {
      const yaml = `source:
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "*"
    incremental_field: id
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('datasource_type_required'))).toBe(true);
    });

    it('应该拒绝无效的数据库类型', () => {
      const yaml = `source:
  type: oracle
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "*"
    incremental_field: id
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('datasource_type_invalid'))).toBe(true);
    });

    it('应该接受 mysql 类型', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "*"
    incremental_field: id
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('datasource_type_invalid') && i.params?.name === 'source')).toBe(false);
    });

    it('应该接受 postgres 类型', () => {
      const yaml = `source:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
sink:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "*"
    incremental_field: id
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('datasource_type_invalid'))).toBe(false);
    });

    it('应该接受 doris 类型', () => {
      const yaml = `source:
  type: doris
  ip: 1.2.3.4
  port: 9030
  username: test
  password: test
sink:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "*"
    incremental_field: id
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('datasource_type_invalid'))).toBe(false);
    });

    it('应该拒绝缺少 ip 的 source', () => {
      const yaml = `source:
  type: mysql
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "*"
    incremental_field: id
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('datasource_ip_required'))).toBe(true);
    });

    it('应该拒绝无效端口（0）', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 0
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "*"
    incremental_field: id
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('datasource_port_invalid'))).toBe(true);
    });

    it('应该拒绝无效端口（65536）', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 65536
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "*"
    incremental_field: id
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('datasource_port_invalid'))).toBe(true);
    });

    it('应该接受有效端口（3306）', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "*"
    incremental_field: id
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('datasource_port_invalid') && i.params?.name === 'source')).toBe(false);
    });

    it('应该拒绝缺少 username 的 source', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "*"
    incremental_field: id
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('datasource_username_required'))).toBe(true);
    });

    it('应该拒绝缺少 password 的 source', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: ""
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "*"
    incremental_field: id
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('datasource_password_required'))).toBe(true);
    });

    it('应该拒绝非法 source host 格式', () => {
      const yaml = `source:
  type: mysql
  ip: bad host!
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "*"
    incremental_field: id
    incremental_order: ASC
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('datasource_ip_invalid'))).toBe(true);
    });
  });

  describe('transforms 校验', () => {
    it('应该拒绝缺少 source_table 的 transform', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - sink_table: c.d
    projection: "*"
    incremental_field: id
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('transform_source_table_required'))).toBe(true);
    });

    it('应该拒绝缺少 sink_table 的 transform', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    projection: "*"
    incremental_field: id
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('transform_sink_table_required'))).toBe(true);
    });

    it('应该拒绝非法 source_table 格式', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: users.bad-table
    sink_table: c.d
    projection: "*"
    incremental_field: id
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('transform_source_table_invalid'))).toBe(true);
    });

    it('应该拒绝非法 sink_table 格式', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: target table
    projection: "*"
    incremental_field: id
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('transform_sink_table_invalid'))).toBe(true);
    });

    it('应该拒绝缺少 projection 的 transform', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    incremental_field: id
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('transform_projection_required'))).toBe(true);
    });

    it('应该拒绝未配置分页模式的 transform', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "*"
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('transform_paging_mode_required'))).toBe(true);
    });

    it('应该拒绝包含特殊字符的 incremental_field', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "*"
    incremental_field: id-with-dash
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('transform_incremental_invalid'))).toBe(true);
    });

    it('应该接受合法的 incremental_field（字母数字下划线）', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "*"
    incremental_field: user_id_123
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('transform_incremental_invalid'))).toBe(false);
    });

    it('应该拒绝包含特殊字符的 rownum_order_field', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "*"
    rownum_order_field: uuid!
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('transform_rownum_invalid'))).toBe(true);
    });

    it('应该接受 rownum_order_field 作为唯一分页模式', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "*"
    rownum_order_field: user_id
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('transform_paging_mode_required'))).toBe(false);
    });

    it('应该拒绝同时配置两种分页模式', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "*"
    incremental_field: id
    rownum_order_field: user_id
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('transform_paging_mode_conflict'))).toBe(true);
    });

    it('应该拒绝非法 incremental_order 枚举值', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "*"
    incremental_field: id
    incremental_order: SIDEWAYS
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('transform_incremental_order_invalid'))).toBe(true);
    });


    it('应该接受合法 incremental_order 枚举值', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "*"
    incremental_field: id
    incremental_order: DESC
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('transform_incremental_order_invalid'))).toBe(false);
    });
  });

  describe('workflow_functions 校验', () => {
    it('应该拒绝缺少 name 的 workflow function', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "*"
    incremental_field: id
workflow_functions:
  - platform: dify
    appid: test-app-id
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('workflow_name_required'))).toBe(true);
    });

    it('应该拒绝非法 workflow function name', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "*"
    incremental_field: id
workflow_functions:
  - name: math-add
    platform: dify
    appid: test-app-id
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('workflow_name_invalid'))).toBe(true);
    });

    it('应该拒绝重复 workflow function name', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "*, math_add(score) as mapped_score"
    incremental_field: id
workflow_functions:
  - name: math_add
    platform: dify
    appid: test-app-id-1
  - name: math_add
    platform: n8n
    appid: test-app-id-2
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('workflow_name_duplicate'))).toBe(true);
    });

    it('应该拒绝缺少 platform 的 workflow function', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "*"
    incremental_field: id
workflow_functions:
  - name: my_func
    appid: test-app-id
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('workflow_platform_required'))).toBe(true);
    });

    it('应该拒绝无效的 platform 值', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "*"
    incremental_field: id
workflow_functions:
  - name: my_func
    platform: invalid
    appid: test-app-id
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('workflow_platform_invalid'))).toBe(true);
    });

    it('应该接受 dify platform', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "*"
    incremental_field: id
workflow_functions:
  - name: my_func
    platform: dify
    appid: test-app-id
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('workflow_platform_invalid'))).toBe(false);
    });

    it('应该接受 n8n platform', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "*"
    incremental_field: id
workflow_functions:
  - name: my_func
    platform: n8n
    appid: test-app-id
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('workflow_platform_invalid'))).toBe(false);
    });

    it('应该接受 dpilot platform', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "*"
    incremental_field: id
workflow_functions:
  - name: my_func
    platform: dpilot
    appid: test-app-id
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('workflow_platform_invalid'))).toBe(false);
    });

    it('应该拒绝缺少 appid 的 workflow function', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "*"
    incremental_field: id
workflow_functions:
  - name: my_func
    platform: dify
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('workflow_appid_required'))).toBe(true);
    });
  });

  describe('projection 函数引用校验', () => {
    it('应该拒绝引用未定义的函数（当 workflow_functions 存在时）', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "id, undefined_func(score) as new_score"
    incremental_field: id
workflow_functions:
  - name: some_other_func
    platform: dify
    appid: test-app-id
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('projection_function_undefined'))).toBe(true);
    });

    it('应该接受引用已定义的函数', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "id, my_func(score) as new_score"
    incremental_field: id
workflow_functions:
  - name: my_func
    platform: dify
    appid: test-app-id
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('projection_function_undefined'))).toBe(false);
    });

    it('应该正确处理多个函数引用', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "id, func1(score), func2(score) as s2"
    incremental_field: id
workflow_functions:
  - name: func1
    platform: dify
    appid: test-app-id-1
  - name: func2
    platform: n8n
    appid: test-app-id-2
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('projection_function_undefined'))).toBe(false);
    });
  });

  describe('projection 语法校验', () => {
    it('应该拒绝非法字段名', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "id, user-name, score"
    incremental_field: id
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('projection_field_invalid'))).toBe(true);
    });

    it('应该拒绝非法别名', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "my_func(score) as score-result"
    incremental_field: id
workflow_functions:
  - name: my_func
    platform: dify
    appid: test-app-id
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('projection_alias_invalid'))).toBe(true);
    });

    it('应该要求函数调用必须带别名', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "id, my_func(score)"
    incremental_field: id
workflow_functions:
  - name: my_func
    platform: dify
    appid: test-app-id
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('projection_function_alias_required'))).toBe(true);
    });

    it('应该拒绝括号不匹配的函数项', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "id, my_func(score as new_score"
    incremental_field: id
workflow_functions:
  - name: my_func
    platform: dify
    appid: test-app-id
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('projection_item_invalid'))).toBe(true);
    });

    it('应该拒绝空函数参数', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "my_func() as new_score"
    incremental_field: id
workflow_functions:
  - name: my_func
    platform: dify
    appid: test-app-id
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('projection_function_arg_required'))).toBe(true);
    });

    it('应该拒绝非法函数参数字段名', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "my_func(user-score) as new_score"
    incremental_field: id
workflow_functions:
  - name: my_func
    platform: dify
    appid: test-app-id
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('projection_field_invalid'))).toBe(true);
    });

    it('应该拒绝逗号之间的空项', () => {
      const yaml = `source:
  type: mysql
  ip: 1.2.3.4
  port: 3306
  username: test
  password: test
sink:
  type: postgres
  ip: 1.2.3.4
  port: 5432
  username: test
  password: test
transforms:
  - source_table: a.b
    sink_table: c.d
    projection: "id,,score"
    incremental_field: id
`;
      const issues = validateJobContent(yaml);
      expect(issues.some(i => i.code?.includes('projection_item_invalid'))).toBe(true);
    });
  });

  describe('完整示例验证', () => {
    it('应该通过文档中的完整示例 1', () => {
      const issues = validateJobContent(validJobYaml);
      expect(issues).toEqual([]);
    });

    it('应该通过文档中的带函数的完整示例', () => {
      const issues = validateJobContent(validJobWithFunctions);
      expect(issues).toEqual([]);
    });
  });
});
