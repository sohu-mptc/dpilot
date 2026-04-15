import api from '../utils/request';

// Get Dify config
export const getDifyConfig = () => {
  return api.get('/config/dify');
};

// Save Dify config
export const saveDifyConfig = (config) => {
  return api.post('/config/dify', config);
};

// Test Dify connection
export const testDifyConnection = (config) => {
  return api.post('/config/dify/test', config);
};

// Get N8N config
export const getN8NConfig = () => {
  return api.get('/config/n8n');
};

// Save N8N config
export const saveN8NConfig = (config) => {
  return api.post('/config/n8n', config);
};

// Test N8N connection
export const testN8NConnection = (config) => {
  return api.post('/config/n8n/test', config);
};

// Get DPilot database config
export const getDPilotDBConfig = () => {
  return api.get('/config/dpilotdb');
};
