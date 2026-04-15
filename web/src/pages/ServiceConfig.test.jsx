import React from 'react';
import { beforeAll, beforeEach, describe, expect, it, vi } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import ServiceConfig from './ServiceConfig';

const { mockMessageSuccess, mockMessageError } = vi.hoisted(() => ({
  mockMessageSuccess: vi.fn(),
  mockMessageError: vi.fn(),
}));

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key, params) => {
      if (key === 'saveConfigSuccess') {
        return `${params.platform}配置保存成功`;
      }
      return key;
    },
  }),
}));

vi.mock('../services/config', () => ({
  getDifyConfig: vi.fn(),
  saveDifyConfig: vi.fn(),
  testDifyConnection: vi.fn(),
  getN8NConfig: vi.fn(),
  saveN8NConfig: vi.fn(),
  testN8NConnection: vi.fn(),
  getDPilotDBConfig: vi.fn(),
}));

vi.mock('antd', async () => {
  const actual = await vi.importActual('antd');
  return {
    ...actual,
    message: {
      success: mockMessageSuccess,
      error: mockMessageError,
    },
  };
});

import {
  getDifyConfig,
  saveDifyConfig,
  testDifyConnection,
  getN8NConfig,
  saveN8NConfig,
  testN8NConnection,
  getDPilotDBConfig,
} from '../services/config';

beforeAll(() => {
  global.ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  };
  window.matchMedia = window.matchMedia || function matchMedia() {
    return {
      matches: false,
      addListener: () => {},
      removeListener: () => {},
      addEventListener: () => {},
      removeEventListener: () => {},
      dispatchEvent: () => false,
    };
  };
});

describe('ServiceConfig', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    localStorage.clear();
    localStorage.setItem('user', JSON.stringify({
      id: 1,
      username: 'admin',
      role: 'sys_admin',
    }));
    getDifyConfig.mockResolvedValue({ data: null });
    getN8NConfig.mockResolvedValue({ data: null });
    getDPilotDBConfig.mockResolvedValue({
      data: {
        type: 'postgres',
        host: '127.0.0.1',
        port: 5432,
        user: 'postgres',
        password: '******',
        connect_timeout: 5,
        ssl_mode: 'disable',
      },
    });
    saveN8NConfig.mockResolvedValue({});
    testN8NConnection.mockResolvedValue({});
    saveDifyConfig.mockResolvedValue({});
    testDifyConnection.mockResolvedValue({});
  });

  it('应该在初始化时加载三类配置', async () => {
    render(<ServiceConfig />);

    await waitFor(() => {
      expect(getDifyConfig).toHaveBeenCalledTimes(1);
      expect(getN8NConfig).toHaveBeenCalledTimes(1);
      expect(getDPilotDBConfig).toHaveBeenCalledTimes(1);
    }, { timeout: 15000 });
  }, 20000);

  it('应该在 N8N 页签保存配置', async () => {
    const user = userEvent.setup();
    render(<ServiceConfig />);

    await user.click(screen.getByText('n8nConfig'));
    const urlInput = await screen.findByPlaceholderText('https://example.com');
    await user.type(urlInput, 'https://n8n.example.com');
    await user.click(screen.getByRole('button', { name: /saveConfig/i }));

    await waitFor(() => {
      expect(saveN8NConfig).toHaveBeenCalledWith({ platform_url: 'https://n8n.example.com' });
      expect(mockMessageSuccess).toHaveBeenCalledWith('N8N配置保存成功');
    }, { timeout: 15000 });
  }, 20000);

  it('应该在 N8N 页签测试连接', async () => {
    const user = userEvent.setup();
    render(<ServiceConfig />);

    await user.click(screen.getByText('n8nConfig'));
    const urlInput = await screen.findByPlaceholderText('https://example.com');
    await user.type(urlInput, 'https://n8n.example.com');
    await user.click(screen.getByRole('button', { name: /testConnection/i }));

    await waitFor(() => {
      expect(testN8NConnection).toHaveBeenCalledWith({ platform_url: 'https://n8n.example.com' });
      expect(mockMessageSuccess).toHaveBeenCalledWith('testConnectionSuccess');
    }, { timeout: 15000 });
  }, 20000);

  it('应该在 N8N 保存失败时展示后端错误', async () => {
    const user = userEvent.setup();
    saveN8NConfig.mockRejectedValue({
      response: {
        data: {
          error: '平台URL不可达',
        },
      },
    });

    render(<ServiceConfig />);

    await user.click(screen.getByText('n8nConfig'));
    const urlInput = await screen.findByPlaceholderText('https://example.com');
    await user.type(urlInput, 'https://n8n.example.com');
    await user.click(screen.getByRole('button', { name: /saveConfig/i }));

    await waitFor(() => {
      expect(mockMessageError).toHaveBeenCalledWith('平台URL不可达');
    }, { timeout: 15000 });
  }, 20000);

  it('应该阻止非法 URL 的 N8N 保存请求', async () => {
    const user = userEvent.setup();
    render(<ServiceConfig />);

    await user.click(screen.getByText('n8nConfig'));
    const urlInput = await screen.findByPlaceholderText('https://example.com');
    await user.type(urlInput, 'localhost:5678');
    await user.click(screen.getByRole('button', { name: /saveConfig/i }));

    await waitFor(() => {
      expect(saveN8NConfig).not.toHaveBeenCalled();
    }, { timeout: 15000 });
    expect(screen.getByText('invalidPlatformUrl')).toBeInTheDocument();
  }, 20000);

  it('应该在 Dify 保存时转换端口并保留占位密码', async () => {
    const user = userEvent.setup();
    getDifyConfig.mockResolvedValue({
      data: {
        platform_url: 'https://dify.example.com',
        db_datasource: 'postgres',
        db_host: '127.0.0.1',
        db_port: 5432,
        db_user: 'postgres',
        db_password: '******',
      },
    });

    render(<ServiceConfig />);

    await user.click(screen.getByText('difyConfig'));
    await screen.findByDisplayValue('https://dify.example.com');
    await user.click(screen.getByRole('button', { name: /saveConfig/i }));

    await waitFor(() => {
      expect(saveDifyConfig).toHaveBeenCalledWith({
        platform_url: 'https://dify.example.com',
        db_datasource: 'postgres',
        db_host: '127.0.0.1',
        db_port: 5432,
        db_user: 'postgres',
        db_password: '******',
      });
    }, { timeout: 15000 });
  }, 20000);

  it('应该在 Dify 测试连接失败时展示后端错误', async () => {
    const user = userEvent.setup();
    getDifyConfig.mockResolvedValue({
      data: {
        platform_url: 'https://dify.example.com',
        db_datasource: 'postgres',
        db_host: '127.0.0.1',
        db_port: 5432,
        db_user: 'postgres',
        db_password: '******',
      },
    });
    testDifyConnection.mockRejectedValue({
      response: {
        data: {
          error: 'Dify数据库连接失败',
        },
      },
    });

    render(<ServiceConfig />);

    await user.click(screen.getByText('difyConfig'));
    await screen.findByDisplayValue('https://dify.example.com');
    await user.click(screen.getByRole('button', { name: /testConnection/i }));

    await waitFor(() => {
      expect(mockMessageError).toHaveBeenCalledWith('Dify数据库连接失败');
    }, { timeout: 15000 });
  }, 20000);

  it('非 sys_admin 用户应只能查看配置而不能编辑或保存', async () => {
    const user = userEvent.setup();
    localStorage.setItem('user', JSON.stringify({
      id: 2,
      username: 'dev_u1',
      role: 'user',
    }));
    getDifyConfig.mockResolvedValue({
      data: {
        platform_url: 'https://example.com',
        db_datasource: 'postgres',
        db_host: '127.0.0.1',
        db_port: 5432,
        db_user: 'postgres',
      },
    });

    render(<ServiceConfig />);

    await user.click(screen.getByText('n8nConfig'));
    const urlInput = await screen.findByPlaceholderText('https://example.com');
    expect(urlInput).toHaveAttribute('readonly');
    expect(screen.getByRole('button', { name: /saveConfig/i })).toBeDisabled();
    expect(screen.getByRole('button', { name: /testConnection/i })).toBeDisabled();

    await user.click(screen.getByText('difyConfig'));
    const difyUrlInput = await screen.findByDisplayValue('https://example.com');
    expect(difyUrlInput).toHaveAttribute('readonly');
    expect(screen.getByRole('button', { name: /saveConfig/i })).toBeDisabled();
    expect(screen.getByRole('button', { name: /testConnection/i })).toBeDisabled();
  }, 20000);
});
