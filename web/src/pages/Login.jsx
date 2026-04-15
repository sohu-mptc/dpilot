import React, { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { Form, Input, Button, Card, Select, Space, App } from 'antd';
import { UserOutlined, LockOutlined, GlobalOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { getLoginMeta, login } from '../services/auth';
import { useTheme } from '../theme';
import './Login.css';

const { Option } = Select;

const Login = () => {
  const [loading, setLoading] = useState(false);
  const [showDefaultAdminHint, setShowDefaultAdminHint] = useState(false);
  const navigate = useNavigate();
  const { t } = useTranslation();
  const { language, changeLanguage, supportedLanguages } = useTheme();
  const { message } = App.useApp();

  useEffect(() => {
    const loadLoginMeta = async () => {
      try {
        const response = await getLoginMeta();
        setShowDefaultAdminHint(Boolean(response.show_default_admin_hint));
      } catch (error) {
        setShowDefaultAdminHint(false);
      }
    };

    loadLoginMeta();
  }, []);

  const onFinish = async (values) => {
    setLoading(true);
    try {
      const response = await login(values.username, values.password);
      // Check if user belongs to any team
      if (!response.user.teams || response.user.teams.length === 0) {
        message.error(t('loginFailedNoTeam') || '用户不属于任何团队，无法登录');
        return;
      }
      localStorage.setItem('token', response.token);
      localStorage.setItem('user', JSON.stringify(response.user));
      // After login, always switch to the current user's first valid team to avoid using previous user's team context
      localStorage.setItem('current_team', response.user.teams[0].name);
      message.success(t('loginSuccess'));
      navigate(response.user.must_change_password ? '/change-password' : '/');
    } catch (error) {
      message.error(error.response?.data?.error || t('loginFailed'));
    } finally {
      setLoading(false);
    }
  };

  const handleLanguageChange = (value) => {
    changeLanguage(value);
  };

  return (
    <div className="login-container">
      <div className="login-background"></div>
      <div className="language-switcher">
        <Select
          value={language}
          onChange={handleLanguageChange}
          size="large"
          style={{ width: 140 }}
          prefix={<GlobalOutlined />}
        >
          {Object.values(supportedLanguages).map((lang) => (
            <Option key={lang.value} value={lang.value}>
              <Space>
                <span>{lang.icon}</span>
                <span>{lang.label}</span>
              </Space>
            </Option>
          ))}
        </Select>
      </div>
      <Card className="login-card" variant="borderless">
        <div className="login-header">
          <h1 className="login-title">{t('loginTitle')}</h1>
          <p className="login-subtitle">{t('loginSubtitle')}</p>
        </div>
        <Form
          name="login"
          onFinish={onFinish}
          autoComplete="off"
          size="large"
        >
          <Form.Item
            name="username"
            rules={[{ required: true, message: t('enterUsername') }]}
          >
            <Input
              prefix={<UserOutlined />}
              placeholder={t('username')}
            />
          </Form.Item>

          <Form.Item
            name="password"
            rules={[{ required: true, message: t('enterPassword') }]}
          >
            <Input.Password
              prefix={<LockOutlined />}
              placeholder={t('password')}
            />
          </Form.Item>

          <Form.Item>
            <Button
              type="primary"
              htmlType="submit"
              loading={loading}
              block
              className="login-button"
            >
              {t('login')}
            </Button>
          </Form.Item>
        </Form>
        {showDefaultAdminHint && (
          <div className="login-footer">
            <p>{t('defaultAdminAccount')}</p>
          </div>
        )}
      </Card>
    </div>
  );
};

export default Login;
