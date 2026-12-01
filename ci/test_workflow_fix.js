#!/usr/bin/env node
/**
 * Tests for the super-linter fix (issue #1).
 * Each test describes a property of the fix and passes/fails independently.
 *
 * Run from repo root:
 *   npm install js-yaml && node ci/test_workflow_fix.js
 * Or with npx:
 *   npx --yes js-yaml && node ci/test_workflow_fix.js
 *
 * Requires js-yaml: npm install js-yaml
 */
const fs = require('fs');
const path = require('path');

// Resolve workspace root as two levels up from this script (ci/test_workflow_fix.js)
const WORKSPACE = path.resolve(__dirname, '..');

// Load js-yaml - must be installed first
let yaml;
try {
  yaml = require('js-yaml');
} catch (e) {
  console.error('Missing dependency: install js-yaml with `npm install js-yaml`');
  process.exit(2);
}

function loadYaml(relPath) {
  const absPath = path.join(WORKSPACE, relPath);
  return yaml.load(fs.readFileSync(absPath, 'utf8'));
}

function readRaw(relPath) {
  return fs.readFileSync(path.join(WORKSPACE, relPath), 'utf8');
}

let passed = 0;
let failed = 0;
const failures = [];

function test(name, fn) {
  try {
    fn();
    console.log(`  PASS: ${name}`);
    passed++;
  } catch (e) {
    console.log(`  FAIL: ${name}`);
    console.log(`        ${e.message.split('\n')[0]}`);
    failed++;
    failures.push({ name, error: e.message.split('\n')[0] });
  }
}

function assert(cond, msg) {
  if (!cond) throw new Error(msg || 'assertion failed');
}

function assertContains(str, sub, msg) {
  if (!str.includes(sub)) throw new Error(msg || `Expected to contain: ${sub}`);
}

function assertNotContains(str, sub, msg) {
  if (str.includes(sub)) throw new Error(msg || `Expected NOT to contain: ${sub}`);
}

// ───────────────────────────────────────────
// linter.yml tests
// ───────────────────────────────────────────
console.log('\n[linter.yml]');

test('super-linter is at version 9.0.0', () => {
  const raw = readRaw('.github/workflows/linter.yml');
  assertContains(raw, '# 9.0.0', 'super-linter version comment must be 9.0.0');
  assertNotContains(raw, '# 8.', 'super-linter must not use v8.x');
});

test('super-linter uses v9 commit hash 2da136927bd4a73596db63044b504547c62cb854', () => {
  const raw = readRaw('.github/workflows/linter.yml');
  assertContains(raw, 'super-linter/super-linter@2da136927bd4a73596db63044b504547c62cb854');
});

test('failed-build-issue-action uses drivendataorg (not jayqi)', () => {
  const raw = readRaw('.github/workflows/linter.yml');
  assertContains(raw, 'drivendataorg/failed-build-issue-action');
  assertNotContains(raw, 'jayqi/failed-build-issue-action');
});

test('failed-build-issue-action does NOT pass github-token param', () => {
  const wf = loadYaml('.github/workflows/linter.yml');
  const steps = wf.jobs['check-super-linter'].steps;
  const fbStep = steps.find(s => s.uses && s.uses.includes('failed-build-issue-action'));
  assert(fbStep, 'failed-build-issue-action step must exist');
  assert(!fbStep.with || !fbStep.with['github-token'], 'github-token must not be passed to failed-build-issue-action');
});

test('ai-inference step has continue-on-error: true', () => {
  const wf = loadYaml('.github/workflows/linter.yml');
  const steps = wf.jobs['check-super-linter'].steps;
  const aiStep = steps.find(s => s.id === 'ai-linter-analysis');
  assert(aiStep, 'ai-linter-analysis step must exist');
  assert(aiStep['continue-on-error'] === true, 'ai-linter-analysis must have continue-on-error: true');
});

test('get-analysis-output step has continue-on-error: true', () => {
  const wf = loadYaml('.github/workflows/linter.yml');
  const steps = wf.jobs['check-super-linter'].steps;
  const step = steps.find(s => s.id === 'get-analysis-output');
  assert(step, 'get-analysis-output step must exist');
  assert(step['continue-on-error'] === true, 'get-analysis-output must have continue-on-error: true');
});

test('get-analysis-output guards against empty RESPONSE_FILE', () => {
  const raw = readRaw('.github/workflows/linter.yml');
  assertContains(raw, '[ -n "$RESPONSE_FILE" ]', 'must guard against empty RESPONSE_FILE');
  assertContains(raw, '[ -s "$RESPONSE_FILE" ]', 'must guard against missing RESPONSE_FILE');
});

test('get-analysis-output uses uuidgen with tr -d to strip hyphens', () => {
  const raw = readRaw('.github/workflows/linter.yml');
  assertContains(raw, 'uuidgen | tr -d', 'delimiter must use uuidgen piped through tr -d');
});

// ───────────────────────────────────────────
// fixers.yml tests
// ───────────────────────────────────────────
console.log('\n[fixers.yml]');

test('COPILOT_TOKEN is at job-level env (not step-level)', () => {
  const wf = loadYaml('.github/workflows/fixers.yml');
  const job = wf.jobs['fix-golangci'];
  assert(job.env && job.env.COPILOT_TOKEN, 'COPILOT_TOKEN must be at job env level');
});

test('COPILOT_TOKEN step-level env is removed from copilot-cli step', () => {
  const wf = loadYaml('.github/workflows/fixers.yml');
  const steps = wf.jobs['fix-golangci'].steps;
  const copilotStep = steps.find(s => s.uses && s.uses.includes('copilot-cli'));
  assert(copilotStep, 'copilot-cli step must exist');
  assert(!copilotStep.env || !copilotStep.env.COPILOT_TOKEN,
    'COPILOT_TOKEN must not be in copilot-cli step env');
});

test('fixers.yml has zizmor ignore comment for COPILOT_TOKEN', () => {
  const raw = readRaw('.github/workflows/fixers.yml');
  assertContains(raw, 'zizmor: ignore[secrets-outside-env]');
});

// ───────────────────────────────────────────
// update.yml tests
// ───────────────────────────────────────────
console.log('\n[update.yml]');

test('WORKFLOW_TOKEN is at job-level env (not step-level)', () => {
  const wf = loadYaml('.github/workflows/update.yml');
  const job = wf.jobs['check-versions'];
  assert(job.env && job.env.WORKFLOW_TOKEN !== undefined,
    'WORKFLOW_TOKEN must be at job env level');
});

test('WORKFLOW_TOKEN step-level env is removed from checkout step', () => {
  const wf = loadYaml('.github/workflows/update.yml');
  const steps = wf.jobs['check-versions'].steps;
  const checkoutStep = steps.find(s => s.uses && s.uses.includes('actions/checkout'));
  assert(checkoutStep, 'checkout step must exist');
  assert(!checkoutStep.env || !checkoutStep.env.WORKFLOW_TOKEN,
    'WORKFLOW_TOKEN must not be in checkout step env');
});

test('update.yml has zizmor ignore comment for WORKFLOW_TOKEN', () => {
  const raw = readRaw('.github/workflows/update.yml');
  assertContains(raw, 'zizmor: ignore[secrets-outside-env]');
});

// ───────────────────────────────────────────
// verifiers.yml tests
// ───────────────────────────────────────────
console.log('\n[verifiers.yml]');

test('failed-build-issue-action in verifiers uses drivendataorg', () => {
  const raw = readRaw('.github/workflows/verifiers.yml');
  assertContains(raw, 'drivendataorg/failed-build-issue-action');
  assertNotContains(raw, 'jayqi/failed-build-issue-action');
});

test('verifiers.yml ai-inference step has continue-on-error: true', () => {
  const wf = loadYaml('.github/workflows/verifiers.yml');
  const steps = wf.jobs['check-golangci'].steps;
  const aiStep = steps.find(s => s.id === 'ai-linter-analysis');
  assert(aiStep, 'ai-linter-analysis step must exist');
  assert(aiStep['continue-on-error'] === true, 'must have continue-on-error: true');
});

test('verifiers.yml get-analysis-output step has continue-on-error: true', () => {
  const wf = loadYaml('.github/workflows/verifiers.yml');
  const steps = wf.jobs['check-golangci'].steps;
  const step = steps.find(s => s.id === 'get-analysis-output');
  assert(step, 'get-analysis-output step must exist');
  assert(step['continue-on-error'] === true, 'must have continue-on-error: true');
});

test('verifiers.yml get-analysis-output guards against empty RESPONSE_FILE', () => {
  const raw = readRaw('.github/workflows/verifiers.yml');
  assertContains(raw, '[ -n "$RESPONSE_FILE" ]');
  assertContains(raw, '[ -s "$RESPONSE_FILE" ]');
});

test('verifiers.yml COPILOT_TOKEN at job-level env for reduce-tech-debt', () => {
  const wf = loadYaml('.github/workflows/verifiers.yml');
  const job = wf.jobs['reduce-tech-debt'];
  assert(job.env && job.env.COPILOT_TOKEN, 'COPILOT_TOKEN must be at job env level');
});

test('verifiers.yml copilot-cli step has no step-level COPILOT_TOKEN env', () => {
  const wf = loadYaml('.github/workflows/verifiers.yml');
  const steps = wf.jobs['reduce-tech-debt'].steps;
  const copilotStep = steps.find(s => s.uses && s.uses.includes('copilot-cli'));
  assert(copilotStep, 'copilot-cli step must exist');
  assert(!copilotStep.env || !copilotStep.env.COPILOT_TOKEN,
    'COPILOT_TOKEN must not be at step level');
});

// ───────────────────────────────────────────
// .jscpd.json tests
// ───────────────────────────────────────────
console.log('\n[.jscpd.json]');

test('.jscpd.json exists', () => {
  assert(fs.existsSync(path.join(WORKSPACE, '.jscpd.json')), '.jscpd.json must exist');
});

test('.jscpd.json has gitignore: true', () => {
  const cfg = JSON.parse(readRaw('.jscpd.json'));
  assert(cfg.gitignore === true, 'gitignore must be true');
});

test('.jscpd.json ignores .sum, .out, .test files', () => {
  const cfg = JSON.parse(readRaw('.jscpd.json'));
  assert(Array.isArray(cfg.ignore), 'ignore must be an array');
  assertContains(cfg.ignore.join(','), '.sum');
  assertContains(cfg.ignore.join(','), '.out');
  assertContains(cfg.ignore.join(','), '.test');
});

// ───────────────────────────────────────────
// .github/actionlint.yaml tests
// ───────────────────────────────────────────
console.log('\n[.github/actionlint.yaml]');

test('.github/actionlint.yaml exists', () => {
  assert(fs.existsSync(path.join(WORKSPACE, '.github/actionlint.yaml')), '.github/actionlint.yaml must exist');
});

test('.github/actionlint.yaml suppresses unknown models permission', () => {
  const raw = readRaw('.github/actionlint.yaml');
  assertContains(raw, 'models', 'actionlint config must suppress the models permission warning');
});

// ───────────────────────────────────────────
// Summary
// ───────────────────────────────────────────
console.log(`\n${'─'.repeat(60)}`);
console.log(`Results: ${passed} passed, ${failed} failed`);
if (failures.length > 0) {
  console.log('\nFailed tests:');
  failures.forEach(f => console.log(`  - ${f.name}: ${f.error}`));
}
process.exit(failed > 0 ? 1 : 0);
