import i18n from '../locales';

const normalizeParams = (params) => (params && typeof params === 'object' ? params : {});

export const translateApiCode = (code, params = {}, fallback = '') => {
  if (!code) return fallback || '';
  const key = `api.${code}`;
  const translated = i18n.t(key, { ...normalizeParams(params), defaultValue: '' });
  if (translated && translated !== key) {
    return translated;
  }
  return fallback || code;
};

export const translateValidationIssue = (issue) => {
  if (!issue) return '';
  if (typeof issue === 'string') return issue;
  return translateApiCode(issue.code, issue.params, issue.message || '');
};

export const translateValidationIssues = (issues) => {
  if (!Array.isArray(issues)) return [];
  return issues.map((issue) => (
    typeof issue === 'string'
      ? { code: '', params: {}, message: issue }
      : { ...issue, message: translateValidationIssue(issue) }
  ));
};

export const translateApiPayload = (payload) => {
  if (!payload || typeof payload !== 'object') return payload;

  if (payload.message_code) {
    payload.message = translateApiCode(payload.message_code, payload.message_params, payload.message);
  }

  if (payload.error_code) {
    payload.error = translateApiCode(payload.error_code, payload.error_params, payload.error);
  }

  if (Array.isArray(payload.details)) {
    payload.details = translateValidationIssues(payload.details);
  }

  if (Array.isArray(payload.failed_jobs)) {
    payload.failed_jobs = payload.failed_jobs.map((job) => ({
      ...job,
      reason: translateApiCode(job.reason_code, job.reason_params, job.reason),
    }));
  }

  return payload;
};

export const getApiErrorText = (error, fallback) => {
  const payload = error?.response?.data;
  if (payload?.error) {
    return payload.error;
  }
  return fallback;
};

export const getValidationMessages = (issues) => translateValidationIssues(issues).map((issue) => issue.message);
