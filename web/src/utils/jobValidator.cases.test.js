import { describe, expect, it } from 'vitest';
import { validateJobContent } from './jobValidator';
import { jobCases } from '../../test/jobCases.mjs';

describe('validateJobContent cases matrix', () => {
  const frontendBlockedCases = jobCases.filter((testCase) => testCase.expectedLayer === 'frontend-validator');
  const observedCases = jobCases.filter((testCase) => testCase.expectedLayer !== 'frontend-validator');

  it('blocks cases 01-17 before submit', () => {
    const failures = frontendBlockedCases
      .map((testCase) => ({
        caseId: testCase.caseId,
        fileName: testCase.fileName,
        issues: validateJobContent(testCase.content),
      }))
      .filter((result) => result.issues.length === 0);

    expect(failures).toEqual([]);
  });

  it('records non-frontend-only cases for visibility', () => {
    const observed = observedCases.map((testCase) => {
      const issues = validateJobContent(testCase.content);

      return {
        caseId: testCase.caseId,
        fileName: testCase.fileName,
        expectedLayer: testCase.expectedLayer,
        issueCodes: issues.map((issue) => issue.code),
      };
    });

    expect(observed).toMatchInlineSnapshot(`
      [
        {
          "caseId": "18",
          "expectedLayer": "backend-or-ui",
          "fileName": "18_unreachable_datasource.yaml",
          "issueCodes": [],
        },
        {
          "caseId": "25",
          "expectedLayer": "observed-only",
          "fileName": "25_rownum_composite_key_corner.yaml",
          "issueCodes": [
            "job.validation.transform_rownum_invalid",
          ],
        },
        {
          "caseId": "27",
          "expectedLayer": "observed-only",
          "fileName": "27_incremental_missing_order.yaml",
          "issueCodes": [],
        },
        {
          "caseId": "36",
          "expectedLayer": "observed-only",
          "fileName": "36_projection_function_multiple_args.yaml",
          "issueCodes": [
            "job.validation.projection_field_invalid",
          ],
        },
        {
          "caseId": "37",
          "expectedLayer": "observed-only",
          "fileName": "37_projection_nested_function_call.yaml",
          "issueCodes": [
            "job.validation.projection_item_invalid",
          ],
        },
        {
          "caseId": "38",
          "expectedLayer": "backend-or-ui",
          "fileName": "38_n8n_platform_url_not_configured_on_submit.yaml",
          "issueCodes": [],
        },
        {
          "caseId": "39",
          "expectedLayer": "backend-or-ui",
          "fileName": "39_n8n_platform_url_not_configured_on_start.yaml",
          "issueCodes": [],
        },
        {
          "caseId": "40",
          "expectedLayer": "backend-or-ui",
          "fileName": "40_dify_platform_url_not_configured_on_submit.yaml",
          "issueCodes": [],
        },
        {
          "caseId": "41",
          "expectedLayer": "backend-or-ui",
          "fileName": "41_dify_platform_url_not_configured_on_start.yaml",
          "issueCodes": [],
        },
        {
          "caseId": "42",
          "expectedLayer": "backend-or-ui",
          "fileName": "42_dpilot_platform_url_not_configured_on_submit.yaml",
          "issueCodes": [],
        },
        {
          "caseId": "43",
          "expectedLayer": "backend-or-ui",
          "fileName": "43_dpilot_platform_url_not_configured_on_start.yaml",
          "issueCodes": [],
        },
        {
          "caseId": "44",
          "expectedLayer": "observed-only",
          "fileName": "44_start_source_unreachable.yaml",
          "issueCodes": [],
        },
        {
          "caseId": "45",
          "expectedLayer": "observed-only",
          "fileName": "45_start_sink_unreachable.yaml",
          "issueCodes": [],
        },
      ]
    `);
  });
});
