import React from 'react';
import { beforeAll, beforeEach, describe, expect, it, vi } from 'vitest';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import TeamManagement from './TeamManagement';

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key) => key,
  }),
}));

vi.mock('../services/team', () => ({
  getAllTeams: vi.fn(),
  createTeam: vi.fn(),
  updateTeam: vi.fn(),
  deleteTeam: vi.fn(),
}));

vi.mock('../services/auth', () => ({
  createUser: vi.fn(),
  getAllUsers: vi.fn(),
  updateUserRoleInTeam: vi.fn(),
}));

const { mockMessageSuccess, mockMessageError } = vi.hoisted(() => ({
  mockMessageSuccess: vi.fn(),
  mockMessageError: vi.fn(),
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

import { getAllTeams } from '../services/team';
import { createUser, getAllUsers, updateUserRoleInTeam } from '../services/auth';

beforeAll(() => {
  global.ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  };
  window.getComputedStyle = vi.fn().mockImplementation(() => ({
    getPropertyValue: () => '',
  }));
});

describe('TeamManagement', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    localStorage.clear();
    localStorage.setItem('current_team', 'admin_team');
    localStorage.setItem('user', JSON.stringify({
      id: 1,
      username: 'admin',
      role: 'sys_admin',
      teams: [{ name: 'admin_team', title: 'Admin Team', team_role: 'team_admin' }],
    }));

    getAllTeams.mockResolvedValue({
      data: [
        { id: 1, name: 'team_a', title: 'Team A', created_at: '2026-04-03T10:00:00Z' },
      ],
    });
    getAllUsers.mockResolvedValue([]);
    createUser.mockResolvedValue({});
    updateUserRoleInTeam.mockResolvedValue({});
  });

  it('创建用户时勾选 team_admin 会传递 is_team_admin=true', async () => {
    render(<TeamManagement />);

    fireEvent.click((await screen.findByText('newUser')).closest('button'));

    fireEvent.change(screen.getByLabelText('username'), {
      target: { value: 'alice' },
    });
    fireEvent.change(screen.getByLabelText('password'), {
      target: { value: 'secret123' },
    });

    fireEvent.mouseDown(screen.getByLabelText('teams'));
    const teamOptions = await screen.findAllByText('Team A');
    fireEvent.click(teamOptions[teamOptions.length - 1]);

    fireEvent.click(screen.getByRole('checkbox', { name: 'joinAsTeamAdmin' }));
    fireEvent.click(screen.getByRole('button', { name: 'confirm' }));

    await waitFor(() => {
      expect(createUser).toHaveBeenCalledWith({
        username: 'alice',
        password: 'secret123',
        email: undefined,
        team_names: ['team_a'],
        is_team_admin: true,
      });
    });
  });

  it('成员人数弹窗会标记 team_admin', async () => {
    getAllUsers.mockResolvedValue([
      {
        id: 11,
        username: 'owner',
        email: 'owner@example.com',
        created_at: '2026-04-03T10:00:00Z',
        teams: [{ name: 'team_a', title: 'Team A', team_role: 'team_admin' }],
      },
      {
        id: 12,
        username: 'member',
        email: 'member@example.com',
        created_at: '2026-04-03T10:00:00Z',
        teams: [{ name: 'team_a', title: 'Team A', team_role: 'team_member' }],
      },
    ]);

    render(<TeamManagement />);

    fireEvent.click(await screen.findByRole('button', { name: '2' }));

    expect(await screen.findByText('owner')).toBeInTheDocument();
    expect(screen.getByText('teamAdmin')).toBeInTheDocument();
    expect(screen.getByText('teamMember')).toBeInTheDocument();
  });

  it('可以在设置弹窗中选择多个团队管理员', async () => {
    getAllUsers.mockResolvedValue([
      {
        id: 11,
        username: 'owner',
        email: 'owner@example.com',
        created_at: '2026-04-03T10:00:00Z',
        teams: [{ name: 'team_a', title: 'Team A', team_role: 'team_admin' }],
      },
      {
        id: 12,
        username: 'member',
        email: 'member@example.com',
        created_at: '2026-04-03T10:00:00Z',
        teams: [{ name: 'team_a', title: 'Team A', team_role: 'team_member' }],
      },
    ]);

    render(<TeamManagement />);

    fireEvent.click((await screen.findByText('settings')).closest('button'));
    fireEvent.mouseDown(screen.getByLabelText('selectTeamAdmin'));
    fireEvent.click(await screen.findByText('member (member@example.com)'));
    fireEvent.click(screen.getByRole('button', { name: 'save' }));

    await waitFor(() => {
      expect(updateUserRoleInTeam).toHaveBeenCalledTimes(1);
      expect(updateUserRoleInTeam).toHaveBeenCalledWith(12, { is_current_team_admin: true }, 'team_a');
    });
  });
});
