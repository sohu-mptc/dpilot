import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);
const casesDir = path.resolve(__dirname, '../../testdata/job-validation/invalid');

const parseCaseNumber = (fileName) => {
  const matched = fileName.match(/^(\d+)_/);
  return matched ? Number.parseInt(matched[1], 10) : Number.POSITIVE_INFINITY;
};

const getExpectedLayer = (caseNumber) => {
  if (caseNumber >= 1 && caseNumber <= 17) {
    return 'frontend-validator';
  }

  if (caseNumber === 19) {
    return 'frontend-validator';
  }

  if (caseNumber === 20) {
    return 'frontend-validator';
  }

  if (caseNumber === 21) {
    return 'frontend-validator';
  }

  if (caseNumber >= 22 && caseNumber <= 24) {
    return 'frontend-validator';
  }

  if (caseNumber === 26) {
    return 'frontend-validator';
  }

  if (caseNumber === 28) {
    return 'frontend-validator';
  }

  if (caseNumber >= 29 && caseNumber <= 35) {
    return 'frontend-validator';
  }

  if (caseNumber === 18) {
    return 'backend-or-ui';
  }

  if (caseNumber === 38 || caseNumber === 39) {
    return 'backend-or-ui';
  }

  if (caseNumber >= 40 && caseNumber <= 43) {
    return 'backend-or-ui';
  }

  return 'observed-only';
};

const getExpectedOutcome = (caseNumber) => {
  if (caseNumber >= 1 && caseNumber <= 18) {
    return 'must-block';
  }

  if (caseNumber >= 29 && caseNumber <= 35) {
    return 'must-block';
  }

  return 'observe';
};

export const loadJobCases = () => {
  return fs
    .readdirSync(casesDir)
    .filter((fileName) => fileName.endsWith('.yaml'))
    .sort((left, right) => parseCaseNumber(left) - parseCaseNumber(right))
    .map((fileName) => {
      const caseNumber = parseCaseNumber(fileName);
      const filePath = path.join(casesDir, fileName);

      return {
        fileName,
        filePath,
        caseNumber,
        caseId: String(caseNumber).padStart(2, '0'),
        content: fs.readFileSync(filePath, 'utf8'),
        expectedLayer: getExpectedLayer(caseNumber),
        expectedOutcome: getExpectedOutcome(caseNumber),
      };
    });
};

export const jobCases = loadJobCases();
