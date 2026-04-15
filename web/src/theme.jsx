import React, { createContext, useContext, useState, useEffect } from 'react';
import { ConfigProvider } from 'antd';
import zhCN from 'antd/locale/zh_CN';
import enUS from 'antd/locale/en_US';
import { I18nextProvider } from 'react-i18next';
import i18n, { defaultLanguage, supportedLanguages } from './locales';

// Dark theme (default)
const darkTheme = {
  token: {
    colorPrimary: '#00b8c4',
    colorInfo: '#00b8c4',
    colorSuccess: '#10b981',
    colorWarning: '#f59e0b',
    colorError: '#ef4444',
    colorBgBase: '#12121a',
    colorBgContainer: '#16161f',
    colorBgElevated: '#1a1a25',
    colorBgLayout: '#0a0a0f',
    colorBgSpotlight: '#1e1e2a',
    colorBorder: '#2a2a3a',
    colorBorderSecondary: '#3a3a4a',
    colorText: '#f0f0f5',
    colorTextSecondary: '#a0a0b5',
    colorTextTertiary: '#808095',
    colorTextQuaternary: '#6a6a80',
    colorFill: '#2a2a3a',
    colorFillSecondary: '#3a3a4a',
    colorFillTertiary: '#1a1a25',
    colorFillQuaternary: '#16161f',
    borderRadius: 10,
    borderRadiusSM: 6,
    borderRadiusLG: 16,
    fontFamily: "'Space Grotesk', -apple-system, BlinkMacSystemFont, sans-serif",
    fontFamilyCode: "'JetBrains Mono', 'SF Mono', Monaco, Consolas, monospace",
    fontSize: 14,
    lineHeight: 1.6,
  },
  components: {
    Button: {
      borderRadius: 10,
      controlHeight: 40,
      controlHeightSM: 32,
      controlHeightLG: 48,
    },
    Input: {
      borderRadius: 10,
      controlHeight: 40,
      controlHeightSM: 32,
      controlHeightLG: 48,
    },
    Card: {
      borderRadiusLG: 16,
    },
    Modal: {
      borderRadiusLG: 16,
    },
    Table: {
      borderRadius: 10,
      borderRadiusLG: 16,
    },
    Menu: {
      itemColor: '#a0a0b5',
      itemSelectedColor: '#00f0ff',
      itemSelectedBg: 'rgba(0, 240, 255, 0.08)',
      itemHoverColor: '#f0f0f5',
      itemHoverBg: '#1e1e2a',
      itemBg: 'transparent',
    },
    Tabs: {
      itemColor: '#6a6a80',
      itemSelectedColor: '#00f0ff',
      itemHoverColor: '#00b8c4',
      inkBarColor: '#00f0ff',
    },
    Tag: {
      borderRadiusSM: 6,
    },
  },
};

// Light theme
const lightTheme = {
  token: {
    colorPrimary: '#00b8c4',
    colorInfo: '#00b8c4',
    colorSuccess: '#10b981',
    colorWarning: '#f59e0b',
    colorError: '#ef4444',
    colorBgBase: '#ffffff',
    colorBgContainer: '#ffffff',
    colorBgElevated: '#ffffff',
    colorBgLayout: '#f5f7fa',
    colorBgSpotlight: '#f0f2f5',
    colorBorder: '#e5e7eb',
    colorBorderSecondary: '#d1d5db',
    colorText: '#1f2937',
    colorTextSecondary: '#6b7280',
    colorTextTertiary: '#9ca3af',
    colorTextQuaternary: '#d1d5db',
    colorFill: '#f3f4f6',
    colorFillSecondary: '#e5e7eb',
    colorFillTertiary: '#f9fafb',
    colorFillQuaternary: '#fafafa',
    borderRadius: 10,
    borderRadiusSM: 6,
    borderRadiusLG: 16,
    fontFamily: "'Space Grotesk', -apple-system, BlinkMacSystemFont, sans-serif",
    fontFamilyCode: "'JetBrains Mono', 'SF Mono', Monaco, Consolas, monospace",
    fontSize: 14,
    lineHeight: 1.6,
  },
  components: {
    Button: {
      borderRadius: 10,
      controlHeight: 40,
      controlHeightSM: 32,
      controlHeightLG: 48,
    },
    Input: {
      borderRadius: 10,
      controlHeight: 40,
      controlHeightSM: 32,
      controlHeightLG: 48,
    },
    Card: {
      borderRadiusLG: 16,
    },
    Modal: {
      borderRadiusLG: 16,
    },
    Table: {
      borderRadius: 10,
      borderRadiusLG: 16,
    },
    Menu: {
      itemColor: '#6b7280',
      itemSelectedColor: '#00b8c4',
      itemSelectedBg: 'rgba(0, 184, 196, 0.08)',
      itemHoverColor: '#1f2937',
      itemHoverBg: '#f3f4f6',
      itemBg: 'transparent',
    },
    Tabs: {
      itemColor: '#6b7280',
      itemSelectedColor: '#00b8c4',
      itemHoverColor: '#00b8c4',
      inkBarColor: '#00b8c4',
    },
    Tag: {
      borderRadiusSM: 6,
    },
  },
};

// Get antd locale config
const getAntdLocale = (lang) => {
  switch (lang) {
    case 'en-US':
      return enUS;
    case 'zh-CN':
    default:
      return zhCN;
  }
};

const ThemeContext = createContext();

export function useTheme() {
  const context = useContext(ThemeContext);
  if (!context) {
    throw new Error('useTheme must be used within a ThemeProvider');
  }
  return context;
}

export function ThemeProvider({ children }) {
  // Read theme from localStorage, default dark
  const [themeMode, setThemeMode] = useState(() => {
    const saved = localStorage.getItem('themeMode');
    return saved || 'dark';
  });

  // Read language from localStorage, default to i18n's current language
  const [language, setLanguage] = useState(() => {
    const saved = localStorage.getItem('i18nextLng');
    return saved || defaultLanguage;
  });

  // Toggle theme
  const toggleTheme = () => {
    setThemeMode(prev => prev === 'dark' ? 'light' : 'dark');
  };

  // Toggle language
  const changeLanguage = (lang) => {
    if (supportedLanguages[lang]) {
      setLanguage(lang);
      i18n.changeLanguage(lang);
    }
  };

  // Save theme to localStorage and update body class
  useEffect(() => {
    localStorage.setItem('themeMode', themeMode);
    document.body.classList.remove('theme-dark', 'theme-light');
    document.body.classList.add(`theme-${themeMode}`);
  }, [themeMode]);

  // Save language to localStorage
  useEffect(() => {
    localStorage.setItem('i18nextLng', language);
  }, [language]);

  const themeConfig = themeMode === 'dark' ? darkTheme : lightTheme;
  const antdLocale = getAntdLocale(language);

  return (
    <I18nextProvider i18n={i18n}>
      <ThemeContext.Provider value={{ themeMode, toggleTheme, language, changeLanguage, supportedLanguages }}>
        <ConfigProvider
          locale={antdLocale}
          theme={themeConfig}
        >
          {children}
        </ConfigProvider>
      </ThemeContext.Provider>
    </I18nextProvider>
  );
}
