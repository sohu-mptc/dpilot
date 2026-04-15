import React, { useState, useEffect } from 'react';
import { Card, Form, Input, Select, Button, message, Space, Tabs, Descriptions, Tag } from 'antd';
import { SaveOutlined, ApiOutlined, DatabaseOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import {
  getDifyConfig,
  saveDifyConfig,
  testDifyConnection,
  getN8NConfig,
  saveN8NConfig,
  testN8NConnection,
  getDPilotDBConfig,
} from '../services/config';
import './ServiceConfig.css';

const { Option } = Select;
const { TabPane } = Tabs;

const ServiceConfig = () => {
  const [difyForm] = Form.useForm();
  const [n8nForm] = Form.useForm();
  const [difyLoading, setDifyLoading] = useState(false);
  const [n8nLoading, setN8nLoading] = useState(false);
  const [difyTestLoading, setDifyTestLoading] = useState(false);
  const [n8nTestLoading, setN8nTestLoading] = useState(false);
  const [dpilotDBConfig, setDPilotDBConfig] = useState(null);
  const [hasPassword, setHasPassword] = useState(false);
  const { t } = useTranslation();
  let user = {};
  try {
    const userStr = localStorage.getItem('user');
    user = userStr ? JSON.parse(userStr) : {};
  } catch (e) {
    console.error('解析用户信息失败:', e);
    localStorage.removeItem('user');
  }
  const isSysAdmin = user?.role === 'sys_admin';

  const validatePlatformURL = (_, value) => {
    if (!value) {
      return Promise.resolve();
    }

    try {
      const parsed = new URL(value);
      if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') {
        return Promise.reject(new Error(t('invalidPlatformUrl')));
      }
      return Promise.resolve();
    } catch {
      return Promise.reject(new Error(t('invalidPlatformUrl')));
    }
  };

  useEffect(() => {
    fetchDifyConfig();
    fetchN8NConfig();
    fetchDPilotDBConfig();
  }, []);

  const fetchDifyConfig = async () => {
    try {
      const response = await getDifyConfig();
      if (response.data) {
        const config = { ...response.data };
        // Check if password exists
        if (config.db_password && config.db_password !== '') {
          setHasPassword(true);
          // Remove password from form data, don't set it in the form
          delete config.db_password;
        } else {
          setHasPassword(false);
        }
        difyForm.setFieldsValue(config);
      }
    } catch (error) {
      console.error('Failed to get Dify config', error);
    }
  };

  const fetchN8NConfig = async () => {
    try {
      const response = await getN8NConfig();
      if (response.data) {
        n8nForm.setFieldsValue(response.data);
      }
    } catch (error) {
      console.error('Failed to get N8N config', error);
    }
  };

  const fetchDPilotDBConfig = async () => {
    try {
      const response = await getDPilotDBConfig();
      if (response.data) {
        setDPilotDBConfig(response.data);
      }
    } catch (error) {
      console.error('Failed to get DPilot DB config', error);
    }
  };

  const renderDPilotDBConfig = () => (
    <div className="dpilot-db-config config-form">
      <Card title={t('dpilotDbConfig')} className="config-card">
        {dpilotDBConfig ? (
          <Descriptions bordered column={1} size="middle">
            <Descriptions.Item label={t('dbType')}>
              {dpilotDBConfig.type}
            </Descriptions.Item>
            {dpilotDBConfig.type !== 'sqlite' && (
              <>
                <Descriptions.Item label={t('dbHost')}>
                  {dpilotDBConfig.host}
                </Descriptions.Item>
                <Descriptions.Item label={t('dbPort')}>
                  {dpilotDBConfig.port}
                </Descriptions.Item>
                <Descriptions.Item label={t('dbUser')}>
                  {dpilotDBConfig.user}
                </Descriptions.Item>
                <Descriptions.Item label={t('dbPassword')}>
                  {dpilotDBConfig.password}
                </Descriptions.Item>
                <Descriptions.Item label={t('dbConnectTimeout')}>
                  {dpilotDBConfig.connect_timeout} {t('seconds')}
                </Descriptions.Item>
                <Descriptions.Item label={t('dbSslMode')}>
                  {dpilotDBConfig.ssl_mode}
                </Descriptions.Item>
              </>
            )}
          </Descriptions>
        ) : (
          <div style={{ textAlign: 'center', padding: '40px' }}>
            {t('loadConfig')}
          </div>
        )}
      </Card>
    </div>
  );

  const handleDifySave = async () => {
    try {
      const values = await difyForm.validateFields();
      const configData = {
        ...values,
        db_port: parseInt(values.db_port, 10),
      };
      // If password exists but user didn't enter a new one, send ******
      if (hasPassword && !configData.db_password) {
        configData.db_password = '******';
      }
      setDifyLoading(true);
      await saveDifyConfig(configData);
      message.success(t('saveConfigSuccess', { platform: 'Dify' }));
      fetchDifyConfig();
    } catch (error) {
      if (error.response) {
        message.error(error.response?.data?.error || t('saveConfigFailed'));
      }
    } finally {
      setDifyLoading(false);
    }
  };

  const handleN8NSave = async () => {
    try {
      const values = await n8nForm.validateFields();
      setN8nLoading(true);
      await saveN8NConfig(values);
      message.success(t('saveConfigSuccess', { platform: 'N8N' }));
      fetchN8NConfig();
    } catch (error) {
      if (error.response) {
        message.error(error.response?.data?.error || t('saveConfigFailed'));
      }
    } finally {
      setN8nLoading(false);
    }
  };

  const handleN8NTest = async () => {
    try {
      const values = await n8nForm.validateFields();
      setN8nTestLoading(true);
      await testN8NConnection(values);
      message.success(t('testConnectionSuccess'));
    } catch (error) {
      message.error(error.response?.data?.error || t('testConnectionFailed'));
    } finally {
      setN8nTestLoading(false);
    }
  };

  const handleDifyTest = async () => {
    try {
      const values = await difyForm.validateFields();
      const configData = {
        ...values,
        db_port: parseInt(values.db_port, 10),
      };
      // If password exists but user didn't enter a new one, send ******
      if (hasPassword && !configData.db_password) {
        configData.db_password = '******';
      }
      setDifyTestLoading(true);
      await testDifyConnection(configData);
      message.success(t('testConnectionSuccess'));
    } catch (error) {
      message.error(error.response?.data?.error || t('testConnectionFailed'));
    } finally {
      setDifyTestLoading(false);
    }
  };

  const renderConfigForm = (form, onSave, onTest, saveLoading, testLoading, platform) => (
    <Form form={form} layout="vertical" className="config-form">
      <Card title={t('platformConfig', { platform })} className="config-card">
        <Form.Item
          name="platform_url"
          label={t('platformUrl')}
          rules={[
            { required: true, message: t('enterPlatformUrl') },
            { validator: validatePlatformURL },
          ]}
        >
          <Input placeholder="https://example.com" size="large" readOnly={!isSysAdmin} />
        </Form.Item>
      </Card>

      {platform === 'Dify' && (
        <Card title={t('databaseConfig')} className="config-card">
          <Form.Item
            name="db_datasource"
            label={t('datasourceType')}
            rules={[{ required: true, message: t('selectDatasourceType') }]}
          >
            <Select placeholder={t('selectDatasourceType')} size="large" disabled={!isSysAdmin}>
              <Option value="mysql">MySQL</Option>
              <Option value="postgres">PostgreSQL</Option>
            </Select>
          </Form.Item>

          <Form.Item
            name="db_host"
            label={t('hostAddress')}
            rules={[{ required: true, message: t('enterHostAddress') }]}
          >
            <Input placeholder="localhost" size="large" readOnly={!isSysAdmin} />
          </Form.Item>

          <Form.Item
            name="db_port"
            label={t('port')}
            rules={[{ required: true, message: t('enterPort') }]}
          >
            <Input placeholder="5432" size="large" readOnly={!isSysAdmin} />
          </Form.Item>

          <Form.Item
            name="db_user"
            label={t('username')}
            rules={[{ required: true, message: t('enterUsername') }]}
          >
            <Input placeholder="postgres" size="large" readOnly={!isSysAdmin} />
          </Form.Item>

          <Form.Item
            name="db_password"
            label={
              <span>
                {t('password')}
                {hasPassword && (
                  <Tag color="success" style={{ marginLeft: 8 }}>
                    已设置
                  </Tag>
                )}
              </span>
            }
            rules={[{ required: !hasPassword, message: t('enterPasswordForDb') }]}
            extra={hasPassword ? '如需修改请输入新密码，不修改请留空' : ''}
          >
            <Input.Password
              placeholder={hasPassword ? '留空表示不修改密码' : t('enterPasswordForDb')}
              size="large"
              readOnly={!isSysAdmin}
            />
          </Form.Item>

        </Card>
      )}

      <div className="form-actions">
        <Space size="large">
          {onTest && (
            <Button
              type="default"
              icon={<ApiOutlined />}
              onClick={onTest}
              loading={testLoading}
              size="large"
              disabled={!isSysAdmin}
            >
              {t('testConnection')}
            </Button>
          )}
          <Button
            type="primary"
            icon={<SaveOutlined />}
            onClick={onSave}
            loading={saveLoading}
            size="large"
            disabled={!isSysAdmin}
          >
            {t('saveConfig')}
          </Button>
        </Space>
      </div>
    </Form>
  );

  return (
    <div className="service-config">
      <div className="page-header">
        <h2>{t('serviceConfig')}</h2>
      </div>

      <Tabs defaultActiveKey="dpilotdb" size="large" className="config-tabs">
        <TabPane tab={<span style={{ marginLeft: '16px' }}><DatabaseOutlined /> {t('dpilotDb')}</span>} key="dpilotdb">
          {renderDPilotDBConfig()}
        </TabPane>
        <TabPane tab={t('difyConfig')} key="dify">
          {renderConfigForm(
            difyForm,
            handleDifySave,
            handleDifyTest,
            difyLoading,
            difyTestLoading,
            'Dify'
          )}
        </TabPane>
        <TabPane tab={t('n8nConfig')} key="n8n">
          <Form form={n8nForm} layout="vertical" className="config-form">
            <Card title={t('platformConfig', { platform: 'N8N' })} className="config-card">
              <Form.Item
                name="platform_url"
                label={t('platformUrl')}
                rules={[
                  { required: true, message: t('enterPlatformUrl') },
                  { validator: validatePlatformURL },
                ]}
              >
                <Input placeholder="https://example.com" size="large" readOnly={!isSysAdmin} />
              </Form.Item>
            </Card>
            <div className="form-actions">
              <Space size="large">
                <Button
                  type="default"
                  icon={<ApiOutlined />}
                  onClick={handleN8NTest}
                  loading={n8nTestLoading}
                  size="large"
                  disabled={!isSysAdmin}
                >
                  {t('testConnection')}
                </Button>
                <Button
                  type="primary"
                  icon={<SaveOutlined />}
                  onClick={handleN8NSave}
                  loading={n8nLoading}
                  size="large"
                  disabled={!isSysAdmin}
                >
                  {t('saveConfig')}
                </Button>
              </Space>
            </div>
          </Form>
        </TabPane>
      </Tabs>
    </div>
  );
};

export default ServiceConfig;
