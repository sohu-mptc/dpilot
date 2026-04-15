import { beforeEach, describe, expect, it, vi } from 'vitest';
import {
  getDifyConfig,
  saveDifyConfig,
  testDifyConnection,
  getN8NConfig,
  saveN8NConfig,
  testN8NConnection,
  getDPilotDBConfig,
} from './config';

vi.mock('../utils/request', () => ({
  default: {
    get: vi.fn(),
    post: vi.fn(),
  },
}));

import api from '../utils/request';

describe('config services', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('应该获取 Dify 配置', async () => {
    api.get.mockResolvedValue({ data: null });
    await getDifyConfig();
    expect(api.get).toHaveBeenCalledWith('/config/dify');
  });

  it('应该保存 Dify 配置', async () => {
    const payload = { platform_url: 'https://dify.example.com' };
    api.post.mockResolvedValue({ message: 'ok' });
    await saveDifyConfig(payload);
    expect(api.post).toHaveBeenCalledWith('/config/dify', payload);
  });

  it('应该测试 Dify 连接', async () => {
    const payload = { platform_url: 'https://dify.example.com' };
    api.post.mockResolvedValue({ message: 'ok' });
    await testDifyConnection(payload);
    expect(api.post).toHaveBeenCalledWith('/config/dify/test', payload);
  });

  it('应该获取 N8N 配置', async () => {
    api.get.mockResolvedValue({ data: null });
    await getN8NConfig();
    expect(api.get).toHaveBeenCalledWith('/config/n8n');
  });

  it('应该保存 N8N 配置', async () => {
    const payload = { platform_url: 'https://n8n.example.com' };
    api.post.mockResolvedValue({ message: 'ok' });
    await saveN8NConfig(payload);
    expect(api.post).toHaveBeenCalledWith('/config/n8n', payload);
  });

  it('应该测试 N8N 连接', async () => {
    const payload = { platform_url: 'https://n8n.example.com' };
    api.post.mockResolvedValue({ message: 'ok' });
    await testN8NConnection(payload);
    expect(api.post).toHaveBeenCalledWith('/config/n8n/test', payload);
  });

  it('应该获取 DPilot 数据库配置', async () => {
    api.get.mockResolvedValue({ data: null });
    await getDPilotDBConfig();
    expect(api.get).toHaveBeenCalledWith('/config/dpilotdb');
  });
});
