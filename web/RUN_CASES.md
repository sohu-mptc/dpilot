# 验证前端 validator（读取 testdata/job-validation/invalid/*.yaml）
cd web
npm test -- --run
npm run test:cases:validator


# 验证所有 job.yaml
cd /Users/lennydou/gocodes/src/github.com/sohu-mptc/dpilot/web
E2E_BASE_URL=http://10.23.192.124:3000 E2E_USERNAME=admin E2E_PASSWORD=admin123 npm run test:e2e:job-cases
