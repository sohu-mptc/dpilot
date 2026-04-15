import { describe, it, expect, vi, beforeEach } from 'vitest';
import {
  login,
  getLoginMeta,
  getCurrentUser,
  changePassword,
  getAllUsers,
  getCurrentTeamUsers,
  getInviteCandidates,
  createUser,
  updateUser,
  updateCurrentTeamUser,
  deleteUser,
  deleteCurrentTeamUser,
  resetPassword,
  resetCurrentTeamUserPassword,
  inviteUserToTeam,
  inviteUserToCurrentTeam
} from './auth';

// Mock request
vi.mock('../utils/request', () => ({
  default: {
    post: vi.fn(),
    get: vi.fn(),
    put: vi.fn(),
    delete: vi.fn()
  }
}));

import api from '../utils/request';

describe('auth services', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  describe('login', () => {
    it('应该调用 POST /login', async () => {
      api.post.mockResolvedValue({ data: { token: 'test-token' } });
      const result = await login('username', 'password');
      expect(api.post).toHaveBeenCalledWith('/login', { username: 'username', password: 'password' });
      expect(result).toEqual({ data: { token: 'test-token' } });
    });
  });

  describe('getLoginMeta', () => {
    it('应该调用 GET /login-meta 并清除 X-Current-Team 头', async () => {
      api.get.mockResolvedValue({ data: {} });
      await getLoginMeta();
      expect(api.get).toHaveBeenCalledWith('/login-meta', {
        headers: { 'X-Current-Team': undefined }
      });
    });
  });

  describe('getCurrentUser', () => {
    it('应该调用 GET /me', async () => {
      api.get.mockResolvedValue({ data: { id: 1, username: 'test' } });
      const result = await getCurrentUser();
      expect(api.get).toHaveBeenCalledWith('/me');
      expect(result).toEqual({ data: { id: 1, username: 'test' } });
    });
  });

  describe('changePassword', () => {
    it('应该调用 POST /change-password', async () => {
      api.post.mockResolvedValue({ success: true });
      const result = await changePassword('old-pass', 'new-pass');
      expect(api.post).toHaveBeenCalledWith('/change-password', {
        old_password: 'old-pass',
        new_password: 'new-pass'
      });
      expect(result).toEqual({ success: true });
    });
  });

  describe('getAllUsers', () => {
    it('应该调用 GET /admin/users 并清除 X-Current-Team 头', async () => {
      api.get.mockResolvedValue({ data: [] });
      await getAllUsers();
      expect(api.get).toHaveBeenCalledWith('/admin/users', {
        headers: { 'X-Current-Team': undefined }
      });
    });
  });

  describe('getCurrentTeamUsers', () => {
    it('应该调用 GET /users', async () => {
      api.get.mockResolvedValue({ data: [] });
      await getCurrentTeamUsers();
      expect(api.get).toHaveBeenCalledWith('/users');
    });
  });

  describe('getInviteCandidates', () => {
    it('应该调用 GET /users/invite-candidates', async () => {
      api.get.mockResolvedValue({ data: [] });
      await getInviteCandidates();
      expect(api.get).toHaveBeenCalledWith('/users/invite-candidates');
    });
  });

  describe('createUser', () => {
    it('应该调用 POST /admin/users 并清除 X-Current-Team 头', async () => {
      const userData = { username: 'newuser', password: 'pass' };
      api.post.mockResolvedValue({ data: { id: 2 } });
      const result = await createUser(userData);
      expect(api.post).toHaveBeenCalledWith('/admin/users', userData, {
        headers: { 'X-Current-Team': undefined }
      });
      expect(result).toEqual({ data: { id: 2 } });
    });
  });

  describe('updateUser', () => {
    it('应该调用 PUT /admin/users/:id 并清除 X-Current-Team 头', async () => {
      const userData = { username: 'updated' };
      api.put.mockResolvedValue({ success: true });
      const result = await updateUser(123, userData);
      expect(api.put).toHaveBeenCalledWith('/admin/users/123', userData, {
        headers: { 'X-Current-Team': undefined }
      });
      expect(result).toEqual({ success: true });
    });
  });

  describe('updateCurrentTeamUser', () => {
    it('应该调用 PUT /users/:id', async () => {
      const userData = { username: 'updated' };
      api.put.mockResolvedValue({ success: true });
      const result = await updateCurrentTeamUser(123, userData);
      expect(api.put).toHaveBeenCalledWith('/users/123', userData);
      expect(result).toEqual({ success: true });
    });
  });

  describe('deleteUser', () => {
    it('应该调用 DELETE /admin/users/:id', async () => {
      api.delete.mockResolvedValue({ success: true });
      const result = await deleteUser(456);
      expect(api.delete).toHaveBeenCalledWith('/admin/users/456');
      expect(result).toEqual({ success: true });
    });
  });

  describe('deleteCurrentTeamUser', () => {
    it('应该调用 DELETE /users/:id', async () => {
      api.delete.mockResolvedValue({ success: true });
      const result = await deleteCurrentTeamUser(456);
      expect(api.delete).toHaveBeenCalledWith('/users/456');
      expect(result).toEqual({ success: true });
    });
  });

  describe('resetPassword', () => {
    it('应该调用 POST /admin/users/:id/reset-password', async () => {
      api.post.mockResolvedValue({ success: true });
      const result = await resetPassword(789, 'new-password');
      expect(api.post).toHaveBeenCalledWith('/admin/users/789/reset-password', {
        new_password: 'new-password'
      });
      expect(result).toEqual({ success: true });
    });
  });

  describe('resetCurrentTeamUserPassword', () => {
    it('应该调用 POST /users/:id/reset-password', async () => {
      api.post.mockResolvedValue({ success: true });
      const result = await resetCurrentTeamUserPassword(789, 'new-password');
      expect(api.post).toHaveBeenCalledWith('/users/789/reset-password', {
        new_password: 'new-password'
      });
      expect(result).toEqual({ success: true });
    });
  });

  describe('inviteUserToTeam', () => {
    it('应该调用 POST /admin/users/invite', async () => {
      api.post.mockResolvedValue({ success: true });
      const result = await inviteUserToTeam(101112);
      expect(api.post).toHaveBeenCalledWith('/admin/users/invite', {
        user_id: 101112
      });
      expect(result).toEqual({ success: true });
    });
  });

  describe('inviteUserToCurrentTeam', () => {
    it('应该调用 POST /users/invite', async () => {
      api.post.mockResolvedValue({ success: true });
      const result = await inviteUserToCurrentTeam(101112);
      expect(api.post).toHaveBeenCalledWith('/users/invite', {
        user_id: 101112
      });
      expect(result).toEqual({ success: true });
    });
  });
});
