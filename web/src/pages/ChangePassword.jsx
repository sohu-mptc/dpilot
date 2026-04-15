import React, { useState } from 'react';
import { Card, Form, Input, Button, message } from 'antd';
import { LockOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { changePassword } from '../services/auth';
import './ChangePassword.css';

const ChangePassword = () => {
  const [loading, setLoading] = useState(false);
  const [form] = Form.useForm();
  const { t } = useTranslation();

  const onFinish = async (values) => {
    if (values.new_password !== values.confirm_password) {
      message.error(t('passwordMismatch'));
      return;
    }

    setLoading(true);
    try {
      await changePassword(values.old_password, values.new_password);
      message.success(t('passwordChangeSuccess'));
      setTimeout(() => {
        localStorage.removeItem('token');
        localStorage.removeItem('user');
        window.location.href = '/login';
      }, 1500);
    } catch (error) {
      message.error(error.response?.data?.error || t('passwordChangeFailed'));
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="change-password-container">
      <Card title={t('changePassword')} className="change-password-card">
        <Form
          form={form}
          layout="vertical"
          onFinish={onFinish}
          autoComplete="off"
        >
          <Form.Item
            name="old_password"
            label={t('oldPassword')}
            rules={[{ required: true, message: t('enterOldPassword') }]}
          >
            <Input.Password
              prefix={<LockOutlined />}
              placeholder={t('enterOldPassword')}
              size="large"
            />
          </Form.Item>

          <Form.Item
            name="new_password"
            label={t('newPassword')}
            rules={[
              { required: true, message: t('enterNewPassword') },
              { min: 6, message: t('passwordMinLength') },
            ]}
          >
            <Input.Password
              prefix={<LockOutlined />}
              placeholder={t('enterNewPassword')}
              size="large"
            />
          </Form.Item>

          <Form.Item
            name="confirm_password"
            label={t('confirmNewPassword')}
            rules={[{ required: true, message: t('enterConfirmNewPassword') }]}
          >
            <Input.Password
              prefix={<LockOutlined />}
              placeholder={t('enterConfirmNewPassword')}
              size="large"
            />
          </Form.Item>

          <Form.Item>
            <Button
              type="primary"
              htmlType="submit"
              loading={loading}
              block
              size="large"
            >
              {t('confirmChange')}
            </Button>
          </Form.Item>
        </Form>
      </Card>
    </div>
  );
};

export default ChangePassword;
