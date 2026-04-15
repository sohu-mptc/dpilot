import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import React from 'react';

const { mockNavigate, mockMessageSuccess, mockMessageError } = vi.hoisted(() => ({
  mockNavigate: vi.fn(),
  mockMessageSuccess: vi.fn(),
  mockMessageError: vi.fn()
}));

vi.mock('react-router-dom', () => ({
  useNavigate: () => mockNavigate
}));

vi.mock('react-i18next', () => ({
  useTranslation: () => ({ t: (key) => key })
}));

vi.mock('../services/auth', () => ({
  getLoginMeta: vi.fn(),
  login: vi.fn()
}));

vi.mock('../theme', () => ({
  useTheme: () => ({
    language: 'zh-CN',
    changeLanguage: vi.fn(),
    supportedLanguages: {
      zh: { value: 'zh-CN', icon: '🇨🇳', label: '简体中文' },
      en: { value: 'en-US', icon: '🇺🇸', label: 'English' }
    }
  })
}));

vi.mock('antd', async () => {
  const actual = await vi.importActual('antd');
  return {
    ...actual,
    App: {
      useApp: () => ({
        message: {
          success: mockMessageSuccess,
          error: mockMessageError
        }
      })
    }
  };
});

import Login from './Login';
import { getLoginMeta, login } from '../services/auth';

describe('Login', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    localStorage.clear();
    getLoginMeta.mockResolvedValue({ show_default_admin_hint: false });
  });

  it('登录成功时应覆盖旧的 current_team', async () => {
    localStorage.setItem('current_team', 'admin_team');
    login.mockResolvedValue({
      token: 'token-1',
      user: {
        username: 'user_a',
        must_change_password: false,
        teams: [
          { name: 'team_a', title: 'Team A' },
          { name: 'team_b', title: 'Team B' },
        ],
      },
    });

    render(<Login />);

    fireEvent.change(screen.getByPlaceholderText('username'), { target: { value: 'user_a' } });
    fireEvent.change(screen.getByPlaceholderText('password'), { target: { value: 'secret123' } });
    fireEvent.click(screen.getByRole('button', { name: 'login' }));

    await waitFor(() => {
      expect(login).toHaveBeenCalledWith('user_a', 'secret123');
    });

    expect(localStorage.getItem('current_team')).toBe('team_a');
    expect(localStorage.getItem('token')).toBe('token-1');
    expect(mockMessageSuccess).toHaveBeenCalledWith('loginSuccess');
    expect(mockNavigate).toHaveBeenCalledWith('/');
  });
});
