import api from '../utils/request';

export const getAllTeams = () => api.get('/admin/teams', {
  headers: {
    'X-Current-Team': undefined
  }
});
export const getCurrentUserTeams = () => api.get('/teams');
export const createTeam = (data) => api.post('/admin/teams', data);
export const updateTeam = (name, data) => api.put(`/admin/teams/${name}`, data);
export const deleteTeam = (name) => api.delete(`/admin/teams/${name}`);
