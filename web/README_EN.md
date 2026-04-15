# Web Portal

`web/` is the DPILOT frontend management portal. It provides pages for job management, job tracking, platform configuration, team management, user management, and authentication-related flows.

Chinese version: [`README.md`](README.md)

For project-level introduction, deployment instructions, and product documentation, see [`../README.md`](../README.md) and [`../docs/docs/en/`](../docs/docs/en/).

## Tech Stack

- React 18
- Vite
- Ant Design
- Axios
- React Router
- i18next

## Directory Structure

```text
web/
├── src/
│   ├── pages/         # Pages and route entry points
│   ├── services/      # API request wrappers
│   ├── locales/       # i18n resources
│   ├── utils/         # Shared utilities
│   ├── App.jsx
│   └── main.jsx
├── public/
├── package.json
└── vite.config.js
```

## Local Development

```bash
cd web
npm install
npm run dev
```

The frontend runs on the Vite dev server by default. If the backend is not using the default address, configure `VITE_API_BASE_URL` accordingly.

## Build

```bash
cd web
npm run build
npm run preview
```

Build artifacts are generated under `web/dist/`. The root-level [`../package.sh`](../package.sh) script uses that directory during packaging.

## Development Notes

- Page logic is mainly located in `src/pages/`
- API calls are centralized in `src/services/`
- Localization resources live in `src/locales/`
- Before frontend-backend integration testing, confirm that the backend service and `VITE_API_BASE_URL` are aligned
