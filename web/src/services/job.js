import request from '../utils/request';

// Get job list
export const getJobs = (page = 1, pageSize = 10, status = null) => {
  const params = { page, page_size: pageSize };
  if (status !== null && status !== '') {
    params.status = status;
  }
  return request.get('/jobs', { params });
};

// Create job
export const createJob = (data) => {
  return request.post('/jobs', data);
};

// Update job
export const updateJob = (id, data) => {
  return request.put(`/jobs/${id}`, data);
};

// Delete job
export const deleteJob = (id) => {
  return request.delete(`/jobs/${id}`);
};

// Batch delete jobs
export const batchDeleteJobs = (ids) => {
  return request.post('/jobs/batch-delete', { ids });
};

// Update job status
export const updateJobStatus = (id, status) => {
  return request.post(`/jobs/${id}/status`, { status });
};

// Get job execution progress
export const getJobExecutionProgress = (jobId, projectionId = 0) => {
  return request.get(`/jobs/${jobId}/progress`, {
    params: { projectionId }
  });
};

// Get all projection progress for a job
export const getJobExecutionProgressList = (jobId) => {
  return request.get(`/jobs/${jobId}/progress-list`);
};
