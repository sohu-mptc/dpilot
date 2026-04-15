import React from 'react';
import { beforeAll, beforeEach, describe, expect, it, vi } from 'vitest';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import UserManagement from './UserManagement';

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key) => key,
  }),
}));

vi.mock('../services/auth', () => ({
  getAllUsers: vi.fn(),
  getCurrentTeamUsers: vi.fn(),
  getInviteCandidates: vi.fn(),
  updateUser: vi.fn(),
  updateCurrentTeamUser: vi.fn(),
  deleteUser: vi.fn(),
  deleteCurrentTeamUser: vi.fn(),
  resetPassword: vi.fn(),
  resetCurrentTeamUserPassword: vi.fn(),
  inviteUserToTeam: vi.fn(),
  inviteUserToCurrentTeam: vi.fn(),
}));

vi.mock('../services/team', () => ({
  getAllTeams: vi.fn(),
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

import { deleteUser, getAllUsers, getCurrentTeamUsers, getInviteCandidates, updateCurrentTeamUser } from '../services/auth';
import { getAllTeams } from '../services/team';

const TEAM_A = { name: 'team_a', title: 'Team A', team_role: 'team_admin' };
const TEAM_A_MEMBER = { name: 'team_a', title: 'Team A', team_role: 'team_member' };
const ADMIN_TEAM = { name: 'admin_team', title: 'Admin Team', team_role: 'team_admin' };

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

describe('UserManagement', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    localStorage.clear();
    getAllUsers.mockResolvedValue([]);
    getCurrentTeamUsers.mockResolvedValue([]);
    getInviteCandidates.mockResolvedValue([]);
    getAllTeams.mockResolvedValue({ data: [] });
  });

  it('非 admin 用户遇到非法 current_team 时应回退到本人团队并只显示本人团队用户', async () => {
    const setItemSpy = vi.spyOn(Storage.prototype, 'setItem');

    localStorage.setItem('user', JSON.stringify({
      id: 2,
      username: 'dev_u1',
      role: 'user',
      teams: [TEAM_A],
    }));
    localStorage.setItem('current_team', 'admin_team');

    getCurrentTeamUsers.mockResolvedValue([
      {
        id: 2,
        username: 'dev_u1',
        email: 'dev_u1@example.com',
        created_at: '2026-04-03T10:00:00Z',
        teams: [TEAM_A],
      },
      {
        id: 3,
        username: 'team_a_u2',
        email: 'team_a_u2@example.com',
        created_at: '2026-04-03T10:00:00Z',
        teams: [TEAM_A_MEMBER],
      },
      {
        id: 1,
        username: 'admin_only_u1',
        email: 'admin@example.com',
        created_at: '2026-04-03T10:00:00Z',
        teams: [ADMIN_TEAM],
      },
    ]);

    const { container } = render(<UserManagement />);

    await waitFor(() => {
      expect(getCurrentTeamUsers).toHaveBeenCalledTimes(1);
    });

    expect(getAllUsers).not.toHaveBeenCalled();
    expect(getAllTeams).not.toHaveBeenCalled();

    await screen.findByText('dev_u1');
    expect(screen.getByText('team_a_u2')).toBeInTheDocument();
    expect(screen.queryByText('admin_only_u1')).not.toBeInTheDocument();
    expect(screen.getAllByText('teamAdmin').length).toBeGreaterThan(0);
    expect(screen.getByText('teamMember')).toBeInTheDocument();
    expect(container.querySelector('.current-team-info')).toHaveTextContent('Team A');

    expect(setItemSpy).toHaveBeenCalledWith('current_team', 'team_a');
  });

  it('admin 用户应继续获取全量用户和全量团队', async () => {
    localStorage.setItem('user', JSON.stringify({
      id: 1,
      username: 'admin',
      role: 'sys_admin',
      teams: [ADMIN_TEAM],
    }));
    localStorage.setItem('current_team', 'admin_team');

    getAllUsers.mockResolvedValue([
      {
        id: 1,
        username: 'admin',
        email: 'admin@example.com',
        created_at: '2026-04-03T10:00:00Z',
        teams: [ADMIN_TEAM],
      },
    ]);
    getAllTeams.mockResolvedValue({
      data: [ADMIN_TEAM, TEAM_A],
    });

    const { container } = render(<UserManagement />);

    await waitFor(() => {
      expect(getAllUsers).toHaveBeenCalledTimes(1);
      expect(getAllTeams).toHaveBeenCalledTimes(1);
    });

    expect(getCurrentTeamUsers).not.toHaveBeenCalled();
    await screen.findByText('admin');
    expect(container.querySelector('.current-team-info')).toHaveTextContent('Admin Team');
  });

  it('sys_admin 切换到无团队用户时应显示未分配团队的用户', async () => {
    localStorage.setItem('user', JSON.stringify({
      id: 1,
      username: 'admin',
      role: 'sys_admin',
      teams: [ADMIN_TEAM],
    }));
    localStorage.setItem('current_team', 'admin_team');

    getAllUsers.mockResolvedValue([
      {
        id: 1,
        username: 'admin',
        email: 'admin@example.com',
        created_at: '2026-04-03T10:00:00Z',
        teams: [ADMIN_TEAM],
      },
      {
        id: 2,
        username: 'orphan_user',
        email: 'orphan@example.com',
        created_at: '2026-04-03T10:00:00Z',
        teams: [],
      },
    ]);
    getAllTeams.mockResolvedValue({
      data: [ADMIN_TEAM, TEAM_A],
    });

    render(<UserManagement />);

    await screen.findByText('admin');

    fireEvent.mouseDown(screen.getByRole('combobox'));
    fireEvent.click(await screen.findByText('unassignedUsers'));

    await waitFor(() => {
      expect(screen.getByText('orphan_user')).toBeInTheDocument();
    });
    expect(screen.queryByText('admin')).not.toBeInTheDocument();
  });

  it('用户管理页面不应提供移除当前登录用户的入口', async () => {
    localStorage.setItem('user', JSON.stringify({
      id: 1,
      username: 'admin',
      role: 'sys_admin',
      teams: [ADMIN_TEAM],
    }));
    localStorage.setItem('current_team', 'admin_team');

    getAllUsers.mockResolvedValue([
      {
        id: 1,
        username: 'admin',
        email: 'admin@example.com',
        created_at: '2026-04-03T10:00:00Z',
        teams: [ADMIN_TEAM],
      },
      {
        id: 2,
        username: 'alice',
        email: 'alice@example.com',
        created_at: '2026-04-03T10:00:00Z',
        teams: [ADMIN_TEAM],
      },
    ]);
    getAllTeams.mockResolvedValue({
      data: [ADMIN_TEAM],
    });

    const { container } = render(<UserManagement />);

    await screen.findByText('admin');
    await screen.findByText('alice');

    const rows = Array.from(container.querySelectorAll('tbody tr'));
    const adminRow = rows.find(row => row.textContent.includes('admin@example.com'));
    const aliceRow = rows.find(row => row.textContent.includes('alice@example.com'));

    expect(adminRow).toBeTruthy();
    expect(aliceRow).toBeTruthy();
    expect(adminRow).not.toHaveTextContent('remove');
    expect(aliceRow).toHaveTextContent('remove');
    expect(deleteUser).not.toHaveBeenCalled();
  });

  it('团队管理员点击邀请用户时应加载当前团队外的候选用户', async () => {
    localStorage.setItem('user', JSON.stringify({
      id: 2,
      username: 'team_admin_u1',
      role: 'user',
      teams: [TEAM_A],
    }));
    localStorage.setItem('current_team', 'team_a');

    getCurrentTeamUsers.mockResolvedValue([
      {
        id: 2,
        username: 'team_admin_u1',
        email: 'team_admin_u1@example.com',
        created_at: '2026-04-03T10:00:00Z',
        teams: [TEAM_A],
      },
    ]);
    getInviteCandidates.mockResolvedValue([
      {
        id: 3,
        username: 'other_team_u2',
        email: 'other@example.com',
        created_at: '2026-04-03T10:00:00Z',
        teams: [],
      },
    ]);

    render(<UserManagement />);

    await screen.findByText('team_admin_u1');

    fireEvent.click((await screen.findByText('inviteUser')).closest('button'));

    await waitFor(() => {
      expect(getInviteCandidates).toHaveBeenCalledTimes(1);
    });
    fireEvent.mouseDown(screen.getByLabelText('user'));
    expect(await screen.findByText('other_team_u2 (other@example.com)')).toBeInTheDocument();
  });

  it('团队管理员编辑用户时可以切换当前团队的 team_admin 权限', async () => {
    localStorage.setItem('user', JSON.stringify({
      id: 2,
      username: 'team_admin_u1',
      role: 'user',
      teams: [TEAM_A],
    }));
    localStorage.setItem('current_team', 'team_a');

    getCurrentTeamUsers.mockResolvedValue([
      {
        id: 2,
        username: 'team_admin_u1',
        email: 'team_admin_u1@example.com',
        created_at: '2026-04-03T10:00:00Z',
        teams: [TEAM_A],
      },
      {
        id: 3,
        username: 'target_user',
        email: 'target@example.com',
        created_at: '2026-04-03T10:00:00Z',
        teams: [{ name: 'team_a', title: 'Team A', team_role: 'team_member' }],
      },
    ]);

    render(<UserManagement />);

    await screen.findByText('target_user');

    const editButtons = screen.getAllByText('edit');
    fireEvent.click(editButtons[1]);

    const checkbox = await screen.findByRole('checkbox', { name: 'currentTeamAdmin' });
    expect(checkbox).not.toBeChecked();

    fireEvent.click(checkbox);
    fireEvent.click(screen.getByRole('button', { name: 'confirm' }));

    await waitFor(() => {
      expect(updateCurrentTeamUser).toHaveBeenCalledWith(3, {
        email: 'target@example.com',
        is_current_team_admin: true,
      });
    });
  });
});
