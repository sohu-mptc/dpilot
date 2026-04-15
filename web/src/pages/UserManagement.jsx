import React, { useState, useEffect } from 'react';
import { Table, Button, Modal, Form, Input, Select, Checkbox, message, Popconfirm, Space } from 'antd';
import { PlusOutlined, EditOutlined, DeleteOutlined, KeyOutlined, UserAddOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import {
  getAllUsers,
  getCurrentTeamUsers,
  getInviteCandidates,
  updateUser,
  updateCurrentTeamUser,
  deleteUser,
  deleteCurrentTeamUser,
  resetPassword,
  resetCurrentTeamUserPassword,
  inviteUserToTeam,
  inviteUserToCurrentTeam,
} from '../services/auth';
import { getAllTeams } from '../services/team';
import './UserManagement.css';

const { Option } = Select;
const ADMIN_USER_SCOPE_CURRENT = 'current_team';
const ADMIN_USER_SCOPE_ALL = 'all_users';
const ADMIN_USER_SCOPE_UNASSIGNED = 'unassigned_users';

const UserManagement = () => {
  const [users, setUsers] = useState([]);
  const [allUsers, setAllUsers] = useState([]);
  const [inviteCandidates, setInviteCandidates] = useState([]);
  const [teams, setTeams] = useState([]);
  const [loading, setLoading] = useState(false);
  const [modalVisible, setModalVisible] = useState(false);
  const [resetModalVisible, setResetModalVisible] = useState(false);
  const [inviteModalVisible, setInviteModalVisible] = useState(false);
  const [adminUserScope, setAdminUserScope] = useState(ADMIN_USER_SCOPE_CURRENT);
  const [editingUser, setEditingUser] = useState(null);
  const [resetUserId, setResetUserId] = useState(null);
  const [form] = Form.useForm();
  const [resetForm] = Form.useForm();
  const [inviteForm] = Form.useForm();
  const { t } = useTranslation();
  let user = {};
  try {
    const userStr = localStorage.getItem('user');
    user = userStr ? JSON.parse(userStr) : {};
  } catch (e) {
    console.error('解析用户信息失败:', e);
    localStorage.removeItem('user');
  }
  const savedCurrentTeam = localStorage.getItem('current_team');
  const userTeamNames = Array.isArray(user.teams) ? user.teams.map(team => team.name) : [];
  const currentTeam = savedCurrentTeam && userTeamNames.includes(savedCurrentTeam)
    ? savedCurrentTeam
    : (userTeamNames[0] || '');
  const isAdmin = user.role === 'sys_admin';
  const currentTeamMembership = Array.isArray(user.teams)
    ? user.teams.find(team => team.name === currentTeam)
    : null;
  const canManageCurrentTeamUsers = isAdmin || currentTeamMembership?.team_role === 'team_admin';
  const canInviteInCurrentView = currentTeam && (!isAdmin || adminUserScope === ADMIN_USER_SCOPE_CURRENT);
  const currentUserId = user?.id;

  const filterVisibleUsers = (data) => {
    const list = data || [];
    if (!isAdmin) {
      if (!currentTeam) {
        return list;
      }
      return list.filter(item => item.teams && item.teams.some(t => t.name === currentTeam));
    }

    if (adminUserScope === ADMIN_USER_SCOPE_ALL) {
      return list;
    }
    if (adminUserScope === ADMIN_USER_SCOPE_UNASSIGNED) {
      return list.filter(item => !item.teams || item.teams.length === 0);
    }
    if (!currentTeam) {
      return list;
    }
    return list.filter(item => item.teams && item.teams.some(t => t.name === currentTeam));
  };

  // Get current team info - from current logged-in user's team list (more reliable)
  const getCurrentTeamInfo = () => {
    if (!currentTeam || !user.teams) return null;
    // First look in user's teams
    let found = user.teams.find(t => t.name === currentTeam);
    if (found) return found;
    // If not found, look in full team list
    return Array.isArray(teams) ? teams.find(t => t.name === currentTeam) : null;
  };

  useEffect(() => {
    if (currentTeam && currentTeam !== savedCurrentTeam) {
      localStorage.setItem('current_team', currentTeam);
    }
    if (!canManageCurrentTeamUsers) {
      window.location.href = '/';
      return;
    }
    fetchUsers();
    fetchTeams();
  }, []);

  useEffect(() => {
    setUsers(filterVisibleUsers(allUsers));
  }, [allUsers, adminUserScope, currentTeam, isAdmin]);

  const fetchTeams = async () => {
    if (!isAdmin) {
      setTeams(Array.isArray(user.teams) ? user.teams : []);
      return;
    }

    try {
      const data = await getAllTeams();

      // Ensure teams is always an array
      if (Array.isArray(data)) {
        setTeams(data);
      } else if (data && Array.isArray(data.data)) {
        // If the returned data is an array wrapped in a data field
        setTeams(data.data);
      } else {
        console.warn('团队列表返回格式不正确:', data);
        setTeams([]);
      }
    } catch (error) {
      message.error(t('getTeamsFailed') || '获取团队列表失败');
      console.error('获取团队列表失败:', error);
      setTeams(Array.isArray(user.teams) ? user.teams : []);
    }
  };

  const fetchUsers = async () => {
    setLoading(true);
    try {
      const data = isAdmin ? await getAllUsers() : await getCurrentTeamUsers();
      // We need to save all users for invite dropdown selection
      setAllUsers(data || []);
      setUsers(filterVisibleUsers(data || []));
    } catch (error) {
      message.error(t('getUsersFailed'));
    } finally {
      setLoading(false);
    }
  };


  const handleEdit = (record) => {
    setEditingUser(record);
    let teamNames = record.teams ? record.teams.map(t => t.name) : [];
    const currentTeamRole = record.teams?.find(t => t.name === currentTeam)?.team_role;
    form.setFieldsValue({
      username: record.username,
      email: record.email,
      team_names: teamNames,
      is_current_team_admin: currentTeamRole === 'team_admin',
    });
    setModalVisible(true);
  };

  const handleDelete = async (id) => {
    if (id === currentUserId) {
      message.error(t('deleteUserFailed'));
      return;
    }
    try {
      const deleter = isAdmin ? deleteUser : deleteCurrentTeamUser;
      await deleter(id);
      message.success(t('deleteUserSuccess'));
      fetchUsers();
    } catch (error) {
      message.error(error.response?.data?.error || t('deleteUserFailed'));
    }
  };

  const handleResetPassword = (id) => {
    setResetUserId(id);
    resetForm.resetFields();
    setResetModalVisible(true);
  };

  const handleModalOk = async () => {
    try {
      const values = await form.validateFields();
      if (editingUser) {
        const updater = isAdmin ? updateUser : updateCurrentTeamUser;
        const payload = {
          email: values.email,
        };
        if (isAdmin) {
          payload.team_names = values.team_names;
        } else if (currentTeam) {
          payload.is_current_team_admin = Boolean(values.is_current_team_admin);
        }
        await updater(editingUser.id, payload);
        message.success(t('updateUserSuccess'));
        setModalVisible(false);
        fetchUsers();
      }
    } catch (error) {
      if (error.response) {
        message.error(error.response?.data?.error || t('operationFailed'));
      }
    }
  };

  const handleResetModalOk = async () => {
    try {
      const values = await resetForm.validateFields();
      const resetter = isAdmin ? resetPassword : resetCurrentTeamUserPassword;
      await resetter(resetUserId, values.new_password);
      message.success(t('resetPasswordSuccess'));
      setResetModalVisible(false);
    } catch (error) {
      message.error(error.response?.data?.error || t('resetPasswordFailed'));
    }
  };

  const handleInviteUser = () => {
    inviteForm.resetFields();
    fetchInviteCandidates();
  };

  const fetchInviteCandidates = async () => {
    try {
      const data = await getInviteCandidates();
      setInviteCandidates(Array.isArray(data) ? data : []);
      setInviteModalVisible(true);
    } catch (error) {
      message.error(error.response?.data?.error || (t('getUsersFailed') || '获取用户列表失败'));
    }
  };

  const handleInviteModalOk = async () => {
    try {
      const values = await inviteForm.validateFields();
      const inviter = isAdmin ? inviteUserToTeam : inviteUserToCurrentTeam;
      await inviter(values.user_id);
      message.success(t('inviteSuccess') || '邀请成功');
      setInviteModalVisible(false);
      fetchUsers();
    } catch (error) {
      message.error(error.response?.data?.error || (t('operationFailed') || '操作失败'));
    }
  };

  const columns = [
    {
      title: t('id'),
      dataIndex: 'id',
      key: 'id',
      width: 80,
    },
    {
      title: t('username'),
      dataIndex: 'username',
      key: 'username',
    },
    {
      title: t('email'),
      dataIndex: 'email',
      key: 'email',
    },
    {
      title: t('teams') || '团队',
      dataIndex: 'teams',
      key: 'teams',
      render: (teams) => (
        <Space size={[0, 4]} wrap>
          {teams && teams.length > 0 ? teams.map(team => (
            <span key={team.name} className={`team-tag team-${team.name}`}>
              {team.title}
            </span>
          )) : <span style={{ color: '#999' }}>{t('noTeam') || '未分配'}</span>}
        </Space>
      ),
    },
    {
      title: t('currentTeamRole') || '当前团队权限',
      key: 'current_team_role',
      render: (_, record) => {
        const currentTeamInfo = record.teams?.find(team => team.name === currentTeam);
        if (!currentTeamInfo) {
          return <span style={{ color: '#999' }}>-</span>;
        }
        return currentTeamInfo.team_role === 'team_admin'
          ? (t('teamAdmin') || 'team_admin')
          : (t('teamMember') || 'team_member');
      },
    },
    {
      title: t('createdAt'),
      dataIndex: 'created_at',
      key: 'created_at',
      render: (text) => new Date(text).toLocaleString(),
    },
    {
      title: t('actions'),
      key: 'action',
      render: (_, record) => {
        const isCurrentUser = record.id === currentUserId;

        return (
          <Space>
            <Button
              type="link"
              icon={<EditOutlined />}
              onClick={() => handleEdit(record)}
            >
              {t('edit')}
            </Button>
            <Button
              type="link"
              icon={<KeyOutlined />}
              onClick={() => handleResetPassword(record.id)}
            >
              {t('resetPassword')}
            </Button>
            {!isCurrentUser && (
              <Popconfirm
                title={t('confirmDelete')}
                description={t('confirmDeleteUser')}
                onConfirm={() => handleDelete(record.id)}
                okText={t('confirm')}
                cancelText={t('cancel')}
              >
                <Button type="link" danger icon={<DeleteOutlined />}>
                  {t('remove') || '移除'}
                </Button>
              </Popconfirm>
            )}
          </Space>
        );
      },
    },
  ];

  return (
    <div className="user-management">
      <div className="page-header">
        <div>
          <h2>{t('userManagement')}</h2>
          {currentTeam && adminUserScope === ADMIN_USER_SCOPE_CURRENT && (
            <div className="current-team-info">
              {t('currentTeam')}: <span className="current-team-name">
                {getCurrentTeamInfo()?.title || currentTeam}
              </span>
            </div>
          )}
        </div>
        <Space>
          {isAdmin && (
            <Select
              value={adminUserScope}
              onChange={setAdminUserScope}
              style={{ width: 180 }}
            >
              <Option value={ADMIN_USER_SCOPE_CURRENT}>
                {t('currentTeamUsers') || '当前团队用户'}
              </Option>
              <Option value={ADMIN_USER_SCOPE_ALL}>
                {t('allUsersScope') || '全部用户'}
              </Option>
              <Option value={ADMIN_USER_SCOPE_UNASSIGNED}>
                {t('unassignedUsers') || '无团队用户'}
              </Option>
            </Select>
          )}
          {canInviteInCurrentView && (
            <Button
              type="primary"
              icon={<UserAddOutlined />}
              onClick={handleInviteUser}
            >
              {t('inviteUser') || '邀请用户'}
            </Button>
          )}
        </Space>
      </div>

      <div className="table-container">
        <Table
          columns={columns}
          dataSource={users}
          rowKey="id"
          loading={loading}
          pagination={{ pageSize: 10 }}
        />
      </div>

      <Modal
        title={t('editUser')}
        open={modalVisible}
        onOk={handleModalOk}
        onCancel={() => setModalVisible(false)}
        okText={t('confirm')}
        cancelText={t('cancel')}
        style={{ maxHeight: '80vh' }}
        bodyStyle={{ overflowY: 'auto', maxHeight: 'calc(80vh - 108px)' }}
      >
        <Form form={form} layout="vertical">
          <Form.Item
            name="username"
            label={t('username')}
            rules={[{ required: true, message: t('enterUsername') }]}
          >
            <Input disabled={true} />
          </Form.Item>

          <Form.Item
            name="email"
            label={t('email')}
            rules={[{ type: 'email', message: t('invalidEmail') }]}
          >
            <Input />
          </Form.Item>

          {!isAdmin && currentTeam && (
            <Form.Item
              name="is_current_team_admin"
              valuePropName="checked"
            >
              <Checkbox>{t('currentTeamAdmin') || '设为当前团队的 team_admin'}</Checkbox>
            </Form.Item>
          )}

          {isAdmin && (
            <Form.Item
              name="team_names"
              label={t('teams') || '团队'}
              rules={[{ required: true, message: t('requiredField') || '请至少选择一个团队' }]}
            >
              <Select
                mode="multiple"
                placeholder={t('selectTeams') || '选择团队'}
                notFoundContent={!Array.isArray(teams) || teams.length === 0 ? '暂无团队数据，请先创建团队' : '加载中...'}
              >
                {Array.isArray(teams) && teams.map(team => (
                  <Option key={team.name} value={team.name}>
                    {team.title}
                  </Option>
                ))}
              </Select>
            </Form.Item>
          )}
        </Form>
      </Modal>

      <Modal
        title={t('resetPassword')}
        open={resetModalVisible}
        onOk={handleResetModalOk}
        onCancel={() => setResetModalVisible(false)}
        okText={t('confirm')}
        cancelText={t('cancel')}
      >
        <Form form={resetForm} layout="vertical">
          <Form.Item
            name="new_password"
            label={t('newPassword')}
            rules={[{ required: true, message: t('enterNewPassword') }]}
          >
            <Input.Password />
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        title={t('inviteUser') || '邀请用户'}
        open={inviteModalVisible}
        onOk={handleInviteModalOk}
        onCancel={() => setInviteModalVisible(false)}
        okText={t('confirm')}
        cancelText={t('cancel')}
      >
        <Form form={inviteForm} layout="vertical">
          <Form.Item
            name="user_id"
            label={t('user') || '用户'}
            rules={[{ required: true, message: t('selectUser') || '请选择要邀请的用户' }]}
          >
            <Select
              placeholder={t('selectUser') || '选择未加入当前团队的用户'}
              notFoundContent={t('noData') || '暂无可邀请用户'}
            >
              {inviteCandidates.map(user => (
                <Option key={user.id} value={user.id}>
                  {user.username} ({user.email || '-'})
                </Option>
              ))}
            </Select>
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
};

export default UserManagement;
