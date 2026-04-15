import { defineConfig } from 'vitepress'

const zhNav = [
  { text: '首页', link: '/zh/' },
  { text: '快速开始', link: '/zh/guide/getting-started' },
  { text: '用户手册', link: '/zh/user-manual/introduction' },
  { text: 'API 参考', link: '/zh/api-reference/jobs/overview' }
]

const enNav = [
  { text: 'Home', link: '/' },
  { text: 'Guide', link: '/guide/getting-started' },
  { text: 'User Manual', link: '/user-manual/introduction' },
  { text: 'API Reference', link: '/api-reference/jobs/overview' }
]

const zhSidebar = {
  '/zh/guide/': [
    {
      text: '快速开始',
      items: [
        { text: '什么是 DPILOT', link: '/zh/guide/what-is-dpilot' },
        { text: '部署安装', link: '/zh/guide/getting-started' },
        { text: '快速实战示例', link: '/zh/guide/quick-example' },
        {
          text: '核心概念',
          link: '/zh/guide/core-concepts',
          items: [
            { text: '工作流执行引擎', link: '/zh/guide/core-concepts/workflow-engine' },
            { text: '工作流函数', link: '/zh/guide/core-concepts/workflow-functions' },
            { text: '作业', link: '/zh/guide/core-concepts/job' },
            { text: '数据流向', link: '/zh/guide/core-concepts/data-flow' }
          ]
        }
      ]
    }
  ],
  '/zh/user-manual/': [
    {
      text: '开始使用',
      items: [
        { text: '简介', link: '/zh/user-manual/introduction' },
        { text: '安装部署', link: '/zh/user-manual/installation' },
        { text: '配置指南', link: '/zh/user-manual/configuration' }
      ]
    },
    {
      text: '用户场景',
      items: [
        { text: '场景总览', link: '/zh/user-manual/cases/overview' },
        { text: '跨库数据同步与结构化处理', link: '/zh/user-manual/cases/data-sync' },
        { text: 'AI 工作流增强的内容处理', link: '/zh/user-manual/cases/ai-enhanced-processing' },
        { text: '批处理与持续增量作业', link: '/zh/user-manual/cases/batch-and-incremental-jobs' },
        { text: '团队协作与平台治理', link: '/zh/user-manual/cases/team-collaboration-governance' }
      ]
    },
    {
      text: '核心操作',
      items: [
        { text: '平台配置', link: '/zh/user-manual/features/platform-config' },
        {
          text: '构建AI工作流',
          items: [
            { text: 'N8N工作流', link: '/zh/user-manual/build-ai-workflows/n8n-workflow' },
            { text: 'Dify工作流', link: '/zh/user-manual/build-ai-workflows/dify-workflow' },
            {
              text: 'DPilot工作流',
              link: '/zh/user-manual/build-ai-workflows/dpilot-workflow',
              items: [
                { text: '如何选择Dify和DPilot', link: '/zh/user-manual/build-ai-workflows/choose-dify-or-dpilot' }
              ]
            }
          ]
        },
        {
          text: '作业与运行',
          items: [
            { text: 'Job 配置文件', link: '/zh/user-manual/features/job-structure' },
            { text: '作业管理', link: '/zh/user-manual/features/job-management' },
            { text: '作业运行原理', link: '/zh/user-manual/features/job-running-principles' }
          ]
        },
        {
          text: '组织与权限',
          items: [
            { text: '团队管理', link: '/zh/user-manual/features/team-management' },
            { text: '用户管理', link: '/zh/user-manual/features/user-management' },
            { text: '作业隔离', link: '/zh/user-manual/features/job-isolation' }
          ]
        }
      ]
    }
  ],
  '/zh/api-reference/': [
    {
      text: 'API 参考',
      items: [
        { text: '作业 API 概览', link: '/zh/api-reference/jobs/overview' },
        { text: '作业管理 API', link: '/zh/api-reference/jobs/management' },
        { text: '作业运行控制 API', link: '/zh/api-reference/jobs/lifecycle' },
        { text: '作业执行进度 API', link: '/zh/api-reference/jobs/progress' }
      ]
    }
  ]
}

const enSidebar = {
  '/guide/': [
    {
      text: 'Guide',
      items: [
        { text: 'What is DPILOT', link: '/guide/what-is-dpilot' },
        { text: 'Installation', link: '/guide/getting-started' },
        { text: 'Quick Example', link: '/guide/quick-example' },
        {
          text: 'Core Concepts',
          link: '/guide/core-concepts',
          items: [
            { text: 'Workflow Engine', link: '/guide/core-concepts/workflow-engine' },
            { text: 'Workflow Functions', link: '/guide/core-concepts/workflow-functions' },
            { text: 'Job', link: '/guide/core-concepts/job' },
            { text: 'Data Flow', link: '/guide/core-concepts/data-flow' }
          ]
        }
      ]
    }
  ],
  '/user-manual/': [
    {
      text: 'Getting Started',
      items: [
        { text: 'Introduction', link: '/user-manual/introduction' },
        { text: 'Installation', link: '/user-manual/installation' },
        { text: 'Configuration', link: '/user-manual/configuration' }
      ]
    },
    {
      text: 'Use Cases',
      items: [
        { text: 'Overview', link: '/user-manual/cases/overview' },
        { text: 'Cross-Database Sync and Structuring', link: '/user-manual/cases/data-sync' },
        { text: 'AI-Enhanced Content Processing', link: '/user-manual/cases/ai-enhanced-processing' },
        { text: 'Batch and Incremental Jobs', link: '/user-manual/cases/batch-and-incremental-jobs' },
        { text: 'Team Collaboration and Governance', link: '/user-manual/cases/team-collaboration-governance' }
      ]
    },
    {
      text: 'Core Operations',
      items: [
        { text: 'Platform Configuration', link: '/user-manual/features/platform-config' },
        {
          text: 'Build AI Workflows',
          items: [
            { text: 'N8N Workflow', link: '/user-manual/build-ai-workflows/n8n-workflow' },
            { text: 'Dify Workflow', link: '/user-manual/build-ai-workflows/dify-workflow' },
            {
              text: 'DPilot Workflow',
              link: '/user-manual/build-ai-workflows/dpilot-workflow',
              items: [
                { text: 'Choose Dify or DPilot', link: '/user-manual/build-ai-workflows/choose-dify-or-dpilot' }
              ]
            }
          ]
        },
        {
          text: 'Jobs and Execution',
          items: [
            { text: 'Job Configuration File', link: '/user-manual/features/job-structure' },
            { text: 'Job Management', link: '/user-manual/features/job-management' },
            { text: 'Job Runtime Principles', link: '/user-manual/features/job-running-principles' }
          ]
        },
        {
          text: 'Organization and Permissions',
          items: [
            { text: 'Team Management', link: '/user-manual/features/team-management' },
            { text: 'User Management', link: '/user-manual/features/user-management' },
            { text: 'Job Isolation', link: '/user-manual/features/job-isolation' }
          ]
        }
      ]
    }
  ],
  '/api-reference/': [
    {
      text: 'API Reference',
      items: [
        { text: 'Jobs API Overview', link: '/api-reference/jobs/overview' },
        { text: 'Jobs Management API', link: '/api-reference/jobs/management' },
        { text: 'Jobs Lifecycle API', link: '/api-reference/jobs/lifecycle' },
        { text: 'Jobs Progress API', link: '/api-reference/jobs/progress' }
      ]
    }
  ]
}

export default defineConfig({
  title: 'DPILOT',
  description: 'DPILOT - AI data processing platform',
  lang: 'en-US',
  cleanUrls: true,
  ignoreDeadLinks: true,
  locales: {
    root: {
      label: 'English',
      lang: 'en-US',
      title: 'DPILOT',
      description: 'DPILOT - AI data processing platform',
      themeConfig: {
        nav: enNav,
        sidebar: enSidebar,
        outlineTitle: 'On this page',
        docFooter: {
          prev: 'Previous page',
          next: 'Next page'
        },
        lastUpdatedText: 'Last updated'
      }
    },
    zh: {
      label: '简体中文',
      lang: 'zh-CN',
      title: 'DPILOT',
      description: 'DPILOT - 智能数据处理平台',
      themeConfig: {
        nav: zhNav,
        sidebar: zhSidebar,
        outlineTitle: '本页目录',
        docFooter: {
          prev: '上一页',
          next: '下一页'
        },
        lastUpdatedText: '最后更新'
      }
    }
  },
  themeConfig: {
    socialLinks: [{ icon: 'github', link: 'https://github.com/sohu-mptc/dpilot' }],
    search: {
      provider: 'local'
    },
    outline: {
      level: [2, 3]
    }
  }
})
