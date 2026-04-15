import { describe, it, expect, vi, beforeEach } from 'vitest';
import {
  translateApiCode,
  translateValidationIssue,
  translateValidationIssues,
  translateApiPayload,
  getApiErrorText,
  getValidationMessages
} from './apiI18n';

// Mock i18n
vi.mock('../locales', () => ({
  default: {
    t: vi.fn((key, options) => {
      if (key === 'api.test_code') return '测试消息';
      if (key === 'api.with_param') return `参数: ${options?.value}`;
      return options?.defaultValue || key;
    }),
    language: 'zh-CN'
  }
}));

describe('apiI18n', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  describe('translateApiCode', () => {
    it('应该返回空字符串当 code 为空时', () => {
      expect(translateApiCode('')).toBe('');
      expect(translateApiCode(null)).toBe('');
      expect(translateApiCode(undefined)).toBe('');
    });

    it('应该返回翻译后的消息', () => {
      expect(translateApiCode('test_code')).toBe('测试消息');
    });

    it('应该返回 fallback 当翻译不存在时', () => {
      expect(translateApiCode('unknown_code', {}, 'fallback')).toBe('fallback');
    });

    it('应该返回 code 本身当翻译不存在且无 fallback 时', () => {
      expect(translateApiCode('unknown_code')).toBe('unknown_code');
    });

    it('应该正确处理参数', () => {
      expect(translateApiCode('with_param', { value: 'test' })).toBe('参数: test');
    });
  });

  describe('translateValidationIssue', () => {
    it('应该返回空字符串当 issue 为空时', () => {
      expect(translateValidationIssue('')).toBe('');
      expect(translateValidationIssue(null)).toBe('');
      expect(translateValidationIssue(undefined)).toBe('');
    });

    it('应该直接返回字符串 issue', () => {
      expect(translateValidationIssue('直接错误消息')).toBe('直接错误消息');
    });

    it('应该翻译对象 issue', () => {
      const issue = { code: 'test_code', params: {}, message: '' };
      expect(translateValidationIssue(issue)).toBe('测试消息');
    });

    it('应该使用 issue.message 作为 fallback', () => {
      const issue = { code: 'unknown', params: {}, message: 'fallback msg' };
      expect(translateValidationIssue(issue)).toBe('fallback msg');
    });
  });

  describe('translateValidationIssues', () => {
    it('应该返回空数组当输入不是数组时', () => {
      expect(translateValidationIssues(null)).toEqual([]);
      expect(translateValidationIssues(undefined)).toEqual([]);
      expect(translateValidationIssues('not array')).toEqual([]);
    });

    it('应该转换字符串 issue 为对象', () => {
      const result = translateValidationIssues(['错误1', '错误2']);
      expect(result).toEqual([
        { code: '', params: {}, message: '错误1' },
        { code: '', params: {}, message: '错误2' }
      ]);
    });

    it('应该翻译对象 issue 数组', () => {
      const issues = [
        { code: 'test_code', params: {}, message: '' },
        { code: 'unknown', params: {}, message: 'fallback' }
      ];
      const result = translateValidationIssues(issues);
      expect(result[0].message).toBe('测试消息');
      expect(result[1].message).toBe('fallback');
    });
  });

  describe('translateApiPayload', () => {
    it('应该原样返回非对象 payload', () => {
      expect(translateApiPayload(null)).toBeNull();
      expect(translateApiPayload(undefined)).toBeUndefined();
      expect(translateApiPayload('string')).toBe('string');
      expect(translateApiPayload(123)).toBe(123);
    });

    it('应该翻译 message_code', () => {
      const payload = { message_code: 'test_code' };
      const result = translateApiPayload(payload);
      expect(result.message).toBe('测试消息');
    });

    it('应该翻译 error_code', () => {
      const payload = { error_code: 'test_code' };
      const result = translateApiPayload(payload);
      expect(result.error).toBe('测试消息');
    });

    it('应该翻译 details 数组', () => {
      const payload = { details: [{ code: 'test_code', params: {}, message: '' }] };
      const result = translateApiPayload(payload);
      expect(result.details[0].message).toBe('测试消息');
    });

    it('应该翻译 failed_jobs', () => {
      const payload = {
        failed_jobs: [
          { id: 1, reason_code: 'test_code', reason_params: {}, reason: '' }
        ]
      };
      const result = translateApiPayload(payload);
      expect(result.failed_jobs[0].reason).toBe('测试消息');
    });
  });

  describe('getApiErrorText', () => {
    it('应该返回 payload.error', () => {
      const error = { response: { data: { error: '错误消息' } } };
      expect(getApiErrorText(error)).toBe('错误消息');
    });

    it('应该返回 fallback 当没有 error 时', () => {
      expect(getApiErrorText({}, 'fallback')).toBe('fallback');
      expect(getApiErrorText({ response: {} }, 'fallback')).toBe('fallback');
    });

    it('应该返回 undefined 当没有 error 和 fallback 时', () => {
      expect(getApiErrorText({})).toBeUndefined();
    });
  });

  describe('getValidationMessages', () => {
    it('应该提取 message 数组', () => {
      const issues = [
        { code: 'unknown1', params: {}, message: '消息1' },
        { code: 'unknown2', params: {}, message: '消息2' }
      ];
      expect(getValidationMessages(issues)).toEqual(['消息1', '消息2']);
    });
  });
});
