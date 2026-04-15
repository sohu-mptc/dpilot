#!/bin/bash

cd web
E2E_BASE_URL=http://localhost:3000
E2E_USERNAME=admin
E2E_PASSWORD=admin123
npm run test:e2e:job-cases
