import yaml from 'js-yaml';

const issue = (code, params = {}) => ({ code, params, message: '' });

export const validateJobContent = (jobContent) => {
  const issues = [];

  const parsed = validateYAMLFormat(jobContent);
  if (!parsed.ok) {
    issues.push(parsed.issue);
    return issues;
  }

  const job = parsed.job;
  validateBasicFields(job, issues);
  validateTransforms(job, issues);
  validateWorkflowFunctions(job, issues);
  validateWorkflowFunctionUniqueness(job, issues);
  validateProjectionSyntax(job, issues);
  validateProjectionFunctions(job, issues);

  return issues;
};

const validateYAMLFormat = (jobContent) => {
  if (!jobContent || jobContent.trim() === '') {
    return { ok: false, issue: issue('job.validation.job_content_required') };
  }

  try {
    return { ok: true, job: yaml.load(jobContent) };
  } catch (error) {
    return { ok: false, issue: issue('job.validation.yaml_invalid', { reason: error.message }) };
  }
};

const validateBasicFields = (job, issues) => {
  if (!job.source) {
    issues.push(issue('job.validation.source_required'));
  } else {
    const sourceIssue = validateDataSource(job.source, 'source');
    if (sourceIssue) issues.push(sourceIssue);
  }

  if (!job.sink) {
    issues.push(issue('job.validation.sink_required'));
  } else {
    const sinkIssue = validateDataSource(job.sink, 'sink');
    if (sinkIssue) issues.push(sinkIssue);
  }

  if (!job.transforms || job.transforms.length === 0) {
    issues.push(issue('job.validation.transforms_required'));
  }
};

const validateDataSource = (ds, name) => {
  if (!ds.type) {
    return issue('job.validation.datasource_type_required', { name });
  }

  const validTypes = ['mysql', 'postgres', 'doris'];
  if (!validTypes.includes(ds.type.toLowerCase())) {
    return issue('job.validation.datasource_type_invalid', { name, value: ds.type });
  }

  if (!ds.ip) {
    return issue('job.validation.datasource_ip_required', { name });
  }

  if (!isValidHost(ds.ip)) {
    return issue('job.validation.datasource_ip_invalid', { name, value: ds.ip });
  }

  if (!ds.port || ds.port <= 0 || ds.port > 65535) {
    return issue('job.validation.datasource_port_invalid', { name, value: ds.port });
  }

  if (!ds.username) {
    return issue('job.validation.datasource_username_required', { name });
  }

  if (!ds.password) {
    return issue('job.validation.datasource_password_required', { name });
  }

  return null;
};

const validateTransforms = (job, issues) => {
  if (!job.transforms || job.transforms.length === 0) {
    return;
  }

  job.transforms.forEach((transform, index) => {
    if (!transform) {
      issues.push(issue('job.validation.transform_nil', { index }));
      return;
    }

    if (!transform.source_table || transform.source_table.trim() === '') {
      issues.push(issue('job.validation.transform_source_table_required', { index }));
    } else if (!isValidTableName(transform.source_table)) {
      issues.push(issue('job.validation.transform_source_table_invalid', { index, value: transform.source_table }));
    }

    if (!transform.sink_table || transform.sink_table.trim() === '') {
      issues.push(issue('job.validation.transform_sink_table_required', { index }));
    } else if (!isValidTableName(transform.sink_table)) {
      issues.push(issue('job.validation.transform_sink_table_invalid', { index, value: transform.sink_table }));
    }

    if (!transform.projection || transform.projection.trim() === '') {
      issues.push(issue('job.validation.transform_projection_required', { index }));
    }

    if (!transform.incremental_field && !transform.rownum_order_field) {
      issues.push(issue('job.validation.transform_paging_mode_required', { index }));
    }

    if (transform.incremental_field && transform.rownum_order_field) {
      issues.push(issue('job.validation.transform_paging_mode_conflict', { index }));
    }

    if (transform.incremental_field && !isValidFieldName(transform.incremental_field)) {
      issues.push(issue('job.validation.transform_incremental_invalid', { index, value: transform.incremental_field }));
    }

    if (transform.incremental_order && !isValidIncrementalOrder(transform.incremental_order)) {
      issues.push(issue('job.validation.transform_incremental_order_invalid', { index, value: transform.incremental_order }));
    }

    if (transform.rownum_order_field && !isValidFieldName(transform.rownum_order_field)) {
      issues.push(issue('job.validation.transform_rownum_invalid', { index, value: transform.rownum_order_field }));
    }
  });
};

const validateWorkflowFunctions = (job, issues) => {
  if (!job.workflow_functions || job.workflow_functions.length === 0) {
    return;
  }

  job.workflow_functions.forEach((wf, index) => {
    if (!wf) {
      issues.push(issue('job.validation.workflow_nil', { index }));
      return;
    }

    if (!wf.name || wf.name.trim() === '') {
      issues.push(issue('job.validation.workflow_name_required', { index }));
    } else if (!isValidFunctionName(wf.name)) {
      issues.push(issue('job.validation.workflow_name_invalid', { index, value: wf.name }));
    }

    if (!wf.platform || wf.platform.trim() === '') {
      issues.push(issue('job.validation.workflow_platform_required', { index }));
    } else {
      const validPlatforms = ['dify', 'n8n', 'dpilot'];
      if (!validPlatforms.includes(wf.platform.toLowerCase())) {
        issues.push(issue('job.validation.workflow_platform_invalid', { index, value: wf.platform }));
      }
    }

    if (!wf.appid || wf.appid.trim() === '') {
      issues.push(issue('job.validation.workflow_appid_required', { index }));
    }
  });
};

const validateWorkflowFunctionUniqueness = (job, issues) => {
  if (!job.workflow_functions || job.workflow_functions.length === 0) {
    return;
  }

  const seen = {};
  job.workflow_functions.forEach((wf, index) => {
    if (!wf?.name) {
      return;
    }

    if (seen[wf.name] !== undefined) {
      issues.push(issue('job.validation.workflow_name_duplicate', {
        index,
        value: wf.name,
        first_index: seen[wf.name],
      }));
      return;
    }

    seen[wf.name] = index;
  });
};

const validateProjectionFunctions = (job, issues) => {
  if (!job.workflow_functions || job.workflow_functions.length === 0) {
    return;
  }

  const funcMap = {};
  job.workflow_functions.forEach((wf) => {
    if (wf?.name) {
      funcMap[wf.name] = true;
    }
  });

  if (!job.transforms || job.transforms.length === 0) {
    return;
  }

  job.transforms.forEach((transform, index) => {
    if (!transform?.projection) {
      return;
    }

    const usedFuncs = extractFunctionsFromProjection(transform.projection);
    usedFuncs.forEach((name) => {
      if (!funcMap[name]) {
        issues.push(issue('job.validation.projection_function_undefined', { index, name }));
      }
    });
  });
};

const validateProjectionSyntax = (job, issues) => {
  if (!job.transforms || job.transforms.length === 0) {
    return;
  }

  job.transforms.forEach((transform, index) => {
    if (!transform?.projection || transform.projection.trim() === '') {
      return;
    }

    validateProjection(transform.projection, index, issues);
  });
};

const validateProjection = (projection, index, issues) => {
  splitProjection(projection).forEach((item) => {
    const normalized = item.trim();
    if (!normalized) {
      issues.push(issue('job.validation.projection_item_invalid', { index, value: item }));
      return;
    }

    if (normalized === '*') {
      return;
    }

    if (normalized.includes('(') || normalized.includes(')')) {
      validateProjectionFunctionItem(normalized, index, issues);
      return;
    }

    if (!isValidFieldName(normalized)) {
      issues.push(issue('job.validation.projection_field_invalid', { index, value: normalized }));
    }
  });
};

const validateProjectionFunctionItem = (item, index, issues) => {
  const match = item.match(/^([A-Za-z0-9_]+)\(([^()]*)\)\s+as\s+(.+)$/);
  if (!match) {
    const looseMatch = item.match(/^([A-Za-z0-9_]+)\(([^()]*)\)$/);
    if (looseMatch) {
      issues.push(issue('job.validation.projection_function_alias_required', { index, value: item }));
      return;
    }

    issues.push(issue('job.validation.projection_item_invalid', { index, value: item }));
    return;
  }

  const [, funcName, argName, rawAliasName] = match;
  const trimmedArg = argName.trim();
  const aliasName = rawAliasName.trim();

  if (!isValidFunctionName(funcName)) {
    issues.push(issue('job.validation.projection_item_invalid', { index, value: item }));
  }

  if (!trimmedArg) {
    issues.push(issue('job.validation.projection_function_arg_required', { index, value: item }));
  } else if (!isValidFieldName(trimmedArg)) {
    issues.push(issue('job.validation.projection_field_invalid', { index, value: trimmedArg }));
  }

  if (!isValidFieldName(aliasName)) {
    issues.push(issue('job.validation.projection_alias_invalid', { index, value: aliasName }));
  }
};

const extractFunctionsFromProjection = (projection) => {
  const functions = [];
  const seen = {};

  projection.split(',').forEach((field) => {
    const normalized = field.trim();
    if (!normalized || normalized === '*') return;

    const idx = normalized.indexOf('(');
    if (idx > 0) {
      const funcName = normalized.substring(0, idx).trim();
      if (isValidFunctionName(funcName) && !seen[funcName]) {
        functions.push(funcName);
        seen[funcName] = true;
      }
    }
  });

  return functions;
};

const splitProjection = (projection) => {
  const parts = [];
  let start = 0;
  let depth = 0;

  for (let i = 0; i < projection.length; i += 1) {
    const char = projection[i];
    if (char === '(') depth += 1;
    if (char === ')') depth -= 1;

    if (char === ',' && depth === 0) {
      parts.push(projection.slice(start, i));
      start = i + 1;
    }
  }

  parts.push(projection.slice(start));
  return parts;
};

const isValidFieldName = (name) => /^[A-Za-z0-9_]+$/.test(name || '');
const isValidFunctionName = (name) => /^[A-Za-z0-9_]+$/.test(name || '');
const isValidIncrementalOrder = (value) => ['ASC', 'DESC'].includes(String(value || '').toUpperCase());
const isValidTableName = (name) => /^[A-Za-z0-9_]+(\.[A-Za-z0-9_]+)?$/.test((name || '').trim());
const isValidHost = (value) => {
  const trimmed = String(value || '').trim();
  if (!trimmed) return false;

  const ipv4Pattern = /^(25[0-5]|2[0-4]\d|1?\d?\d)(\.(25[0-5]|2[0-4]\d|1?\d?\d)){3}$/;
  const hostnamePattern = /^(?=.{1,253}$)(?!-)([A-Za-z0-9-]{1,63}\.)*[A-Za-z0-9](?:[A-Za-z0-9-]{0,61}[A-Za-z0-9])?$/;

  return ipv4Pattern.test(trimmed) || hostnamePattern.test(trimmed);
};
