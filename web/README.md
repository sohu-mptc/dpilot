# Web Portal

`web/` 是 DPILOT 的前端管理界面，负责作业管理、作业跟踪、平台配置、团队管理、用户管理和认证相关页面。

English version: [`README_EN.md`](README_EN.md)

项目级介绍、部署方式和产品文档请看上级目录 [`../README.md`](../README.md) 与 [`../docs/docs/`](../docs/docs/)。

## 技术栈

- React 18
- Vite
- Ant Design
- Axios
- React Router
- i18next

## 目录结构

```text
web/
├── src/
│   ├── pages/         # 页面与路由入口
│   ├── services/      # API 请求封装
│   ├── locales/       # 国际化资源
│   ├── utils/         # 通用工具
│   ├── App.jsx
│   └── main.jsx
├── public/
├── package.json
└── vite.config.js
```

## 本地开发

```bash
cd web
npm install
npm run dev
```

默认使用 Vite 开发服务器启动。若后端地址不是默认值，可通过环境变量 `VITE_API_BASE_URL` 配置。

## 批量验证异常 YAML

`testdata/job-validation/invalid/*.yaml` 可以通过两层自动化验证“作业管理 -> 新建作业”的拦截行为。

前端校验批跑：

```bash
cd web
npm run test:cases:validator
```

这会直接批量调用 `validateJobContent()`，要求 `01-17` 在提交前就被前端拦截，并记录 `18+` 的当前行为。

浏览器级提交流程：

```bash
cd /Users/lennydou/gocodes/src/github.com/sohu-mptc/dpilot/web
npm run test:e2e:install
E2E_BASE_URL=http://127.0.0.1:5173 E2E_USERNAME=<username> E2E_PASSWORD=<password> npm run test:e2e:job-cases
```

这会真实登录 web，进入“作业管理 -> 新建作业”，依次提交 `testdata/job-validation/invalid/*.yaml` 并输出汇总表：

- `01-18` 若未被拦截则测试失败
- `19+` 仅记录实际行为，不作为失败条件

注意：

- 如果你已经在 `web/` 目录里，就不要再执行一次 `cd web`
- `E2E_BASE_URL=...` 这类写法要和 `npm run ...` 放在同一行，单独一行只是在当前 shell 设置变量，不会自动执行测试
- 首次运行 Playwright 或版本升级后，必须先执行 `npm run test:e2e:install`
- 运行 E2E 前需先启动前端和后端服务，并确保测试账号可访问“作业管理”页面

## 构建

```bash
cd web
npm run build
npm run preview
```

构建产物输出到 `web/dist/`。根目录 [`../package.sh`](../package.sh) 打包时会直接使用该目录。

## 开发关注点

- 页面逻辑主要位于 `src/pages/`
- 接口请求统一收敛在 `src/services/`
- 多语言资源位于 `src/locales/`
- 如需联调接口，请先确认后端服务和 `VITE_API_BASE_URL` 配置一致
