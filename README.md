<div align="center">

# light-similarity

**基于 go-zero 的代码相似度检测**

结构 token · GST + Karp–Rabin · 大批量剪枝 · HTTP + gRPC + CLI

[![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![go-zero](https://img.shields.io/badge/go--zero-1.9.2-blue)](https://go-zero.dev/)
[![gRPC](https://img.shields.io/badge/gRPC-supported-244c5a?logo=grpc&logoColor=white)](https://grpc.io/)
[![ANTLR](https://img.shields.io/badge/ANTLR-4-red)](https://www.antlr.org/)
[![License](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](./LICENSE)

</div>

---

## 特性

- **结构 token**：统一 ANTLR Go target；忽略标识符名，保留控制结构 / 运算符 / 字面量类别
- **精比**：Greedy String Tiling + Karp–Rabin（`MinMatch` 可配，默认 12）
- **大批量剪枝**：SourcererCC 风格部分倒排（θ 前缀 / size / 上界）；可选 MinHash + LSH
- **双协议 + CLI**：HTTP `/api/v1/*` + gRPC `similarity.Similarity` 同引擎；本地 `compare` / `batch`
- **同步 / 异步**：`POST /compare` 同步；`POST /jobs` + `GET /jobs/:id`（TTL 可配）；进度字段 `phase` / `submission_*` / `pair_*`
- **目录 / 压缩包**：`pkg/ingest` 统一摄入；HTTP `POST /jobs/upload`；JSON `source_dir`（需 `SubmissionRoot`）；CLI `--dir` / `--archive`
- **两级并发**：提交级 Tokenize 池 + GST worker 池；候选对可按 Shared 截断 `MaxCandidatePairs`
- **多语言可扩展**：内置 Java / Python / Go / C / C++；新语言 = 生成 parser + `Frontend` + 注册
- **逐任务参数**：`min_match` / `threshold` / `top_k` / `workers` / `tokenize_workers` / `ngram_size` / `enable_lsh` / `omit_matches` 等可请求或 CLI 覆盖；未传用代码默认
- **出站回调**：yaml `Callbacks[]`；job 终态并行 HMAC POST（与入站同算法、密钥独立）；请求不带 `callback_url`
- **签名鉴权**：类微信 HMAC，可开关；禁 Bearer
- **可观测**：Prometheus；统一 JSON 包络；请求体上限 / 超时可配

## 技术选型

- 运行时：Go 1.27 · [go-zero](https://github.com/zeromicro/go-zero) · gRPC
- 解析：[antlr4-go](https://github.com/antlr4-go/antlr) · [grammars-v4](https://github.com/antlr/grammars-v4)
- 算法：JPlag 结构 token 思路 · Wise GST+KR · SourcererCC 候选过滤
- 契约：`desc/similarity.api`（HTTP）· `pb/similarity.proto`（gRPC）

```text
.
├── common/           统一错误码与 HTTP 包络
├── desc/             goctl HTTP API 定义
├── pb/               gRPC protobuf
├── etc/              运行配置（similarity.yaml）
├── cmd/              CLI（compare / batch）
├── internal/         HTTP handler / logic / middleware / gRPC server
├── pkg/
│   ├── auth/         签名验签、密钥表、nonce 防重放
│   ├── tokenize/     统一 Token 模型
│   ├── lang/         Frontend 注册与各语言 ANTLR 前端
│   ├── index/        n-gram / 部分倒排 / LSH
│   ├── compare/      GST+KR、批量编排、引擎
│   ├── ingest/       目录 / zip / tar.gz 统一摄入
│   ├── callback/     出站 HMAC 回调调度
│   └── jobstore/     异步任务内存存储（进度 / in-flight / 终态回调）
├── grammars/         .g4 拉取与 generate.sh
└── test/
    ├── testdata/     Type-1～4 样例对
    └── integration/  克隆类型矩阵与端到端
```

## 环境要求

| 项 | 说明 |
| --- | --- |
| Go | 1.27+（编译本项目） |
| JDK | 11+（仅重新生成 ANTLR 解析器时需要） |
| 网络 | `./grammars/generate.sh` 需访问 grammars-v4 / antlr.org |

## 快速开始

```bash
make tidy
make build
make build-cli
make run
# 等价：./bin/light-similarity -f etc/similarity.yaml
```

| 服务 | 默认地址 |
| --- | --- |
| HTTP | `http://127.0.0.1:8890` |
| gRPC | `127.0.0.1:8891` |
| Prometheus（HTTP） | `http://127.0.0.1:9093/metrics` |
| Prometheus（gRPC） | `http://127.0.0.1:9094/metrics` |

配置文件：[`etc/similarity.yaml`](etc/similarity.yaml)。冒烟：

```bash
curl -s localhost:8890/api/v1/health
```

## 请求与输入约定

三种入口（HTTP / gRPC / CLI）共用同一套「提交」模型与目录布局；协议只回**摘要**，明细一律落盘（见「结果外置」）。

### 目录 / 压缩包布局（`pkg/ingest`）

目录与 **zip / tar.gz** 规则相同。

**推荐：顶层一目录 = 一份提交（多文件）**

```text
subs.zip 或 ./subs/
├── alice/
│   ├── Main.java
│   └── Util.java
├── bob/
│   └── Main.java
└── carol/
    └── Main.java
```

- 提交 `id` = 顶层目录名（`alice` / `bob`）
- 文件 `path` 保留相对路径（如 `alice/Main.java`），会出现在结果 `a_files` / match 的 `a_file`

**扁平：无顶层子目录时，每个源文件 = 一份提交**

```text
a.java
b.java
```

- 提交 `id` = 文件名；适合两两小样例

其它：

- 扩展名：`.java` / `.py` / `.go` / `.c|.h` / `.cpp|.cc|.cxx|.hpp|.hh`；可再按请求 `language` 过滤
- 忽略 `__MACOSX`、`.DS_Store`、隐藏名；拒绝 Zip Slip（`..` / 绝对路径）
- 体积上限：`Compare.MaxSourceBytes` / `MaxArchiveBytes` / `MaxSubmissions` / `MaxFilesPerSubmission`

### HTTP

| 场景 | 方法 | 说明 |
| --- | --- | --- |
| 小批量（正文在 JSON） | `POST /api/v1/compare` | 同步；返回摘要 |
| JSON 异步 | `POST /api/v1/jobs` | `submissions` 与 compare 同形 |
| 压缩包 | `POST /api/v1/jobs/upload` | multipart：`file` + 比对参数字段 |
| 服务器本地目录 | `POST /api/v1/jobs` | `source_dir` 相对 `Compare.SubmissionRoot` |
| 查任务 | `GET /api/v1/jobs/:id` | 进度 + 摘要（无 pairs 正文） |
| 下明细 | `GET /api/v1/results/:run_id?file=…` | `pairs` / `manifest` / `parse_errors`；异步时 job id = run_id |

同步 compare 请求体：

```json
{
  "language": "java",
  "min_match": 8,
  "threshold": 0.3,
  "omit_matches": false,
  "submissions": [
    {"id": "a", "files": [{"path": "a.java", "content": "class A { ... }"}]},
    {"id": "b", "files": [{"path": "b.java", "content": "class B { ... }"}]}
  ]
}
```

响应 `data` 为摘要（`run_id` / `pair_count` / `max_similarity` / `pairs_file` / `manifest_file` 等），**不含** `pairs[]`。拉明细：

```bash
curl -s "localhost:8890/api/v1/results/<run_id>?file=pairs"
```

压缩包上传与 `source_dir`：

```bash
curl -s localhost:8890/api/v1/jobs/upload \
  -F file=@subs.zip -F language=java -F min_match=8 -F threshold=0.3 -F workers=4

# 需配置 Compare.SubmissionRoot
curl -s localhost:8890/api/v1/jobs -H 'Content-Type: application/json' -d '{
  "language": "go",
  "source_dir": "contest-a/p100",
  "threshold": 0.3,
  "workers": 8,
  "omit_matches": true
}'
```

### gRPC

与 HTTP 同语义（见 [`pb/similarity.proto`](pb/similarity.proto)）：

| RPC | 对应 |
| --- | --- |
| `Compare` | 同步比对 → 摘要 |
| `Submit` | 异步（`submissions` 或 `source_dir`） |
| `GetJob` | 任务进度 + 摘要 |
| `GetResult` | 流式下载明细（`file=pairs|manifest|parse_errors`） |

**无 upload RPC**；大二进制请用 HTTP `POST /api/v1/jobs/upload`。

### CLI

```bash
# 两文件精比：stdout 打印摘要；明细在 --output-dir/<run_id>/
./bin/light-similarity-cli compare a.java b.java --lang java --omit-matches=false

# 目录或压缩包（布局同上）；--dir 与 --archive 互斥
./bin/light-similarity-cli batch --dir ./subs --lang java --workers 8 --output-dir ./similarity-out
./bin/light-similarity-cli batch --archive ./subs.zip --lang java --threshold 0.4 --top-k 50
```

### 逐任务 Compare 参数

HTTP JSON / multipart / gRPC / CLI 均可覆盖；未传则用 `pkg/compare` 代码默认（如 `MinMatch=12`、`Threshold=0.3`）。

| 请求字段 | 覆盖规则 | 说明 |
| --- | --- | --- |
| `language` | 非空 | 语言提示 / 扩展过滤 |
| `min_match` / `threshold` / `top_k` | `>0` | GST / 阈值 / TopK |
| `workers` | `>0` | GST 并发（默认 `MaxConcurrent=8`） |
| `tokenize_workers` | `>0` | tokenize 并发；0 复用 workers |
| `ngram_size` / `max_candidate_pairs` / `max_matches` | `>0` | n-gram、候选截断、tiles 上限 |
| `enable_lsh` / `omit_matches` | 显式布尔 | 指针语义：缺省不覆盖；同步 compare 默认保留 matches |

仍仅 yaml：`MaxSourceBytes`、`MaxArchiveBytes`、`MaxSubmissions`、`MaxFilesPerSubmission`、`SubmissionRoot`、`OutputRoot`、`MaxInFlightJobs`、`TaskTTLSeconds` 等。

### 结果外置（统一 pairs_file）

同步 / 异步 / CLI **一律落盘**；协议与回调只回摘要，**不内联** `pairs[]`。

目录：`{OutputRoot}/{run_id}/`

| 文件 | 内容 |
| --- | --- |
| `manifest.json` | 参数快照；每份提交的文件列表（`path` / `bytes` / **`content` 源码正文**） |
| `pairs.jsonl` | 一行一对：`a`/`b` + **必填** `a_files`/`b_files` + `similarity` + `matches`（`a_file`/`b_file`、文件内 token 下标、源码起止行/列） |
| `parse_errors.jsonl` | 解析失败（有错才写） |

**前端展示建议**（业务系统解析）：

1. 拉 `manifest`：按提交 id 取文件 `content`，渲染完整源码
2. 拉 `pairs`：列表展示谁和谁、`similarity`
3. 点开一对：用 `matches[]` 的 `a_file`/`b_file` + `a_start_line`~`a_end_line`（及 B 侧）在两侧源码上高亮「哪里相似」

### 出站回调（异步 jobs）

任务进入 `done` / `failed` 且 yaml `Callbacks` 配置了有效目标时，向**全部**目标并行 `POST`（各目标独立密钥/重试）。签名算法与入站相同，密钥与 `Auth.AccessKeys` 分离。**请求不携带回调地址。**

推送体对齐 `GET /jobs/:id` 摘要：`job_id`、`status`、进度、`pair_count` / `pairs_file` / `manifest_file` 等（**无** pairs 数组）、`error`（failed 时）。Header：`Idempotency-Key`、`X-Similarity-Job-Id`、`X-Access-Key`、`X-Timestamp`、`X-Nonce`、`X-Sign`。

## API 约定

### 统一包络（仅 HTTP）

所有 HTTP 业务接口（含鉴权失败、参数错误、404/405）均走 `{ code, message, data }` 包络；成功与业务失败 HTTP 状态多为 `200`，以包络里的 `code` 为准（路由不存在/方法不允许仍为 404/405 状态码 + 同结构 JSON）。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `code` | int | `0` 成功；`400` 参数错误；`401` 未授权；`404` 任务/路由不存在；`-1` 未映射内部错误等 |
| `message` | string | 提示文案 |
| `data` | object \| null | 成功时的业务体；失败时通常省略 |

gRPC **无**该包络，直接返回 protobuf；错误用 gRPC status。

### 接口一览

| 协议 | 方法 | 路径 / RPC | 鉴权 | 说明 |
| --- | --- | --- | --- | --- |
| HTTP | GET | `/api/v1/health` | 否 | 健康与已注册语言 |
| HTTP | POST | `/api/v1/compare` | Auth 开启时 | 同步比对（摘要） |
| HTTP | POST | `/api/v1/jobs` | Auth 开启时 | 异步提交（`submissions` 或 `source_dir`） |
| HTTP | POST | `/api/v1/jobs/upload` | Auth 开启时 | multipart 压缩包 |
| HTTP | GET | `/api/v1/jobs/:id` | Auth 开启时 | 查询任务（进度 + 摘要） |
| HTTP | GET | `/api/v1/results/:run_id` | Auth 开启时 | 下载 `pairs`/`manifest`/`parse_errors` |
| gRPC | — | `Health` / `Compare` / `Submit` / `GetJob` / `GetResult` | 同左 | 摘要 + 流式明细 |

字段以 [`desc/similarity.api`](desc/similarity.api) / [`pb/similarity.proto`](pb/similarity.proto) 为准。明细只在落盘文件中。

### 配置要点（`etc/similarity.yaml`）

| 段 | 说明 |
| --- | --- |
| `Http` / `Grpc` | 协议开关与端口 |
| `Compare.*` | 仅服务端配额（引擎默认在代码，见上表「逐任务参数」） |
| `Compare.SubmissionRoot` / `OutputRoot` | `source_dir` 根；结果落盘根（空则 `outputs`） |
| `Compare.MaxArchiveBytes` / `MaxSubmissions` | 压缩包与提交规模上限 |
| `Compare.MaxInFlightJobs` / `TaskTTLSeconds` | 在途任务上限（超限业务码 429）；任务与结果目录 TTL（默认 `604800`=7d） |
| `Auth` | 鉴权开关与 `AccessKeys`；亦可环境变量 `SIMILARITY_ACCESS_KEYS` |
| `Callbacks[]` | 出站目标：`Name`/`URL`/`AccessKeyId`/`SignSecret`/`TimeoutMs`/`MaxRetries`/`RetryBackoffMs`/`AllowPrivateIP`；URL 非空须配 `SignSecret` |

## Docker

仓库：`registry.cn-beijing.aliyuncs.com/jiangbytecr/light-similarity`。

```bash
IMG=registry.cn-beijing.aliyuncs.com/jiangbytecr/light-similarity:latest
docker pull "$IMG"
docker run --rm -p 8890:8890 -p 8891:8891 "$IMG"
curl -s localhost:8890/api/v1/health
```

| 端口 | 用途 |
| --- | --- |
| `8890` | HTTP `/api/v1/*` |
| `8891` | gRPC `similarity.Similarity` |

### 自行构建 / 推送

```bash
make docker-build
# 推送（需先 docker login registry.cn-beijing.aliyuncs.com）
make docker-push

# 指定版本
make docker-build IMAGE_TAG=v0.1.0
make docker-push IMAGE_TAG=v0.1.0
```

## 算法与论文

流水线：ANTLR 结构 token → n-gram / 部分倒排剪枝 → GST+KR → 相似度与匹配片段。

```mermaid
flowchart TD
  A[提交集] --> B[并行 Tokenize<br/>ANTLR 结构 token]
  B --> C{可比对提交 ≥ 2?}
  C -->|否| Z[返回 parse_errors]
  C -->|是| D[指纹 + n-gram]
  D --> E[SourcererCC 部分倒排<br/>θ 前缀 / size / 上界]
  E --> F{EnableLSH 且 N≥8?}
  F -->|是| G[MinHash LSH 补强候选]
  F -->|否| H[候选集合]
  G --> H
  H --> I{候选为空?}
  I -->|是且 N≤32| J[全量对 + size filter]
  I -->|是且 N>32| K[强制 LSH]
  I -->|否| L[按 Shared 截断<br/>MaxCandidatePairs]
  J --> L
  K --> L
  L --> M[并行预筛 n-gram<br/>+ GST / Karp–Rabin]
  M --> N{sim ≥ threshold?}
  N -->|是| O[保留 pair / matches]
  N -->|否| P[丢弃]
  O --> Q[按相似度排序取 TopK]
  P --> Q
  Q --> R[输出 pairs]
```

SourcererCC 风格前缀长度（对 bag 规模 `|b|`、阈值 θ）：

```math
\mathrm{prefix}(|b|, \theta) = |b| - \lceil \theta \cdot |b| \rceil + 1
```

Size filter（两侧指纹长度 `|A|`、`|B|`）：

```math
\min(|A|, |B|) \ge \lceil \theta \cdot \max(|A|, |B|) \rceil
```

相似度（Dice；`covA` / `covB` 为 GST 覆盖的 token 数）：

```math
\mathrm{sim}(A, B) = \frac{\mathrm{cov}A + \mathrm{cov}B}{|A| + |B|}
```

| 类型 | 说明 | 本引擎 |
| --- | --- | --- |
| Type-1 | 空白 / 注释 / 布局 | 目标：高召回 |
| Type-2 | 改名标识符 / 字面量 | 目标：高召回 |
| Type-3 | 有限增删语句 | 目标：中高相似可检出 |
| Type-4 | 同语义不同写法 | **非目标**（无语义 / LLM）；测试仅观测 |

样例：`test/testdata/clones/` · 矩阵 / e2e：`test/integration/clone_types_test.go`、`e2e_accuracy_test.go`、`e2e_http_test.go`。

## 评测报告

复现：

```bash
go test ./test/integration/ -v -count=1
go test ./test/integration/ -run TestE2ELargeScaleSpeed -count=1 -timeout 30m -v
```

环境（本机实测）：Linux · Go 1.27 · 12th Gen Intel Core i5-1240P（16 逻辑核）。

### 准确率

| 类型 | Java | Python | Go | C | 门槛 / 说明 |
| --- | ---: | ---: | ---: | ---: | --- |
| Type-1 | 1.00 | 1.00 | 1.00 | 1.00 | ≥ 0.95 |
| Type-2 | 1.00 | 1.00 | 1.00 | 1.00 | ≥ 0.85 |
| Type-3 | 0.84 | 0.76 | 0.82 | — | ≥ 0.50 |
| Type-4 | 0.30 | 0.25 | 0.54 | — | 观测（非目标） |
| 无关对（vs Type-2 orig） | 0.00 | 0.00 | 0.19 | — | 均应 < 0.85 |

同批 Java 排序：`type1 (1.00) ≥ type2 (1.00) ≥ type3 (0.84) > unrelated (0.00)`。`omit_matches=false` 时 pairs.jsonl 含带文件地址的 tiles；五语言 smoke 通过。HTTP：`health → compare → results → jobs → upload → 回调` 全链路通过。

参数敏感（Type-3 Go）：

| `min_match` | sim | tiles |
| ---: | ---: | ---: |
| 4 | 0.92 | 3 |
| 8 | 0.82 | 2 |
| 12 | 0.65 | 1 |
| 20 | 0.65 | 1 |

`threshold=0.95` 时该对不再进入结果（被正确过滤）。

### 检测速度（大规模）

小样例对（几份提交）的墙钟几乎只剩进程启动，看不出 tokenize / 剪枝 / GST 的真实成本。下表为 **引擎进程内** `Engine.Run` 全流程（ANTLR tokenize → SourcererCC/LSH → 预筛 → 并行 GST），语料为合成 **多簇 Java Type-2**（同簇改名、跨簇改骨架），单文件约 **1.8～2.8 KB**，`MinMatch=12`、`Threshold=0.3`、`OmitMatches=true`、`MaxCandidatePairs` 封顶候选，预热后测一次墙钟。

| N（提交） | 簇数 | methods | workers | maxCand | avg bytes | 墙钟 | GST 候选 | ms/提交 |
| ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 100 | 10 | 8 | 8 | 20k | 1798 | **2.0 s** | 4950 | 20.0 |
| 200 | 20 | 8 | 8 | 20k | 1798 | **7.9 s** | 19900 | 39.5 |
| 500 | 25 | 8 | 8 | 20k | 1861 | **13.8 s** | 20000 | 27.7 |
| 1000 | 40 | 8 | 16 | 20k | 1876 | **13.9 s** | 20000 | 14.0 |
| 2000 | 50 | 8 | 16 | 20k | 1895 | **23.0 s** | 20000 | 11.5 |
| 500 | 25 | 12 | 16 | 20k | 2783 | **33.7 s** | 20000 | 67.5 |

读表要点：

- **N=100→2000**：在候选封顶 2 万时，千级提交可在约 **14～23 s** 跑完；加大 `workers` 后 ms/提交下降（1000/2000 用 16 worker）。
- **N=200** 候选未顶满（19900）时墙钟随 GST 对数上升更明显；之后受 `MaxCandidatePairs` 截断，GST 量近似恒定，增量主要来自 tokenize / 索引。
- **更大单文件**（methods=12，约 905 tokens）：同 N=500、2 万候选时墙钟约 **33.7 s**，GST 成为主导。

复现用例：[`test/integration/e2e_scale_bench_test.go`](test/integration/e2e_scale_bench_test.go)。生产可用 `workers` / `tokenize_workers` / `MaxCandidatePairs` 在召回与时延间折中。

## 语言扩展


```bash
./grammars/generate.sh all   # 或 java | python3 | golang | c | cpp14
```

1. 在 `generate.sh` 增加语法路径；生成到 `pkg/lang/<lang>/parser/`
2. 实现 `lang.Frontend`（映射只放在该语言包内）并 `Registry.Register`
3. 补充 `test/testdata` 样例

**C/C++ 限制**：语言包内跳过 `#` 预处理行，面向单文件 / 少依赖提交；不展开系统头。

## 引用

- Prechelt, Malpohl, Philippsen — *Finding Plagiarisms among a Set of Programs with JPlag* (JUCS 2002)
- Wise — *Running Karp-Rabin Matching and Greedy String Tiling* (1993)
- Sajnani et al. — *SourcererCC* (ICSE 2016)
- Karp & Rabin — 滚动哈希

## License

[Apache License 2.0](LICENSE) · 版权声明见 [NOTICE](NOTICE)
