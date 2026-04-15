import api from '../utils/request';

// Login
export const login = (username, password) => {
  return api.post('/login', { username, password });
};

export const getLoginMeta = () => {
  return api.get('/login-meta', {
    headers: {
      'X-Current-Team': undefined
    }
  });
};

// Get current user info
export const getCurrentUser = () => {
  return api.get('/me');
};

// Change password
export const changePassword = (oldPassword, newPassword) => {
  return api.post('/change-password', { old_password: oldPassword, new_password: newPassword });
};

// Get all users (admin)
// Don't pass X-Current-Team header so backend returns all users
export const getAllUsers = () => {
  return api.get('/admin/users', {
    headers: {
      'X-Current-Team': undefined  // Prevent auto-adding current team, let backend return all users
    }
  });
};

// Get current team users
export const getCurrentTeamUsers = () => {
  return api.get('/users');
};

// Get users available to invite to current team
export const getInviteCandidates = () => {
  return api.get('/users/invite-candidates');
};

// Create user (admin)
export const createUser = (userData) => {
  return api.post('/admin/users', userData, {
    headers: {
      'X-Current-Team': undefined  // Prevent auto-adding current team, create user with form-selected team
    }
  });
};

// Update user (admin)
export const updateUser = (id, userData) => {
  return api.put(`/admin/users/${id}`, userData, {
    headers: {
      'X-Current-Team': undefined  // Prevent auto-adding current team, update user with form-selected team
    }
  });
};

// Update current team user
export const updateCurrentTeamUser = (id, userData) => {
  return api.put(`/users/${id}`, userData);
};

export const updateUserRoleInTeam = (id, userData, teamName) => {
  return api.put(`/users/${id}`, userData, {
    headers: {
      'X-Current-Team': teamName,
    }
  });
};

// Delete user (admin)
export const deleteUser = (id) => {
  return api.delete(`/admin/users/${id}`);
};

// Delete current team user
export const deleteCurrentTeamUser = (id) => {
  return api.delete(`/users/${id}`);
};

// Reset password (admin)
export const resetPassword = (id, newPassword) => {
  return api.post(`/admin/users/${id}/reset-password`, { new_password: newPassword });
};

// Reset current team user password
export const resetCurrentTeamUserPassword = (id, newPassword) => {
  return api.post(`/users/${id}/reset-password`, { new_password: newPassword });
};

// Invite existing user to join current team
export const inviteUserToTeam = (userId) => {
  return api.post('/admin/users/invite', { user_id: userId });
};

// Invite existing user to join current team (regular user perspective)
export const inviteUserToCurrentTeam = (userId) => {
  return api.post('/users/invite', { user_id: userId });
};
