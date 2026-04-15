import { translateValidationIssue } from './apiI18n';

export const getJobActionErrorMessages = (error) => {
  const details = error?.response?.data?.details;
  if (!Array.isArray(details) || details.length === 0) {
    return [];
  }

  return details
    .map((detail) => translateValidationIssue(detail))
    .filter((message) => typeof message === 'string' && message.trim() !== '');
};
