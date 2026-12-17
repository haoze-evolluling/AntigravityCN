const fs = require('fs');
const path = require('path');

/**
 * 导入上游汉化项目的词表，并按本项目四个模块的职责拆分写入 patches/locales/zh-CN/*.json。
 *
 * 用法（从仓库根目录执行）:
 *   node src/scripts/import_dictionary.js <dictionary.js 路径>            预览统计与剔除示例
 *   node src/scripts/import_dictionary.js <dictionary.js 路径> --write    写回词典文件
 *
 * 来源规则:
 *   - dictionary：词表主体，完全替换现有词典。自映射（英文译英文，如 WSL、Chromium）、含中文/空白/控制字符的键、
 *     含占位符或数字比例的键与全角标点键不收录，这些条目由运行时动态规则处理，录入后反而会拦截规则。
 *   - coreWords：上游为逐句翻译引擎，dictionary 只收「纯界面短语」，单字动作词仅作分词兜底；本项目整串精确查表，
 *     因此把 coreWords 中未被 dictionary 收录的条目一并并入词典，保证单字按钮与碎片翻译与上游一致。
 *   - 按模块路由：以英文键分词命中界面范畴词表（首词优先，长句按出现次数），未命中归入 通用。
 */

const localesDir = path.resolve(__dirname, '../patches/locales/zh-CN');
const MODULES = ['通用', '对话', '设置', '工作区'];

const ROUTES = {
  设置: [
    'setting', 'settings', 'preference', 'preferences', 'appearance', 'theme', 'themes', 'color', 'font', 'model', 'models',
    'quota', 'credit', 'credits', 'billing', 'account', 'google', 'telemetry', 'sandbox', 'privacy', 'notification',
    'notifications', 'language', 'shortcut', 'shortcuts', 'editor', 'zoom', 'provider', 'providers', 'plan', 'security',
    'allowlist', 'denylist', 'domains', 'proxy', 'update', 'updates', 'version', 'email', 'timezone', 'accessibility',
    'experiment', 'developer', 'about', 'wsl', 'distro', 'distros', 'preset', 'presets', 'trim', 'gpu', 'media', 'audio'
  ],
  工作区: [
    'workspace', 'workspaces', 'project', 'projects', 'git', 'branch', 'branches', 'worktree', 'worktrees', 'commit',
    'commits', 'repository', 'repo', 'repos', 'mcp', 'skill', 'skills', 'rule', 'rules', 'hook', 'hooks', 'plugin',
    'plugins', 'pull', 'push', 'fetch', 'merge', 'rebase', 'stash', 'diff', 'file', 'files', 'folder', 'folders',
    'directory', 'directories', 'path', 'paths', 'workflow', 'workflows', 'customization', 'customizations',
    'subagent', 'subagents', 'swarm', 'terminal', 'search', 'index', 'indexing', 'ignore', 'sdd', 'workforce',
    'clickup', 'notion', 'jira', 'linear', 'sentry', 'stripe', 'shopify', 'salesforce', 'hubspot', 'jenkins',
    'github', 'gitlab', 'firebase', 'playwright', 'puppeteer', 'docusign', 'database', 'databricks'
  ],
  对话: [
    'message', 'messages', 'chat', 'conversation', 'conversations', 'prompt', 'prompts', 'agent', 'agents', 'thinking',
    'thought', 'tool', 'tools', 'browser', 'run', 'runs', 'command', 'commands', 'log', 'logs', 'console', 'output',
    'response', 'responses', 'timeline', 'queue', 'queued', 'voice', 'image', 'video', 'attach', 'attachment',
    'attachments', 'upload', 'banner', 'sidebar', 'archive', 'pinned', 'rename', 'share', 'copy', 'stop', 'retry'
  ]
};

const ROUTE_INDEX = new Map();
for (const [module, words] of Object.entries(ROUTES)) {
  for (const word of words) if (!ROUTE_INDEX.has(word)) ROUTE_INDEX.set(word, module);
}

const CJK = /[㐀-鿿豈-﫿]/;
const PLACEHOLDER = /\$\{|%s|%d|\d\s?%|\s%of\s|^%/;
const FULL_WIDTH_JOINERS = /[，、。；：！？（）【】]/;

function keyWords(key) {
  return key.toLowerCase().replace(/[^a-z0-9]+/g, ' ').trim().split(' ').filter(Boolean);
}

function pickModule(key) {
  const words = keyWords(key);
  if (!words.length) return '通用';
  const isSentence = /[.!?…]\s*$/.test(key.trim()) || words.length >= 8;
  if (isSentence) {
    const counts = new Map();
    for (const word of words) {
      const module = ROUTE_INDEX.get(word);
      if (module) counts.set(module, (counts.get(module) || 0) + 1);
    }
    if (counts.size) {
      return [...counts].sort((a, b) => b[1] - a[1] || MODULES.indexOf(a[0]) - MODULES.indexOf(b[0]))[0][0];
    }
  }
  for (const word of words) {
    const module = ROUTE_INDEX.get(word);
    if (module) return module;
  }
  return '通用';
}

function rejectReason(key, value) {
  if (typeof key !== 'string' || typeof value !== 'string' || !key || !value) return '空键值';
  if (CJK.test(key)) return '含中文键';
  if (key !== key.trim() || /[\u0000-\u001f\u007f]/.test(key)) return '空白或控制字符键';
  if (key.toLowerCase() === value.toLowerCase()) return '自映射';
  if (PLACEHOLDER.test(key)) return '占位符或比例键';
  if (FULL_WIDTH_JOINERS.test(key)) return '全角标点键';
  return '';
}

function serialize(data) {
  return JSON.stringify(data, null, 2).replace(/\n/g, '\r\n') + '\r\n';
}

function sortObject(store) {
  return Object.fromEntries([...store].sort(([a], [b]) => {
    const la = a.toLowerCase();
    const lb = b.toLowerCase();
    if (la !== lb) return la < lb ? -1 : 1;
    return a < b ? -1 : a > b ? 1 : 0;
  }));
}

function main() {
  const [, , target, ...flags] = process.argv;
  if (!target) throw new Error('请指定上游 dictionary.js 路径');
  const write = flags.includes('--write');

  const source = require(path.resolve(target));
  const { dictionary, coreWords = {} } = source;
  if (!dictionary || typeof dictionary !== 'object') throw new Error('目标文件未导出 dictionary');

  const buckets = Object.fromEntries(MODULES.map((name) => [name, new Map()]));
  const rejected = [];
  const conflicts = [];

  const add = (key, value, origin) => {
    const bucket = buckets[pickModule(key)];
    const previous = bucket.get(key);
    if (previous !== undefined && previous !== value) conflicts.push([key, previous, value, origin]);
    bucket.set(key, value);
  };

  for (const [key, value] of Object.entries(dictionary)) {
    const reason = rejectReason(key, value);
    if (reason) {
      rejected.push([key, reason]);
      continue;
    }
    add(key, value, 'dictionary');
  }

  const covered = new Set();
  for (const bucket of Object.values(buckets)) for (const key of bucket.keys()) covered.add(key.toLowerCase());
  let addedCore = 0;
  for (const [key, value] of Object.entries(coreWords)) {
    const lower = key.toLowerCase();
    if (covered.has(lower)) continue;
    const reason = rejectReason(key, value);
    if (reason) {
      rejected.push([key, `coreWords:${reason}`]);
      continue;
    }
    add(key, value, 'coreWords');
    covered.add(lower);
    addedCore++;
  }

  const total = Object.values(buckets).reduce((sum, bucket) => sum + bucket.size, 0);
  const selfMaps = rejected.filter(([, r]) => r === '自映射' || r === 'coreWords:自映射');
  console.log(`[*] 来源: ${path.resolve(target)}`);
  console.log(`    dictionary ${Object.keys(dictionary).length} 条，coreWords ${Object.keys(coreWords).length} 条（并入 ${addedCore} 条）`);
  console.log(`    收录 ${total} 条，剔除 ${rejected.length} 条（自映射 ${selfMaps.length} 条）`);
  for (const [key, reason] of rejected.filter(([, r]) => !r.endsWith('自映射')).slice(0, 8)) {
    console.log(`    剔除 [${reason}] ${JSON.stringify(key)}`);
  }
  if (conflicts.length) {
    console.log(`[!] 同模块键值冲突 ${conflicts.length} 处（后者覆盖前者）:`);
    for (const [key, from, to, origin] of conflicts.slice(0, 8)) console.log(`    ${JSON.stringify(key)}: ${from} -> ${to} (${origin})`);
  }

  console.log('\n模块      条数');
  for (const name of MODULES) console.log(`${name.padEnd(6)} ${String(buckets[name].size).padStart(6)}`);
  console.log(`合计   ${String(total).padStart(6)}`);

  if (!write) {
    console.log('\n[i] 预览模式，未修改文件；追加 --write 写回。');
    return;
  }

  for (const name of MODULES) {
    fs.writeFileSync(path.join(localesDir, `${name}.json`), serialize(sortObject(buckets[name])), 'utf8');
  }
  console.log('\n[OK] 已写回 patches/locales/zh-CN/*.json');
}

try {
  main();
} catch (err) {
  console.error('[错误]', err.message);
  process.exit(1);
}
