import { describe, it, expect, vi, beforeEach } from 'vitest';
import {
  getJobs,
  createJob,
  updateJob,
  deleteJob,
  batchDeleteJobs,
  updateJobStatus,
  getJobExecutionProgress,
  getJobExecutionProgressList
} from './job';

// Mock request
vi.mock('../utils/request', () => ({
  default: {
    get: vi.fn(),
    post: vi.fn(),
    put: vi.fn(),
    delete: vi.fn()
  }
}));

import api from '../utils/request';

describe('job services', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  describe('getJobs', () => {
    it('应该调用 GET /jobs 带默认分页参数', async () => {
      api.get.mockResolvedValue({ data: { items: [], total: 0 } });
      const result = await getJobs();
      expect(api.get).toHaveBeenCalledWith('/jobs', { params: { page: 1, page_size: 10 } });
      expect(result).toEqual({ data: { items: [], total: 0 } });
    });

    it('应该使用自定义分页参数', async () => {
      api.get.mockResolvedValue({ data: { items: [], total: 0 } });
      await getJobs(3, 20);
      expect(api.get).toHaveBeenCalledWith('/jobs', { params: { page: 3, page_size: 20 } });
    });

    it('应该包含状态过滤参数当提供时', async () => {
      api.get.mockResolvedValue({ data: { items: [], total: 0 } });
      await getJobs(1, 10, 1);
      expect(api.get).toHaveBeenCalledWith('/jobs', { params: { page: 1, page_size: 10, status: 1 } });
    });

    it('应该不包含状态过滤参数当为空字符串时', async () => {
      api.get.mockResolvedValue({ data: { items: [], total: 0 } });
      await getJobs(1, 10, '');
      expect(api.get).toHaveBeenCalledWith('/jobs', { params: { page: 1, page_size: 10 } });
    });

    it('应该不包含状态过滤参数当为 null 时', async () => {
      api.get.mockResolvedValue({ data: { items: [], total: 0 } });
      await getJobs(1, 10, null);
      expect(api.get).toHaveBeenCalledWith('/jobs', { params: { page: 1, page_size: 10 } });
    });
  });

  describe('createJob', () => {
    it('应该调用 POST /jobs', async () => {
      const jobData = { title: 'Test Job', content: 'yaml content' };
      api.post.mockResolvedValue({ data: { id: 1 } });
      const result = await createJob(jobData);
      expect(api.post).toHaveBeenCalledWith('/jobs', jobData);
      expect(result).toEqual({ data: { id: 1 } });
    });
  });

  describe('updateJob', () => {
    it('应该调用 PUT /jobs/:id', async () => {
      const jobData = { title: 'Updated Job', content: 'new yaml' };
      api.put.mockResolvedValue({ success: true });
      const result = await updateJob(123, jobData);
      expect(api.put).toHaveBeenCalledWith('/jobs/123', jobData);
      expect(result).toEqual({ success: true });
    });
  });

  describe('deleteJob', () => {
    it('应该调用 DELETE /jobs/:id', async () => {
      api.delete.mockResolvedValue({ success: true });
      const result = await deleteJob(456);
      expect(api.delete).toHaveBeenCalledWith('/jobs/456');
      expect(result).toEqual({ success: true });
    });
  });

  describe('batchDeleteJobs', () => {
    it('应该调用 POST /jobs/batch-delete', async () => {
      const ids = [1, 2, 3];
      api.post.mockResolvedValue({ success_count: 3, failed_count: 0 });
      const result = await batchDeleteJobs(ids);
      expect(api.post).toHaveBeenCalledWith('/jobs/batch-delete', { ids });
      expect(result).toEqual({ success_count: 3, failed_count: 0 });
    });
  });

  describe('updateJobStatus', () => {
    it('应该调用 POST /jobs/:id/status 来启动作业（status=1）', async () => {
      api.post.mockResolvedValue({ success: true });
      const result = await updateJobStatus(789, 1);
      expect(api.post).toHaveBeenCalledWith('/jobs/789/status', { status: 1 });
      expect(result).toEqual({ success: true });
    });

    it('应该调用 POST /jobs/:id/status 来停止作业（status=0）', async () => {
      api.post.mockResolvedValue({ success: true });
      const result = await updateJobStatus(789, 0);
      expect(api.post).toHaveBeenCalledWith('/jobs/789/status', { status: 0 });
      expect(result).toEqual({ success: true });
    });
  });

  describe('getJobExecutionProgress', () => {
    it('应该调用 GET /jobs/:jobId/progress 带默认 projectionId=0', async () => {
      const progressData = {
        job_id: 1,
        projection_id: 0,
        total_rows: 100,
        pending_rows: 50,
        loading_rows: 0,
        processing_rows: 0,
        completed_rows: 50,
        success_rows: 50,
        failed_rows: 0
      };
      api.get.mockResolvedValue({ data: progressData });
      const result = await getJobExecutionProgress(1);
      expect(api.get).toHaveBeenCalledWith('/jobs/1/progress', { params: { projectionId: 0 } });
      expect(result).toEqual({ data: progressData });
    });

    it('应该使用自定义 projectionId', async () => {
      api.get.mockResolvedValue({ data: null });
      await getJobExecutionProgress(2, 5);
      expect(api.get).toHaveBeenCalledWith('/jobs/2/progress', { params: { projectionId: 5 } });
    });
  });

  describe('getJobExecutionProgressList', () => {
    it('应该调用 GET /jobs/:jobId/progress-list', async () => {
      const progressList = [
        { projection_id: 0, total_rows: 100, completed_rows: 100 },
        { projection_id: 1, total_rows: 200, completed_rows: 150 }
      ];
      api.get.mockResolvedValue({ data: progressList });
      const result = await getJobExecutionProgressList(3);
      expect(api.get).toHaveBeenCalledWith('/jobs/3/progress-list');
      expect(result).toEqual({ data: progressList });
    });
  });
});
