# light-similarity

可扩展**代码相似度检测**服务：解析 → 结构 token → 指纹/索引剪枝 → GST 精比 → 报告。

工程形态对齐 light-sandbox：Go 1.27+、go-zero（HTTP + gRPC 同引擎）、CLI、yaml 配置、统一包络、HMAC 鉴权可开关。

## 算法

1. **结构 tokenization**（JPlag 思路）：忽略空白、注释、标识符名；保留控制结构、运算符、字面量类别等。  
2. **两两精比**：Greedy String Tiling + Karp–Rabin（最小匹配长度 `MinMatch`，默认 12）。  
   相似度：`sim = (covA + covB) / (|A| + |B|)`（Dice）。  
3. **大批量剪枝**（SourcererCC 思路）：n-gram 部分倒排；规模较大时可选 MinHash + LSH。

### 论文引用

- Prechelt, Malpohl, Philippsen — *Finding Plagiarisms among a Set of Programs with JPlag* (JUCS 2002)  
- Wise — *Running Karp-Rabin Matching and Greedy String Tiling* (1993)  
- Sajnani et al. — *SourcererCC* (ICSE 2016)  
- Karp & Rabin — 滚动哈希

## 语言

内置：`java` / `python` / `go` / `c` / `cpp`。

| 语言 | 前端 |
| --- | --- |
| Java / Python / C / C++ | `structlex` 结构词法（关键字表）；可用 `grammars/generate.sh` 生成 ANTLR 解析器后换 `StructureListener` |
| Go | `go/ast` |

扩语言：实现 `lang.Frontend` → `Registry.Register` → 加测试样例。详见 `grammars/README.md`。

### C/C++ 限制

首版面向**单文件/少依赖**提交：跳过 `#include` / `#define` 等预处理行，不展开系统头。完整预处理为后续增强。

## 克隆

```bash
git clone --recurse-submodules git@github.com:jiangbyte/light-similarity.git
# 若已克隆未拉子模块：
git submodule update --init --recursive
```

子模块约定：

| 路径 | 仓库 | 作用 |
| --- | --- | --- |
| `.cursorrules` | [zeromicro/ai-context](https://github.com/zeromicro/ai-context) | go-zero / AI 上下文约定 |
| `ai-skills` | [jiangbyte/ai-skills](https://github.com/jiangbyte/ai-skills) | 个人 Cursor rules/skills |
| `.cursor` | → `ai-skills/.cursor`（符号链接） | 项目级 Cursor 规则入口 |

## 快速开始

```bash
make tidy
make build
make build-cli
./bin/light-similarity -f etc/similarity.yaml

# CLI
./bin/light-similarity-cli compare a.java b.java --lang java
./bin/light-similarity-cli batch --dir ./subs --lang java
```

### HTTP

- `GET /api/v1/health`
- `POST /api/v1/compare` — 同步比对
- `POST /api/v1/jobs` / `GET /api/v1/jobs/:id` — 异步批量

### 配置要点（`etc/similarity.yaml`）

- `Compare.MinMatch` / `Threshold` / `TopK` / `MaxConcurrent` / `EnableLSH`
- `Auth.Enabled`（demo 默认关；生产配 `AccessKeys` 或 `SIMILARITY_ACCESS_KEYS`）

## 明确不做（首版）

- 语义嵌入 / LLM 相似度  
- 完整 C 预处理器与系统头解析  
- 分布式多机索引（单进程 worker 池）
