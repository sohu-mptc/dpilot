import React, { useState, useEffect } from 'react';
import { Table, Button, Modal, Form, Input, Select, Checkbox, message, Popconfirm, Space, Tag } from 'antd';
import { PlusOutlined, EditOutlined, DeleteOutlined, SettingOutlined } from '@ant-design/icons';

const { Option } = Select;
import { useTranslation } from 'react-i18next';
import { getAllTeams, createTeam, updateTeam, deleteTeam } from '../services/team';
import { createUser, getAllUsers, updateUserRoleInTeam } from '../services/auth';
import './TeamManagement.css';

const TeamManagement = () => {
  const ADMIN_TEAM_NAME = 'admin_team';
  const [teams, setTeams] = useState([]);
  const [users, setUsers] = useState([]);
  const [loading, setLoading] = useState(false);
  const [teamModalVisible, setTeamModalVisible] = useState(false);
  const [userModalVisible, setUserModalVisible] = useState(false);
  const [memberModalVisible, setMemberModalVisible] = useState(false);
  const [settingModalVisible, setSettingModalVisible] = useState(false);
  const [currentTeamMembers, setCurrentTeamMembers] = useState([]);
  const [currentViewingTeam, setCurrentViewingTeam] = useState(null);
  const [settingTeam, setSettingTeam] = useState(null);
  const [editingTeam, setEditingTeam] = useState(null);
  const [teamForm] = Form.useForm();
  const [userForm] = Form.useForm();
  const [settingForm] = Form.useForm();
  const { t } = useTranslation();
  const currentTeam = localStorage.getItem('current_team');
  let user = {};
  try {
    const userStr = localStorage.getItem('user');
    user = userStr ? JSON.parse(userStr) : {};
  } catch (e) {
    console.error('解析用户信息失败:', e);
    localStorage.removeItem('user');
  }

  useEffect(() => {
    fetchTeams();
    fetchUsers();
  }, []);

  const fetchTeams = async () => {
    setLoading(true);
    try {
      const data = await getAllTeams();

      // Ensure teams is always an array
      if (Array.isArray(data)) {
        setTeams(data);
      } else if (data && Array.isArray(data.data)) {
        setTeams(data.data);
      } else {
        console.warn('Team list returned in unexpected format:', data);
        setTeams([]);
      }
    } catch (error) {
      message.error(t('getTeamsFailed') || '获取团队列表失败');
      console.error('Failed to fetch team list:', error);
      setTeams([]);
    } finally {
      setLoading(false);
    }
  };

  const fetchUsers = async () => {
    try {
      const data = await getAllUsers();
      // Ensure users is always an array
      if (Array.isArray(data)) {
        setUsers(data);
      } else if (data && Array.isArray(data.data)) {
        setUsers(data.data);
      } else {
        console.warn('User list returned in unexpected format:', data);
        setUsers([]);
      }
    } catch (error) {
      message.error(t('getUsersFailed') || '获取用户列表失败');
      console.error('Failed to fetch user list:', error);
      setUsers([]);
    }
  };

  const handleCreateTeam = () => {
    setEditingTeam(null);
    teamForm.resetFields();
    setTeamModalVisible(true);
  };

  const handleCreateUser = () => {
    userForm.resetFields();
    // When creating a new user, leave team default empty for manual selection
    userForm.setFieldsValue({ team_names: [], is_team_admin: false });
    setUserModalVisible(true);
  };

  const handleEdit = (record) => {
    setEditingTeam(record);
    // Get current team members
    const currentMembers = users
      .filter(user => user.teams?.some(t => t.name === record.name))
      .map(user => user.id);
    teamForm.setFieldsValue({
      name: record.name,
      title: record.title,
      member_ids: currentMembers,
    });
    setTeamModalVisible(true);
  };

  const handleDelete = async (name) => {
    try {
      await deleteTeam(name);
      message.success(t('deleteTeamSuccess') || '删除团队成功');
      fetchTeams();
    } catch (error) {
      message.error(error.response?.data?.error || (t('deleteTeamFailed') || '删除团队失败'));
    }
  };

  const handleTeamModalOk = async () => {
    try {
      const values = await teamForm.validateFields();
      if (editingTeam) {
        await updateTeam(editingTeam.name, {
          title: values.title,
          member_ids: values.member_ids || [],
        });
        message.success(t('updateTeamSuccess') || '更新团队成功');
      } else {
        await createTeam(values);
        message.success(t('createTeamSuccess') || '创建团队成功');
      }
      setTeamModalVisible(false);
      fetchTeams();
      // Refresh user list, update member statistics
      fetchUsers();
    } catch (error) {
      if (error.response) {
        message.error(error.response?.data?.error || (t('operationFailed') || '操作失败'));
      }
    }
  };

  const handleUserModalOk = async () => {
    try {
      const values = await userForm.validateFields();
      await createUser({
        username: values.username,
        password: values.password,
        email: values.email,
        team_names: values.team_names,
        is_team_admin: Boolean(values.is_team_admin),
      });
      message.success(t('createUserSuccess') || '创建用户成功');
      setUserModalVisible(false);
      userForm.resetFields();
      // Refresh user list
      fetchUsers();
    } catch (error) {
      if (error.response) {
        message.error(error.response?.data?.error || (t('operationFailed') || '操作失败'));
      }
    }
  };

  // Get team member count
  const getTeamMemberCount = (teamName) => {
    return users.filter(user => user.teams?.some(team => team.name === teamName)).length;
  };

  // View team members
  const handleViewMembers = (team) => {
    const members = users.filter(user => user.teams?.some(t => t.name === team.name));
    setCurrentViewingTeam(team);
    setCurrentTeamMembers(members);
    setMemberModalVisible(true);
  };

  const getMemberRoleInTeam = (member, teamName) => {
    return member.teams?.find(team => team.name === teamName)?.team_role;
  };

  const getTeamMembers = (teamName) => {
    return users.filter(item => item.teams?.some(team => team.name === teamName));
  };

  const handleOpenSettings = (team) => {
    const members = getTeamMembers(team.name);
    const currentAdmins = members
      .filter(member => getMemberRoleInTeam(member, team.name) === 'team_admin')
      .map(member => member.id);

    setSettingTeam(team);
    settingForm.setFieldsValue({
      team_admin_user_ids: currentAdmins,
    });
    setSettingModalVisible(true);
  };

  const handleSettingModalOk = async () => {
    try {
      const values = await settingForm.validateFields();
      const selectedUserIds = values.team_admin_user_ids || [];
      const members = getTeamMembers(settingTeam.name);
      const currentAdminIds = members
        .filter(member => getMemberRoleInTeam(member, settingTeam.name) === 'team_admin')
        .map(member => member.id);

      for (const adminId of currentAdminIds) {
        if (!selectedUserIds.includes(adminId)) {
          await updateUserRoleInTeam(adminId, { is_current_team_admin: false }, settingTeam.name);
        }
      }

      for (const userId of selectedUserIds) {
        if (!currentAdminIds.includes(userId)) {
          await updateUserRoleInTeam(userId, { is_current_team_admin: true }, settingTeam.name);
        }
      }

      message.success(t('updateTeamAdminSuccess') || '设置团队管理员成功');
      setSettingModalVisible(false);
      setSettingTeam(null);
      settingForm.resetFields();
      fetchUsers();
    } catch (error) {
      if (error.response) {
        message.error(error.response?.data?.error || (t('updateTeamAdminFailed') || '设置团队管理员失败'));
      }
    }
  };

  const columns = [
    {
      title: t('id') || 'ID',
      dataIndex: 'id',
      key: 'id',
      width: 80,
    },
    {
      title: t('teamName') || '团队标识',
      dataIndex: 'name',
      key: 'name',
    },
    {
      title: t('teamTitle') || '显示名称',
      dataIndex: 'title',
      key: 'title',
    },
    {
      title: t('isAdmin') || '管理组',
      dataIndex: 'name',
      key: 'is_admin',
      render: (name) => (
        <span style={{ color: name === ADMIN_TEAM_NAME ? '#1890ff' : 'inherit' }}>
          {name === ADMIN_TEAM_NAME ? (t('yes') || '是') : (t('no') || '否')}
        </span>
      ),
    },
    {
      title: t('memberCount', '成员人数'),
      key: 'member_count',
      width: 120,
      align: 'center',
      render: (_, record) => {
        const count = getTeamMemberCount(record.name);
        return (
          <Button
            type="link"
            onClick={() => handleViewMembers(record)}
            style={{ padding: 0 }}
          >
            {count}
          </Button>
        );
      },
    },
    {
      title: t('createdAt') || '创建时间',
      dataIndex: 'created_at',
      key: 'created_at',
      render: (text) => new Date(text).toLocaleString(),
    },
    {
      title: t('actions') || '操作',
      key: 'action',
      render: (_, record) => (
        <Space>
          <Button
            type="link"
            icon={<EditOutlined />}
            onClick={() => handleEdit(record)}
          >
            {t('edit') || '编辑'}
          </Button>
          <Button
            type="link"
            icon={<SettingOutlined />}
            onClick={() => handleOpenSettings(record)}
          >
            {t('settings') || '设置'}
          </Button>
          {record.name !== ADMIN_TEAM_NAME ? (
            <Popconfirm
              title={t('confirmDelete') || '确认删除'}
              description={t('confirmDeleteTeam') || '确定要删除这个团队吗？'}
              onConfirm={() => handleDelete(record.name)}
              okText={t('confirm') || '确认'}
              cancelText={t('cancel') || '取消'}
            >
              <Button type="link" danger icon={<DeleteOutlined />}>
                {t('delete') || '删除'}
              </Button>
            </Popconfirm>
          ) : (
            <Button type="link" danger icon={<DeleteOutlined />} disabled>
              {t('delete') || '删除'}
            </Button>
          )}
        </Space>
      ),
    },
  ];

  return (
    <div className="team-management">
      <div className="page-header">
        <div>
          <h2>{t('teamManagement') || '团队管理'}</h2>
          {currentTeam && (
            <div className="current-team-info">
              {t('currentTeam')}: <span className="current-team-name">
                {user.teams?.find(t => t.name === currentTeam)?.title || currentTeam}
              </span>
            </div>
          )}
        </div>
        <Space>
          <Button
            type="primary"
            icon={<PlusOutlined />}
            onClick={handleCreateTeam}
          >
            {t('newTeam') || '新建团队'}
          </Button>
          {currentTeam && (
            <Button
              type="primary"
              icon={<PlusOutlined />}
              onClick={handleCreateUser}
            >
              {t('newUser') || '新建用户'}
            </Button>
          )}
        </Space>
      </div>

      <div className="table-container">
        <Table
          columns={columns}
          dataSource={teams}
          rowKey="id"
          loading={loading}
          pagination={{ pageSize: 10 }}
        />
      </div>

      <Modal
        title={editingTeam ? (t('editTeam') || '编辑团队') : (t('newTeam') || '新建团队')}
        open={teamModalVisible}
        onOk={handleTeamModalOk}
        onCancel={() => setTeamModalVisible(false)}
        okText={t('confirm') || '确认'}
        cancelText={t('cancel') || '取消'}
      >
        <Form form={teamForm} layout="vertical">
          <Form.Item
            name="name"
            label={t('teamName') || '团队标识'}
            rules={[{ required: true, message: t('enterTeamName') || '请输入团队标识' }]}
          >
            <Input disabled={!!editingTeam} placeholder="唯一标识团队，只能包含字母、数字、下划线" />
          </Form.Item>

          <Form.Item
            name="title"
            label={t('teamTitle', '显示名称')}
            rules={[{ required: true, message: t('enterTeamTitle', '请输入显示名称') }]}
          >
            <Input placeholder="在页面上显示的名称" />
          </Form.Item>

          {/* 编辑团队时显示成员选择 */}
          {editingTeam && (
            <Form.Item
              name="member_ids"
              label={t('teamMembers', '团队成员')}
              rules={[{ required: false, message: t('selectTeamMembers', '请选择团队成员') }]}
            >
              <Select
                mode="multiple"
                placeholder={t('selectMembers', '选择团队成员')}
                style={{ width: '100%' }}
              >
                {users.map(user => (
                  <Option key={user.id} value={user.id}>
                    {user.username} {user.email ? `(${user.email})` : ''}
                  </Option>
                ))}
              </Select>
            </Form.Item>
          )}
        </Form>
      </Modal>

      <Modal
        title={t('newUser') || '新建用户'}
        open={userModalVisible}
        onOk={handleUserModalOk}
        onCancel={() => setUserModalVisible(false)}
        okText={t('confirm') || '确认'}
        cancelText={t('cancel') || '取消'}
      >
        <Form form={userForm} layout="vertical">
          <Form.Item
            name="username"
            label={t('username')}
            rules={[{ required: true, message: t('enterUsername') || '请输入用户名' }]}
          >
            <Input placeholder="用户名" />
          </Form.Item>

          <Form.Item
            name="password"
            label={t('password')}
            rules={[{ required: true, message: t('enterPassword') || '请输入密码' }]}
          >
            <Input.Password placeholder="密码" />
          </Form.Item>

          <Form.Item
            name="email"
            label={t('email')}
            rules={[{ type: 'email', message: t('invalidEmail') || '请输入有效的邮箱地址' }]}
          >
            <Input placeholder="邮箱地址（可选）" />
          </Form.Item>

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

          <Form.Item
            name="is_team_admin"
            valuePropName="checked"
          >
            <Checkbox>{t('joinAsTeamAdmin') || '将该用户设为所选团队的 team_admin'}</Checkbox>
          </Form.Item>
        </Form>
      </Modal>

      {/* 团队成员列表弹窗 */}
      <Modal
        title={`${currentViewingTeam?.title || ''} 成员列表`}
        open={memberModalVisible}
        onCancel={() => setMemberModalVisible(false)}
        footer={null}
        width={600}
      >
        <Table
          columns={[
            {
              title: t('username', '用户名'),
              dataIndex: 'username',
              key: 'username',
            },
            {
              title: t('email', '邮箱'),
              dataIndex: 'email',
              key: 'email',
              render: (email) => email || '-',
            },
            {
              title: t('createdAt', '加入时间'),
              dataIndex: 'created_at',
              key: 'created_at',
              render: (text) => new Date(text).toLocaleString(),
            },
            {
              title: t('currentTeamRole', '当前团队权限'),
              key: 'current_team_role',
              render: (_, record) => {
                const teamRole = getMemberRoleInTeam(record, currentViewingTeam?.name);
                if (!teamRole) {
                  return <span style={{ color: '#999' }}>-</span>;
                }
                if (teamRole === 'team_admin') {
                  return <Tag color="blue">{t('teamAdmin', 'team_admin')}</Tag>;
                }
                return t('teamMember', 'team_member');
              },
            },
          ]}
          dataSource={currentTeamMembers}
          rowKey="id"
          pagination={{ pageSize: 10 }}
        />
      </Modal>

      <Modal
        title={`${settingTeam?.title || ''} ${t('settings') || '设置'}`}
        open={settingModalVisible}
        onOk={handleSettingModalOk}
        onCancel={() => {
          setSettingModalVisible(false);
          setSettingTeam(null);
          settingForm.resetFields();
        }}
        okText={t('save') || '保存'}
        cancelText={t('cancel') || '取消'}
      >
        <Form form={settingForm} layout="vertical">
          <Form.Item
            name="team_admin_user_ids"
            label={t('selectTeamAdmin') || '选择团队管理员'}
            rules={[{ required: true, message: t('selectTeamAdmin') || '选择团队管理员' }]}
          >
            <Select
              mode="multiple"
              placeholder={t('selectTeamAdmin') || '选择团队管理员'}
              options={getTeamMembers(settingTeam?.name).map(member => ({
                label: `${member.username}${member.email ? ` (${member.email})` : ''}`,
                value: member.id,
              }))}
            />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
};

export default TeamManagement;
