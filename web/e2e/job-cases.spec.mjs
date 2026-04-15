import { expect, test } from '@playwright/test';
import { jobCases } from '../test/jobCases.mjs';

const buildJobTitle = (testCase) => `e2e-${testCase.caseId}-${Date.now()}`;
const LOGIN_BUTTON_NAME = /(登录|Login)/i;
const NEW_JOB_BUTTON_NAME = /(新建作业|New Job)/i;
const CREATE_BUTTON_NAME = /(创建|Create)/i;
const CANCEL_BUTTON_NAME = /(取消|Cancel)/i;
const JOB_MANAGEMENT_HEADING = /(作业管理|Job Management)/i;
const CASE_FILTER = process.env.CASE_FILTER?.trim();

const ensureBaseUrlReachable = async (request, baseURL) => {
  try {
    const response = await request.get(`${baseURL}/login`, {
      failOnStatusCode: false,
      timeout: 5000,
    });

    if (!response.ok()) {
      throw new Error(`HTTP ${response.status()}`);
    }
  } catch (error) {
    throw new Error(
      `E2E_BASE_URL is unreachable: ${baseURL}. Start the web app first, then rerun the test. Original error: ${error.message}`,
    );
  }
};

const login = async (page, username, password) => {
  await page.goto('/login');
  await expect(page.getByRole('button', { name: LOGIN_BUTTON_NAME })).toBeVisible();

  const usernameInput = page.locator('input[type="text"]').first();
  const passwordInput = page.locator('input[type="password"]').first();

  await usernameInput.fill(username);
  await passwordInput.fill(password);
  await page.getByRole('button', { name: LOGIN_BUTTON_NAME }).click();
  await page.waitForURL((url) => !url.pathname.endsWith('/login'), { timeout: 60000 });
};

const classifySubmissionResult = async (page, requestResult = null) => {
  if (requestResult?.kind === 'network-response') {
    if (requestResult.response.ok()) {
      return {
        blocked: false,
        resultType: 'success-response',
        messageText: `HTTP ${requestResult.response.status()}`,
      };
    }

    const payload = await requestResult.response.json().catch(() => null);
    return {
      blocked: true,
      resultType: 'error-response',
      messageText: payload?.error || `HTTP ${requestResult.response.status()}`,
    };
  }

  const validationAlert = page.locator('.ant-alert-error');
  if (await validationAlert.count()) {
    return {
      blocked: true,
      resultType: 'validation-alert',
      messageText: (await validationAlert.first().innerText()).trim(),
    };
  }

  const errorNotice = page.locator('.ant-message-notice .ant-message-error, .ant-notification-notice-error');
  if (await errorNotice.count()) {
    return {
      blocked: true,
      resultType: 'error-toast',
      messageText: (await errorNotice.first().innerText()).trim(),
    };
  }

  const successNotice = page.locator('.ant-message-notice .ant-message-success');
  if (await successNotice.count()) {
    return {
      blocked: false,
      resultType: 'success-toast',
      messageText: (await successNotice.first().innerText()).trim(),
    };
  }

  const modal = page.locator('.ant-modal').last();
  const modalVisible = await modal.isVisible().catch(() => false);
  return {
    blocked: modalVisible,
    resultType: modalVisible ? 'modal-still-open' : 'unknown',
    messageText: '',
  };
};

const waitForSubmissionSettlement = async (page, dialog) => {
  const jobCreateResponse = page.waitForResponse((response) => {
    return response.request().method() === 'POST'
      && response.url().includes('/v1/api/jobs');
  }, { timeout: 12000 })
    .then((response) => ({ kind: 'network-response', response }))
    .catch(() => null);

  const frontendValidationAlert = dialog.locator('.ant-alert-error').first()
    .waitFor({ state: 'visible', timeout: 12000 })
    .then(() => ({ kind: 'frontend-validation' }))
    .catch(() => null);

  const outcome = await Promise.race([
    jobCreateResponse,
    frontendValidationAlert,
  ]);

  if (outcome?.kind === 'network-response') {
    if (outcome.response.ok()) {
      await dialog.waitFor({ state: 'hidden', timeout: 8000 }).catch(() => null);
    } else {
      await Promise.race([
        dialog.locator('.ant-alert-error').first().waitFor({ state: 'visible', timeout: 8000 }).catch(() => null),
        page.locator('.ant-message-notice .ant-message-error').first().waitFor({ state: 'visible', timeout: 8000 }).catch(() => null),
      ]);
    }
    return outcome;
  }

  if (outcome?.kind === 'frontend-validation') {
    return outcome;
  }

  throw new Error('Timed out waiting for job creation to settle');
};

const submitCaseFromCreateModal = async (page, testCase) => {
  await page.getByRole('button', { name: NEW_JOB_BUTTON_NAME }).click();
  const dialog = page.locator('.ant-modal').last();
  await expect(dialog).toBeVisible();

  const textboxes = dialog.getByRole('textbox');
  await textboxes.nth(0).fill(buildJobTitle(testCase));
  await textboxes.nth(1).fill(testCase.content);
  await dialog.getByRole('button', { name: CREATE_BUTTON_NAME }).click();

  const settlement = await waitForSubmissionSettlement(page, dialog);
  const result = await classifySubmissionResult(page, settlement);

  if (await dialog.isVisible().catch(() => false)) {
    await dialog.getByRole('button', { name: CANCEL_BUTTON_NAME }).click().catch(() => {});
    await expect(dialog).not.toBeVisible({ timeout: 5000 }).catch(() => {});
  }

  return result;
};

test.describe('job cases submission matrix', () => {
  test('submits all YAML cases through the create-job modal', async ({ page, request, baseURL }) => {
    test.setTimeout(5 * 60 * 1000);

    const username = process.env.E2E_USERNAME;
    const password = process.env.E2E_PASSWORD;

    expect(username, 'E2E_USERNAME is required').toBeTruthy();
    expect(password, 'E2E_PASSWORD is required').toBeTruthy();
    expect(baseURL, 'Playwright baseURL is required').toBeTruthy();

    await ensureBaseUrlReachable(request, baseURL);
    await login(page, username, password);

    await page.goto('/jobs');
    await expect(page.getByRole('heading', { name: JOB_MANAGEMENT_HEADING })).toBeVisible();

    const selectedCases = CASE_FILTER
      ? jobCases.filter((testCase) => (
        testCase.caseId === CASE_FILTER || testCase.fileName.includes(CASE_FILTER)
      ))
      : jobCases;

    expect(selectedCases.length, `No job case matched CASE_FILTER=${CASE_FILTER}`).toBeGreaterThan(0);

    const summary = [];

    for (const testCase of selectedCases) {
      const result = await test.step(`${testCase.fileName}`, async () => submitCaseFromCreateModal(page, testCase));
      summary.push({
        caseId: testCase.caseId,
        fileName: testCase.fileName,
        expectedOutcome: testCase.expectedOutcome,
        expectedLayer: testCase.expectedLayer,
        resultType: result.resultType,
        blocked: result.blocked,
        messageText: result.messageText,
      });

      if (testCase.expectedOutcome === 'must-block') {
        expect.soft(
          result.blocked,
          `${testCase.fileName} should be blocked but observed ${result.resultType}: ${result.messageText}`,
        ).toBe(true);
      }
    }

    console.table(summary);
  });
});
