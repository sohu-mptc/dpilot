import React, { useState, useEffect, useMemo } from 'react';
import { Card, Row, Col, Progress, Statistic, Table, Spin, message, Select, Button, Space } from 'antd';
import { ReloadOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { getJobs, getJobExecutionProgressList } from '../services/job';
import { ensureValidCurrentTeam, getStoredUser } from '../utils/currentTeam';
import './JobTracking.css';

const JobTracking = () => {
  const user = useMemo(() => getStoredUser(), []);
  const isSysAdmin = user?.role === 'sys_admin';
  const [jobs, setJobs] = useState([]);
  const [selectedJobId, setSelectedJobId] = useState(null);
  const [progressList, setProgressList] = useState([]);
  const [loading, setLoading] = useState(false);
  const [jobsLoading, setJobsLoading] = useState(false);
  const [refreshInterval, setRefreshInterval] = useState(2000);
  const [autoRefresh, setAutoRefresh] = useState(true);
  const { t } = useTranslation();

  const fetchJobs = async () => {
    setJobsLoading(true);
    try {
      const response = await getJobs(1, 100);
      if (response && response.data) {
        setJobs(response.data);
        if (!selectedJobId && response.data.length > 0) {
          setSelectedJobId(response.data[0].id);
        }
      }
    } catch (error) {
      message.error(error.response?.data?.error || t('getJobsFailed'));
    } finally {
      setJobsLoading(false);
    }
  };

  const fetchProgress = async (jobId) => {
    if (!jobId) return;

    setLoading(true);
    try {
      const response = await getJobExecutionProgressList(jobId);
      if (response && response.data) {
        setProgressList(response.data);
      } else {
        console.warn('Invalid progress response format:', response);
        message.error(t('getProgressResponseInvalid'));
      }
    } catch (error) {
      console.error('Failed to get progress:', error);
      message.error(t('getProgressError', { error: error.message || error }));
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (!isSysAdmin) {
      ensureValidCurrentTeam(user);
    }
    fetchJobs();
  }, [isSysAdmin, user]);

  useEffect(() => {
    if (selectedJobId) {
      fetchProgress(selectedJobId);
    }
  }, [selectedJobId]);

  useEffect(() => {
    if (!autoRefresh || !selectedJobId) return;

    const timer = setInterval(() => {
      fetchProgress(selectedJobId);
    }, refreshInterval);

    return () => clearInterval(timer);
  }, [selectedJobId, refreshInterval, autoRefresh]);

  const getProgressPercent = (progress) => {
    if (progress.total_rows === 0) return 0;
    return Math.round((progress.completed_rows / progress.total_rows) * 100);
  };

  const getProgressStatus = (progress) => {
    if (progress.failed_rows > 0) {
      return 'exception';
    }
    if (progress.completed_rows === progress.total_rows) {
      return 'success';
    }
    return 'active';
  };

  const columns = [
    {
      title: t('projectionId'),
      dataIndex: 'projection_id',
      key: 'projection_id',
      width: 100,
    },
    {
      title: t('totalRows'),
      dataIndex: 'total_rows',
      key: 'total_rows',
      width: 100,
      render: (text) => text.toLocaleString(),
    },
    {
      title: t('pendingRows'),
      dataIndex: 'pending_rows',
      key: 'pending_rows',
      width: 100,
      render: (text) => text.toLocaleString(),
    },
    {
      title: t('processingRows'),
      dataIndex: 'processing_rows',
      key: 'processing_rows',
      width: 100,
      render: (text) => text.toLocaleString(),
    },
    {
      title: t('completedRows'),
      dataIndex: 'completed_rows',
      key: 'completed_rows',
      width: 100,
      render: (text) => text.toLocaleString(),
    },
    {
      title: t('successRows'),
      dataIndex: 'success_rows',
      key: 'success_rows',
      width: 100,
      render: (text) => text.toLocaleString(),
    },
    {
      title: t('failedRows'),
      dataIndex: 'failed_rows',
      key: 'failed_rows',
      width: 100,
      render: (text) => text.toLocaleString(),
    },
    {
      title: t('progress'),
      key: 'progress',
      width: 200,
      render: (_, record) => (
        <Progress
          percent={getProgressPercent(record)}
          size="small"
          status={getProgressStatus(record)}
        />
      ),
    },
  ];

  const calculateStats = () => {
    if (progressList.length === 0) {
      return {
        totalRows: 0,
        completedRows: 0,
        successRows: 0,
        failedRows: 0,
        processingRows: 0,
      };
    }

    return {
      totalRows: progressList.reduce((sum, p) => sum + p.total_rows, 0),
      completedRows: progressList.reduce((sum, p) => sum + p.completed_rows, 0),
      successRows: progressList.reduce((sum, p) => sum + p.success_rows, 0),
      failedRows: progressList.reduce((sum, p) => sum + p.failed_rows, 0),
      processingRows: progressList.reduce((sum, p) => sum + p.processing_rows, 0),
    };
  };

  const stats = calculateStats();
  const overallPercent = stats.totalRows === 0 ? 0 : Math.round((stats.completedRows / stats.totalRows) * 100);

  return (
    <div className="job-tracking">
      <div className="page-header">
        <h2>{t('jobTracking')}</h2>
      </div>

      <Card className="tracking-card" title={t('jobExecutionProgress')}>
        <Row gutter={[16, 16]} style={{ marginBottom: '28px' }}>
          <Col xs={24} md={12}>
            <span style={{ color: 'var(--text-muted)', marginRight: '12px', fontWeight: 600, fontSize: '13px', letterSpacing: '0.5px', textTransform: 'uppercase' }}>{t('selectJob')}:</span>
            <Select
              style={{ width: 'calc(100% - 80px)' }}
              placeholder={t('selectJobPlaceholder')}
              value={selectedJobId}
              onChange={setSelectedJobId}
              loading={jobsLoading}
              options={jobs.map(job => ({
                label: `${job.title} (ID: ${job.id})`,
                value: job.id
              }))}
            />
          </Col>
          <Col xs={24} md={12} style={{ textAlign: 'right' }}>
            <Space wrap>
              <Button
                type="primary"
                icon={<ReloadOutlined />}
                onClick={() => fetchProgress(selectedJobId)}
                loading={loading}
              >
                {t('refresh')}
              </Button>
              <Select
                style={{ width: '130px' }}
                value={autoRefresh}
                onChange={setAutoRefresh}
                options={[
                  { label: t('autoRefresh'), value: true },
                  { label: t('manualRefresh'), value: false }
                ]}
              />
              {autoRefresh && (
                <Select
                  style={{ width: '100px' }}
                  value={refreshInterval}
                  onChange={setRefreshInterval}
                  options={[
                    { label: `1${t('second')}`, value: 1000 },
                    { label: `2${t('second')}`, value: 2000 },
                    { label: `5${t('second')}`, value: 5000 },
                    { label: `10${t('second')}`, value: 10000 }
                  ]}
                />
              )}
            </Space>
          </Col>
        </Row>

        {selectedJobId && (
          <Row gutter={[16, 16]} style={{ marginBottom: '28px' }}>
            <Col xs={24} sm={12} md={4} lg={4}>
              <div className="stat-card">
                <Statistic
                  title={t('totalRows')}
                  value={stats.totalRows}
                  suffix={t('rowsUnit')}
                />
              </div>
            </Col>
            <Col xs={24} sm={12} md={4} lg={4}>
              <div className="stat-card">
                <Statistic
                  title={t('pendingRows')}
                  value={stats.totalRows - stats.completedRows}
                  suffix={t('rowsUnit')}
                />
              </div>
            </Col>
            <Col xs={24} sm={12} md={4} lg={4}>
              <div className="stat-card">
                <Statistic
                  title={t('completedRows')}
                  value={stats.completedRows}
                  suffix={t('rowsUnit')}
                />
              </div>
            </Col>
            <Col xs={24} sm={12} md={4} lg={4}>
              <div className="stat-card">
                <Statistic
                  title={t('successRows')}
                  value={stats.successRows}
                  suffix={t('rowsUnit')}
                  valueStyle={{ color: '#10b981' }}
                />
              </div>
            </Col>
            <Col xs={24} sm={12} md={4} lg={4}>
              <div className="stat-card">
                <Statistic
                  title={t('failedRows')}
                  value={stats.failedRows}
                  suffix={t('rowsUnit')}
                  valueStyle={{ color: '#ef4444' }}
                />
              </div>
            </Col>
          </Row>
        )}

        {selectedJobId && (
          <Row gutter={[16, 16]} style={{ marginBottom: '28px' }}>
            <Col span={24}>
              <div style={{ marginBottom: '12px', color: 'var(--text-secondary)', fontWeight: 600, fontSize: '14px', letterSpacing: '0.5px', textTransform: 'uppercase' }}>
                {t('overallProgress')}: <span style={{ color: 'var(--accent-cyan)', fontSize: '18px' }}>{overallPercent}%</span>
              </div>
              <Progress
                percent={overallPercent}
                strokeColor={{
                  '0%': '#00b8c4',
                  '100%': '#3b82f6',
                }}
                status={stats.failedRows > 0 ? 'exception' : (overallPercent === 100 ? 'success' : 'active')}
                strokeWidth={16}
                showInfo={true}
              />
            </Col>
          </Row>
        )}

        <Row gutter={[16, 16]}>
          <Col span={24}>
            <Spin spinning={loading}>
              <div className="table-container">
                <Table
                  columns={columns}
                  dataSource={progressList}
                  rowKey="projection_id"
                  pagination={false}
                  scroll={{ x: 1200 }}
                />
              </div>
            </Spin>
          </Col>
        </Row>
      </Card>
    </div>
  );
};

export default JobTracking;
