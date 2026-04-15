import React, { useState, useEffect } from 'react';
import { BrowserRouter as Router, Routes, Route, Navigate, useLocation, useNavigate } from 'react-router-dom';
import { Layout, Menu, Avatar, Dropdown, message, Button, Tooltip, Select, Space, App as AntdApp } from 'antd';
import {
  UserOutlined,
  SettingOutlined,
  ScheduleOutlined,
  SearchOutlined,
  LogoutOutlined,
  KeyOutlined,
  SunOutlined,
  MoonOutlined,
  GlobalOutlined,
  TeamOutlined,
} from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import Login from './pages/Login';
import UserManagement from './pages/UserManagement';
import TeamManagement from './pages/TeamManagement';
import ChangePassword from './pages/ChangePassword';
import ServiceConfig from './pages/ServiceConfig';
import JobManagement from './pages/JobManagement';
import JobTracking from './pages/JobTracking';
import { useTheme } from './theme';
import './App.css';

const { Header, Sider, Content } = Layout;
const { Option } = Select;

const getStoredUser = () => JSON.parse(localStorage.getItem('user') || '{}');
const getStoredCurrentTeam = () => localStorage.getItem('current_team');
const getCurrentTeamMembership = (user, currentTeam = getStoredCurrentTeam()) => {
  if (!Array.isArray(user?.teams) || user.teams.length === 0) {
    return null;
  }

  return user.teams.find(team => team.name === currentTeam) || user.teams[0];
};
const isSysAdmin = (user) => user?.role === 'sys_admin';
const canAccessUserManagement = (user, currentTeam = getStoredCurrentTeam()) => {
  if (isSysAdmin(user)) {
    return true;
  }

  return getCurrentTeamMembership(user, currentTeam)?.team_role === 'team_admin';
};

const PrivateRoute = ({ children }) => {
  const location = useLocation();
  const token = localStorage.getItem('token');
  const user = getStoredUser();

  if (!token) {
    return <Navigate to="/login" />;
  }

  if (user.must_change_password && location.pathname !== '/change-password') {
    return <Navigate to="/change-password" replace />;
  }

  return children;
};

const AdminRoute = ({ children }) => {
  const token = localStorage.getItem('token');
  const user = getStoredUser();
  return token && isSysAdmin(user) ? children : <Navigate to="/" />;
};

const UserRoute = ({ children }) => {
  const token = localStorage.getItem('token');
  const user = getStoredUser();
  return token && canAccessUserManagement(user) ? children : <Navigate to="/" />;
};

function MainLayout() {
  const [collapsed, setCollapsed] = useState(false);
  const [selectedKey, setSelectedKey] = useState(['configs']);
  const user = getStoredUser();
  // Get team from localStorage and validate if it belongs to current user
  const savedTeam = localStorage.getItem('current_team');
  const userTeamNames = user.teams ? user.teams.map(t => t.name) : [];
  const isValidSavedTeam = savedTeam && userTeamNames.includes(savedTeam);

  // Initialize current team: use saved team if valid, otherwise use user's first team
  const [currentTeam, setCurrentTeam] = useState(
    isValidSavedTeam
      ? savedTeam
      : (user.teams && user.teams.length > 0 ? user.teams[0].name : '')
  );
  const location = useLocation();
  const navigate = useNavigate();
  const { themeMode, toggleTheme, language, changeLanguage, supportedLanguages } = useTheme();
  const { t } = useTranslation();
  const { message } = AntdApp.useApp();

  // If current team is invalid, or no team but user has teams, set correct default team
  useEffect(() => {
    if (user.teams && user.teams.length > 0) {
      const userTeamNames = user.teams.map(t => t.name);
      if (!currentTeam || !userTeamNames.includes(currentTeam)) {
        const defaultTeam = user.teams[0].name;
        setCurrentTeam(defaultTeam);
        localStorage.setItem('current_team', defaultTeam);
      }
    }
  }, [user, currentTeam]);

  const handleTeamChange = (teamName) => {
    setCurrentTeam(teamName);
    localStorage.setItem('current_team', teamName);
    // Reload page to ensure all components load correct team data
    window.location.reload();
  };

  // Update selected menu item based on current route
  useEffect(() => {
    const path = location.pathname;
    if (path.includes('/users')) {
      setSelectedKey(['users']);
    } else if (path.includes('/teams')) {
      setSelectedKey(['teams']);
    } else if (path.includes('/configs')) {
      setSelectedKey(['configs']);
    } else if (path.includes('/jobs')) {
      setSelectedKey(['jobs']);
    } else if (path.includes('/job-tracking')) {
      setSelectedKey(['job-tracking']);
    }
  }, [location]);

  const handleLogout = () => {
    localStorage.removeItem('token');
    localStorage.removeItem('user');
    message.success(t('logoutSuccess'));
    window.location.href = '/login';
  };

  const userMenuItems = [
    {
      key: 'change-password',
      icon: <KeyOutlined />,
      label: t('changePassword'),
      onClick: () => window.location.href = '/change-password',
    },
    {
      key: 'logout',
      icon: <LogoutOutlined />,
      label: t('logout'),
      onClick: handleLogout,
    },
  ];

  const isAdmin = isSysAdmin(user);
  const currentTeamMembership = getCurrentTeamMembership(user, currentTeam);
  const showUserManagement = isAdmin || currentTeamMembership?.team_role === 'team_admin';

  const menuItems = [
    {
      key: 'configs',
      icon: <SettingOutlined />,
      label: t('serviceConfig') || 'Service Config',
      onClick: () => navigate('/configs'),
    },
    {
      key: 'jobs',
      icon: <ScheduleOutlined />,
      label: t('jobManagement') || 'Job Management',
      onClick: () => navigate('/jobs'),
    },
    {
      key: 'job-tracking',
      icon: <SearchOutlined />,
      label: t('jobTracking') || 'Job Tracking',
      onClick: () => navigate('/job-tracking'),
    },
    showUserManagement && {
      key: 'users',
      icon: <UserOutlined />,
      label: t('userManagement') || 'User Management',
      onClick: () => navigate('/users'),
    },
    isAdmin && {
      key: 'teams',
      icon: <TeamOutlined />,
      label: t('teamManagement') || 'Team Management',
      onClick: () => navigate('/teams'),
    },
  ].filter(Boolean);

  return (
    <Layout style={{ minHeight: '100vh' }}>
      <Sider collapsible collapsed={collapsed} onCollapse={setCollapsed}>
        <div className="logo">
          <h2>{collapsed ? 'DP' : 'DPilot'}</h2>
        </div>
        <Menu
          theme={themeMode}
          mode="inline"
          selectedKeys={selectedKey}
          items={menuItems}
        />
      </Sider>
      <Layout>
        <Header className="site-layout-header">
          <div className="header-right">
            <Space size="middle">
              {/* 团队选择 */}
              {user.teams && user.teams.length > 0 && (
                <Select
                  value={currentTeam}
                  onChange={handleTeamChange}
                  style={{ width: 140 }}
                  prefix={<TeamOutlined />}
                  placeholder={t('selectTeam')}
                >
                  {user.teams.map((team) => (
                    <Option key={team.name} value={team.name}>
                      {team.title}
                    </Option>
                  ))}
                </Select>
              )}
              {/* 语言切换 */}
              <Select
                value={language}
                onChange={changeLanguage}
                style={{ width: 120 }}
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
              {/* 主题切换 */}
              <Tooltip title={themeMode === 'dark' ? t('switchToLight') : t('switchToDark')}>
                <Button
                  type="text"
                  icon={themeMode === 'dark' ? <SunOutlined /> : <MoonOutlined />}
                  onClick={toggleTheme}
                  className="theme-toggle-btn"
                />
              </Tooltip>
            </Space>
            <Dropdown menu={{ items: userMenuItems }} placement="bottomRight">
              <div className="user-info">
                <Avatar icon={<UserOutlined />} />
                <span className="username">{user.username}</span>
                <span className="user-teams">
                  {currentTeam && user.teams
                    ? user.teams.find(team => team.name === currentTeam)?.title
                    : (user.teams && user.teams.length > 0
                      ? user.teams.map(team => team.title).join(', ')
                      : t('noTeam') || '未分配团队')}
                </span>
              </div>
            </Dropdown>
          </div>
        </Header>
        <Content style={{ margin: '24px 16px 0' }}>
          <Routes>
            <Route path="/" element={<Navigate to="/configs" />} />
            <Route
              path="/users"
              element={
                <UserRoute>
                  <UserManagement />
                </UserRoute>
              }
            />
            <Route
              path="/teams"
              element={
                <AdminRoute>
                  <TeamManagement />
                </AdminRoute>
              }
            />
            <Route path="/configs" element={<ServiceConfig />} />
            <Route path="/jobs" element={<JobManagement />} />
            <Route path="/job-tracking" element={<JobTracking />} />
            <Route path="/change-password" element={<ChangePassword />} />
          </Routes>
        </Content>
      </Layout>
    </Layout>
  );
}

function App() {
  return (
    <Router>
      <Routes>
        <Route path="/login" element={<Login />} />
        <Route
          path="/*"
          element={
            <PrivateRoute>
              <MainLayout />
            </PrivateRoute>
          }
        />
      </Routes>
    </Router>
  );
}

export default App;
