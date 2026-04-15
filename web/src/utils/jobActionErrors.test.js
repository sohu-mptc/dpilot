import { describe, expect, it, vi } from 'vitest';

vi.mock('./apiI18n', () => ({
  translateValidationIssue: vi.fn((issue) => issue?.message || issue?.code || ''),
}));

import { getJobActionErrorMessages } from './jobActionErrors';

describe('getJobActionErrorMessages', () => {
  it('应该返回结构化校验错误消息列表', () => {
    const error = {
      response: {
        data: {
          details: [
            { code: 'job.validation.datasource_unreachable', message: 'source 不可达' },
            { code: 'job.validation.datasource_unreachable', message: 'sink 不可达' },
          ],
        },
      },
    };

    expect(getJobActionErrorMessages(error)).toEqual(['source 不可达', 'sink 不可达']);
  });

  it('没有 details 时应返回空数组', () => {
    expect(getJobActionErrorMessages({})).toEqual([]);
  });
});
