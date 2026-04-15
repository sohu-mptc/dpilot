import React, { useState, useEffect, useMemo } from 'react';
import { Table, Button, Modal, Form, Input, message, Space, Popconfirm, Tag, Tooltip, Popover, Alert, Select } from 'antd';
import { PlusOutlined, EditOutlined, DeleteOutlined, PlayCircleOutlined, PauseCircleOutlined, ExclamationCircleOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { getJobs, createJob, updateJob, deleteJob, batchDeleteJobs, updateJobStatus } from '../services/job';
import { validateJobContent } from '../utils/jobValidator';
import { translateValidationIssue } from '../utils/apiI18n';
import { getJobActionErrorMessages } from '../utils/jobActionErrors';
import { ensureValidCurrentTeam, getStoredUser } from '../utils/currentTeam';
import yaml from 'js-yaml';
import './JobManagement.css';

const { TextArea } = Input;

const JobManagement = () => {
  const user = useMemo(() => getStoredUser(), []);
  const isSysAdmin = user?.role === 'sys_admin';
  const [jobs, setJobs] = useState([]);
  const [loading, setLoading] = useState(false);
  const [pagination, setPagination] = useState({
    current: 1,
    pageSize: 10,
    total: 0,
  });
  const [createModalVisible, setCreateModalVisible] = useState(false);
  const [editModalVisible, setEditModalVisible] = useState(false);
  const [selectedJob, setSelectedJob] = useState(null);
  const [createForm] = Form.useForm();
  const [editForm] = Form.useForm();
  const [createValidationErrors, setCreateValidationErrors] = useState([]);
  const [editValidationErrors, setEditValidationErrors] = useState([]);
  const [selectedRowKeys, setSelectedRowKeys] = useState([]);
  const [statusFilter, setStatusFilter] = useState(null);
  const [statusUpdatingId, setStatusUpdatingId] = useState(null);
  const { t } = useTranslation();

  useEffect(() => {
    if (!isSysAdmin) {
      ensureValidCurrentTeam(user);
    }
    fetchJobs(1, 10, null);
  }, [isSysAdmin, user]);

  const fetchJobs = async (page, pageSize, status) => {
    setLoading(true);
    try {
      const response = await getJobs(page, pageSize, status);
      setJobs(response.data || []);
      setPagination({
        current: response.pagination.page,
        pageSize: response.pagination.page_size,
        total: response.pagination.total,
      });
    } catch (error) {
      message.error(error.response?.data?.error || t('getJobsFailed'));
    } finally {
      setLoading(false);
    }
  };

  const handleTableChange = (newPagination) => {
    fetchJobs(newPagination.current, newPagination.pageSize, statusFilter);
  };

  const handleStatusFilterChange = (value) => {
    const newValue = value === undefined ? null : value;
    setStatusFilter(newValue);
    fetchJobs(1, pagination.pageSize, newValue);
  };

  const handleCreate = () => {
    setCreateModalVisible(true);
    createForm.resetFields();
    setCreateValidationErrors([]);
  };

  const handleCreateSubmit = async () => {
    try {
      const values = await createForm.validateFields();

      const validationErrors = validateJobContent(values.content);
      if (validationErrors.length > 0) {
        setCreateValidationErrors(validationErrors);
        return;
      }

      await createJob(values);
      message.success(t('createJobSuccess'));
      setCreateModalVisible(false);
      setCreateValidationErrors([]);
      fetchJobs(pagination.current, pagination.pageSize, statusFilter);
    } catch (error) {
      if (error.response) {
        const errorData = error.response.data;
        if (errorData.details && Array.isArray(errorData.details)) {
          setCreateValidationErrors(errorData.details);
        } else {
          message.error(errorData.error || t('createJobFailed'));
        }
      }
    }
  };

  const handleEdit = (record) => {
    setSelectedJob(record);
    setEditModalVisible(true);
    setEditValidationErrors([]);
    editForm.setFieldsValue({
      title: record.title,
      content: record.content,
    });
  };

  const handleEditSubmit = async () => {
    try {
      const values = await editForm.validateFields();

      const validationErrors = validateJobContent(values.content);
      if (validationErrors.length > 0) {
        setEditValidationErrors(validationErrors);
        return;
      }

      await updateJob(selectedJob.id, values);
      message.success(t('updateJobSuccess'));
      setEditModalVisible(false);
      setEditValidationErrors([]);
      fetchJobs(pagination.current, pagination.pageSize, statusFilter);
    } catch (error) {
      if (error.response) {
        const errorData = error.response.data;
        if (errorData.details && Array.isArray(errorData.details)) {
          setEditValidationErrors(errorData.details);
        } else {
          message.error(errorData.error || t('updateJobFailed'));
        }
      }
    }
  };

  const handleDelete = async (id) => {
    try {
      await deleteJob(id);
      message.success(t('deleteJobSuccess'));
      fetchJobs(pagination.current, pagination.pageSize, statusFilter);
    } catch (error) {
      message.error(error.response?.data?.error || t('deleteJobFailed'));
    }
  };

  const handleToggleStatus = async (record, confirmed = false) => {
    if (!confirmed) {
      return;
    }

    const newStatus = record.status === 1 ? 0 : 1;
    try {
      setStatusUpdatingId(record.id);
      await updateJobStatus(record.id, newStatus);
      message.success(newStatus === 1 ? t('jobStarted') : t('jobStopped'));
      fetchJobs(pagination.current, pagination.pageSize, statusFilter);
    } catch (error) {
      const detailMessages = getJobActionErrorMessages(error);
      if (detailMessages.length > 0) {
        Modal.warning({
          title: t('jobValidationFailed'),
          content: (
            <ul style={{ margin: '8px 0', paddingLeft: '20px' }}>
              {detailMessages.map((detail, index) => (
                <li key={index}>{detail}</li>
              ))}
            </ul>
          ),
          width: 600,
        });
      } else {
        message.error(error.response?.data?.error || t('statusUpdateFailed'));
      }
    } finally {
      setStatusUpdatingId(null);
    }
  };

  const handleBatchDelete = async () => {
    if (selectedRowKeys.length === 0) {
      message.warning(t('pleaseSelectJobsToDelete'));
      return;
    }

    Modal.confirm({
      title: t('confirmBatchDelete'),
      content: t('confirmBatchDeleteMsg', { count: selectedRowKeys.length }),
      okText: t('confirm'),
      cancelText: t('cancel'),
      onOk: async () => {
        try {
          const response = await batchDeleteJobs(selectedRowKeys);

          if (response.failed_count > 0) {
            Modal.warning({
              title: t('batchDeleteResult'),
              content: (
                <div>
                  <p>{t('batchDeleteSuccessCount', { count: response.success_count })}</p>
                  <p>{t('batchDeleteFailedCount', { count: response.failed_count })}</p>
                  <ul>
                    {response.failed_jobs.map((job, index) => (
                      <li key={index}>
                        {t('jobId')} {job.id} {job.title ? `(${job.title})` : ''}: {job.reason}
                      </li>
                    ))}
                  </ul>
                </div>
              ),
              width: 600,
            });
          } else {
            message.success(t('batchDeleteSuccessCount', { count: response.success_count }));
          }

          setSelectedRowKeys([]);
          fetchJobs(pagination.current, pagination.pageSize, statusFilter);
        } catch (error) {
          message.error(error.response?.data?.error || t('deleteJobFailed'));
        }
      },
    });
  };

  const rowSelection = {
    selectedRowKeys,
    onChange: (newSelectedRowKeys) => {
      setSelectedRowKeys(newSelectedRowKeys);
    },
    getCheckboxProps: (record) => ({
      disabled: record.status === 1,
    }),
  };

  const columns = [
    {
      title: t('jobId'),
      dataIndex: 'id',
      key: 'id',
      width: 80,
    },
    {
      title: t('jobTitle'),
      dataIndex: 'title',
      key: 'title',
      width: 200,
      ellipsis: {
        showTitle: false,
      },
      render: (title) => (
        <Tooltip placement="topLeft" title={title}>
          {title || t('or')}
        </Tooltip>
      ),
    },
    {
      title: t('jobContent'),
      dataIndex: 'content',
      key: 'content',
      width: 300,
      ellipsis: {
        showTitle: false,
      },
      render: (content) => {
        try {
          const yamlContent = yaml.load(content);
          const formattedYaml = yaml.dump(yamlContent, { indent: 2, lineWidth: -1 });

          return (
            <Popover
              placement="topLeft"
              title={t('jobDetail')}
              trigger="hover"
              content={
                <pre style={{
                  maxWidth: '600px',
                  maxHeight: '400px',
                  overflow: 'auto',
                  margin: 0,
                  fontSize: '12px',
                  fontFamily: 'monospace'
                }}>
                  {formattedYaml}
                </pre>
              }
            >
              <div style={{
                maxWidth: '280px',
                overflow: 'hidden',
                textOverflow: 'ellipsis',
                whiteSpace: 'nowrap'
              }}>
                {content}
              </div>
            </Popover>
          );
        } catch (error) {
          return (
            <Tooltip placement="topLeft" title={content}>
              <div style={{
                maxWidth: '280px',
                overflow: 'hidden',
                textOverflow: 'ellipsis',
                whiteSpace: 'nowrap'
              }}>
                {content}
              </div>
            </Tooltip>
          );
        }
      },
    },
    {
      title: t('createdBy'),
      dataIndex: 'created_by',
      key: 'created_by',
      width: 120,
    },
    ...(isSysAdmin ? [{
      title: t('teamName'),
      dataIndex: 'team_name',
      key: 'team_name',
      width: 140,
      render: (teamName) => teamName || '-',
    }] : []),
    {
      title: t('createdAt'),
      dataIndex: 'created_at',
      key: 'created_at',
      width: 180,
      render: (text) => new Date(text).toLocaleString(),
    },
    {
      title: t('updatedAt'),
      dataIndex: 'updated_at',
      key: 'updated_at',
      width: 180,
      render: (text) => new Date(text).toLocaleString(),
    },
    {
      title: (
        <Space>
          {t('status')}
          <Select
            allowClear
            placeholder="筛选"
            style={{ width: 80 }}
            onChange={handleStatusFilterChange}
            onClear={() => handleStatusFilterChange(null)}
            value={statusFilter}
            size="small"
            placement="bottomRight"
            dropdownMatchSelectWidth={false}
          >
            <Select.Option value={1}>{t('running')}</Select.Option>
            <Select.Option value={0}>{t('stopped')}</Select.Option>
          </Select>
        </Space>
      ),
      dataIndex: 'status',
      key: 'status',
      width: 150,
      render: (status) => (
        <Tag color={status === 1 ? 'green' : 'default'}>
          {status === 1 ? t('running') : t('stopped')}
        </Tag>
      ),
    },
    {
      title: t('actions'),
      key: 'action',
      width: 250,
      fixed: 'right',
      render: (_, record) => (
        <Space size="small">
          <Popconfirm
            title={record.status === 1 ? t('confirmStopJob') : t('confirmStartJob')}
            description={record.status === 1 ? t('confirmStopJobMsg', { title: record.title }) : t('confirmStartJobMsg', { title: record.title })}
            onConfirm={() => handleToggleStatus(record, true)}
            okText={t('confirm')}
            cancelText={t('cancel')}
          >
            <Button
              type="link"
              icon={record.status === 1 ? <PauseCircleOutlined /> : <PlayCircleOutlined />}
              loading={statusUpdatingId === record.id}
              disabled={statusUpdatingId === record.id}
            >
              {record.status === 1 ? t('stopJob') : t('startJob')}
            </Button>
          </Popconfirm>
          <Button
            type="link"
            icon={<EditOutlined />}
            onClick={() => handleEdit(record)}
            disabled={record.status === 1}
          >
            {t('edit')}
          </Button>
          <Popconfirm
            title={t('confirmDelete')}
            description={t('confirmDeleteJob')}
            onConfirm={() => handleDelete(record.id)}
            okText={t('confirm')}
            cancelText={t('cancel')}
            disabled={record.status === 1}
          >
            <Button
              type="link"
              danger
              icon={<DeleteOutlined />}
              disabled={record.status === 1}
            >
              {t('delete')}
            </Button>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  return (
    <div className="job-management">
      <div className="page-header">
        <h2>{t('jobManagement')}</h2>
        <Space>
          {selectedRowKeys.length > 0 && (
            <Button
              danger
              icon={<DeleteOutlined />}
              onClick={handleBatchDelete}
              size="large"
            >
              {t('batchDelete')} ({selectedRowKeys.length})
            </Button>
          )}
          <Button
            type="primary"
            icon={<PlusOutlined />}
            onClick={handleCreate}
            size="large"
          >
            {t('newJob')}
          </Button>
        </Space>
      </div>

      <div className="table-container">
        <Table
          columns={columns}
          dataSource={jobs}
          rowKey="id"
          loading={loading}
          pagination={{
            ...pagination,
            showSizeChanger: true,
            pageSizeOptions: ['10', '20', '50', '100'],
            showTotal: (total) => {
              const text = t('totalRecords');
              return text.replace('{total}', total);
            },
          }}
          onChange={handleTableChange}
          scroll={{ x: 1200 }}
          rowSelection={rowSelection}
        />
      </div>

      <Modal
        title={t('newJob')}
        open={createModalVisible}
        onOk={handleCreateSubmit}
        onCancel={() => setCreateModalVisible(false)}
        okText={t('create')}
        cancelText={t('cancel')}
        width={800}
      >
        {createValidationErrors.length > 0 && (
          <Alert
            message={t('jobValidationFailed')}
            description={
              <ul style={{ margin: '8px 0', paddingLeft: '20px' }}>
                {createValidationErrors.map((error, index) => (
                  <li key={index}>{translateValidationIssue(error)}</li>
                ))}
              </ul>
            }
            type="error"
            icon={<ExclamationCircleOutlined />}
            showIcon
            style={{ marginBottom: '16px' }}
            closable
            onClose={() => setCreateValidationErrors([])}
          />
        )}
        <Form form={createForm} layout="vertical">
          <Form.Item
            name="title"
            label={t('jobTitle')}
            rules={[{ required: true, message: t('enterJobTitle') }]}
          >
            <Input placeholder={t('enterJobTitle')} />
          </Form.Item>
          <Form.Item
            name="content"
            label={t('jobContent')}
            rules={[{ required: true, message: t('enterJobContent') }]}
          >
            <TextArea
              rows={30}
              style={{ fontFamily: 'monospace' }}
            />
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        title={t('editJob')}
        open={editModalVisible}
        onOk={handleEditSubmit}
        onCancel={() => setEditModalVisible(false)}
        okText={t('save')}
        cancelText={t('cancel')}
        width={800}
      >
        {selectedJob && (
          <div className="job-detail">
            {editValidationErrors.length > 0 && (
              <Alert
                message={t('jobValidationFailed')}
                description={
                  <ul style={{ margin: '8px 0', paddingLeft: '20px' }}>
                    {editValidationErrors.map((error, index) => (
                      <li key={index}>{translateValidationIssue(error)}</li>
                    ))}
                  </ul>
                }
                type="error"
                icon={<ExclamationCircleOutlined />}
                showIcon
                style={{ marginBottom: '16px' }}
                closable
                onClose={() => setEditValidationErrors([])}
              />
            )}
            <div className="job-info">
              <div className="job-info-row">
                <span><strong>{t('jobId')}：</strong>{selectedJob.id}</span>
                <span><strong>{t('createdBy')}：</strong>{selectedJob.created_by}</span>
              </div>
              <div className="job-info-row">
                <span><strong>{t('jobCreatedAt')}：</strong>{new Date(selectedJob.created_at).toLocaleString()}</span>
                <span><strong>{t('jobUpdatedAt')}：</strong>{new Date(selectedJob.updated_at).toLocaleString()}</span>
              </div>
            </div>
            <Form form={editForm} layout="vertical">
              <Form.Item
                name="title"
                label={t('jobTitle')}
                rules={[{ required: true, message: t('enterJobTitle') }]}
              >
                <Input placeholder={t('enterJobTitle')} />
              </Form.Item>
              <Form.Item
                name="content"
                label={t('jobContent')}
                rules={[{ required: true, message: t('enterJobContent') }]}
              >
                <TextArea
                  placeholder={t('enterSqlContent')}
                  rows={24}
                  style={{ fontFamily: 'monospace' }}
                />
              </Form.Item>
            </Form>
          </div>
        )}
      </Modal>
    </div>
  );
};

export default JobManagement;
