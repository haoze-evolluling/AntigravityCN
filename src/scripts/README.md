# 开发与维护工具脚本 (Scripts)

本目录包含 AntigravityCN 项目开发、构建、词典维护所需的辅助工具脚本。

以下命令均从仓库根目录执行。

---

## 脚本清单与功能说明

| 脚本文件 | 运行时环境 | 主要功能描述 | 常用执行命令 |
| :--- | :--- | :--- | :--- |
| **`build_preload.js`** | Node.js | 将 `src/patches/src/preload/` 下的分模块源码组装为 `src/patches/preload.js` | `node src/scripts/build_preload.js` |
| **`test_engine.js`** | Node.js | 使用 Node VM 加载 `preload.js` 并断言翻译规则、上下文判定与思考链隔离等行为 | `node src/scripts/test_engine.js` |
| **`audit_locales.js`** | Node.js | 审查本地化词典中的潜在问题：检测跨文件词条重叠、末尾标点变体（句号/冒号）及连字符与空格变体 | `node src/scripts/audit_locales.js` |
| **`prune_locales.js`** | Node.js | 对照当前运行版本的 UI 前端包审计词典，删除当前版本不存在、自映射及旧版中英混排词条；服务端下发或运行时拼接的词条通过 `locale_allowlist.json` 保留 | `node src/scripts/prune_locales.js`（预览）<br>`node src/scripts/prune_locales.js --write`（写回） |
| **`import_dictionary.js`** | Node.js | 导入上游汉化项目的 `dictionary.js` 词表（合并 coreWords、剔除自映射与占位符键），按通用/对话/设置/工作区职责拆分写入 `src/patches/locales/zh-CN/*.json` | `node src/scripts/import_dictionary.js <dictionary.js 路径>`（预览）<br>`node src/scripts/import_dictionary.js <dictionary.js 路径> --write`（写回） |

---

## 维护规范

1. **图标来源**：界面图标统一使用第三方 Material Symbols Rounded 图标库，存放于 `src/assets/icons/`，由 `src/icons.go` 内嵌使用，不再维护自绘图标或图标字体子集。
2. **版本跟随**：Antigravity 升级后先运行 `prune_locales.js` 预览审计结果，确认无误后再加 `--write` 精简词典。
