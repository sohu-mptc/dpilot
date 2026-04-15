import { describe, it, expect, vi, beforeEach } from 'vitest';

// Mock dependencies
vi.mock('axios', () => ({
  default: {
    create: vi.fn(() => ({
      interceptors: {
        request: { use: vi.fn() },
        response: { use: vi.fn() }
      },
      get: vi.fn(),
      post: vi.fn(),
      put: vi.fn(),
      delete: vi.fn()
    }))
  }
}));

vi.mock('../locales', () => ({
  default: {
    language: 'zh-CN'
  }
}));

vi.mock('./apiI18n', () => ({
  translateApiPayload: vi.fn((payload) => payload)
}));

const mockLocalStorage = (() => {
  let store = {};
  return {
    getItem: vi.fn((key) => store[key] || null),
    setItem: vi.fn((key, value) => { store[key] = value; }),
    removeItem: vi.fn((key) => { delete store[key]; }),
    clear: vi.fn(() => { store = {}; })
  };
})();

Object.defineProperty(window, 'localStorage', {
  value: mockLocalStorage
});

const mockLocation = {
  href: ''
};
Object.defineProperty(window, 'location', {
  value: mockLocation,
  writable: true
});

describe('request module', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    mockLocalStorage.clear();
    mockLocation.href = '';
  });

  it('应该能够导入 request 模块', async () => {
    const module = await import('./request');
    expect(module.default).toBeDefined();
  });

  // More detailed test cases can be added here step by step
  // Note: Testing axios interceptors requires more complex mock setup
});
