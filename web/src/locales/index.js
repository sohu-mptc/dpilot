import i18n from 'i18next';
import { initReactI18next } from 'react-i18next';
import LanguageDetector from 'i18next-browser-languagedetector';
import zhCN from './zh-CN';
import enUS from './en-US';

// Supported languages
export const supportedLanguages = {
  'zh-CN': {
    label: '中文',
    value: 'zh-CN',
    icon: '🇨🇳',
  },
  'en-US': {
    label: 'English',
    value: 'en-US',
    icon: '🇺🇸',
  },
};

// Default language
export const defaultLanguage = 'en-US';

i18n
  // Detect user language
  .use(LanguageDetector)
  // Integrate react-i18next
  .use(initReactI18next)
  // Initialize i18next
  .init({
    resources: {
      'zh-CN': zhCN,
      'en-US': enUS,
    },
    fallbackLng: defaultLanguage,
    debug: false,
    interpolation: {
      escapeValue: false, // React already safely escapes
      prefix: '{',
      suffix: '}',
    },
    detection: {
      // Detection order
      order: ['localStorage', 'navigator', 'htmlTag'],
      // localStorage config
      lookupLocalStorage: 'i18nextLng',
      caches: ['localStorage'],
    },
  });

export default i18n;
