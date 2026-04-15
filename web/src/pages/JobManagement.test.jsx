import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, waitFor } from '@testing-library/react';
import React from 'react';

const { mockMessageSuccess, mockMessageError } = vi.hoisted(() => ({
  mockMessageSuccess: vi.fn(),
  mockMessageError: vi.fn()
}));

vi.mock('react-router-dom', () => ({
  useNavigate: vi.fn()
}));

vi.mock('react-i18next', async (importOriginal) => {
  const actual = await importOriginal();
  return {
    ...actual,
    useTranslation: () => ({ t: (key) => key })
  };
});

vi.mock('../services/job', () => ({
  getJobs: vi.fn(),
  createJob: vi.fn(),
  updateJob: vi.fn(),
  deleteJob: vi.fn(),
  batchDeleteJobs: vi.fn(),
  updateJobStatus: vi.fn()
}));

vi.mock('../theme', () => ({
  useTheme: () => ({})
}));

vi.mock('antd', async () => {
  const actual = await vi.importActual('antd');
  return {
    ...actual,
    message: {
      success: mockMessageSuccess,
      error: mockMessageError,
      warning: vi.fn()
    },
    App: {
      useApp: () => ({
        message: {
          success: mockMessageSuccess,
          error: mockMessageError
        },
        modal: {
          confirm: vi.fn()
        }
      })
    }
  };
});

import JobManagement from './JobManagement';
import { getJobs } from '../services/job';

describe('JobManagement', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    localStorage.clear();
  });

  it('普通用户遇到非法 current_team 且无作业时应回退到本人团队并正常加载空列表', async () => {
    localStorage.setItem('user', JSON.stringify({
      role: 'user',
      teams: [
        { name: 'team_a', title: 'Team A', team_role: 'team_member' },
      ],
    }));
    localStorage.setItem('current_team', 'admin_team');

    getJobs.mockResolvedValue({
      data: [],
      pagination: {
        page: 1,
        page_size: 10,
        total: 0
      }
    });

    render(<JobManagement />);

    await waitFor(() => {
      expect(getJobs).toHaveBeenCalledWith(1, 10, null);
    });

    expect(getJobs).toHaveBeenCalledTimes(1);
    expect(localStorage.getItem('current_team')).toBe('team_a');
    expect(mockMessageError).not.toHaveBeenCalled();
  });
});
