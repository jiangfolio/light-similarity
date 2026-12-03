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
- **逐任务参数**：`min_match` / `threshold` / `top_k` / `workers` / `tokenize_workers` / `ngram_size` / `enable_lsh` / `omit_matches` 等可请求或 CLI 覆盖；yaml 为默认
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

配置文件：[`etc/similarity.yaml`](etc/similarity.yaml)。

```bash
# 健康检查
curl -s localhost:8890/api/v1/health

# 同步比对（Java 改名样例）
curl -s localhost:8890/api/v1/compare -H 'Content-Type: application/json' -d '{
  "language": "java",
  "min_match": 8,
  "threshold": 0.3,
  "submissions": [
    {"id": "a", "files": [{"path": "a.java", "content": "class A{int f(int n){int s=0;for(int i=1;i<=n;i++){if(i%2==0)s=s+i;else s=s+i*2;}return s;}}"}]},
    {"id": "b", "files": [{"path": "b.java", "content": "class B{int g(int m){int t=0;for(int j=1;j<=m;j++){if(j%2==0)t=t+j;else t=t+j*2;}return t;}}"}]}
  ]
}'

# CLI（参数可逐次覆盖）
./bin/light-similarity-cli compare a.java b.java --lang java --min-match 8 --omit-matches=false
./bin/light-similarity-cli batch --dir ./subs --lang java --workers 8 --enable-lsh=true
./bin/light-similarity-cli batch --archive ./subs.zip --lang java --threshold 0.4 --top-k 50
```

### 逐任务 Compare 参数

HTTP JSON / multipart upload / gRPC / CLI 均可覆盖下列字段；未传则用 `etc/similarity.yaml` 的 `Compare.*`。

| 请求字段 | 覆盖规则 | 说明 |
| --- | --- | --- |
| `language` | 非空 | 语言提示 / 扩展过滤 |
| `min_match` / `threshold` / `top_k` | `>0` | GST / 阈值 / TopK |
| `workers` | `>0` | GST 并发（配置项 `MaxConcurrent`） |
| `tokenize_workers` | `>0` | tokenize 并发；0 复用 workers/配置 |
| `ngram_size` / `max_candidate_pairs` / `max_matches` | `>0` | n-gram、候选截断、tiles 上限 |
| `enable_lsh` / `omit_matches` | 显式布尔 | 指针语义：缺省不覆盖；同步 compare 默认保留 matches |

仍仅 yaml：`MaxSourceBytes`、`MaxArchiveBytes`、`MaxSubmissions`、`SubmissionRoot`、`MaxInFlightJobs`、`TaskTTLSeconds` 等配额与安全项。

### 摄入约定

目录与压缩包共用同一布局规则（`pkg/ingest`）：

| 布局 | 行为 |
| --- | --- |
| 有顶层子目录 | 每个顶层目录 = 一份提交（目录名即 `id`） |
| 无顶层目录（扁平文件） | 每个源文件 = 一份提交 |

- 支持扩展名：`.java` / `.py` / `.go` / `.c|.h` / `.cpp|.cc|.cxx|.hpp|.hh`；可按 `language` 再过滤。
- 忽略 `__MACOSX`、`.DS_Store`、隐藏名；拒绝 Zip Slip（`..` / 绝对路径）。
- 体积上限见 `Compare.MaxSourceBytes` / `MaxArchiveBytes` / `MaxSubmissions` / `MaxFilesPerSubmission`。

```bash
# 压缩包上传 → 异步 job（大二进制请用 HTTP；本轮 gRPC 不提供 upload RPC）
curl -s localhost:8890/api/v1/jobs/upload \
  -F file=@subs.zip -F language=go -F min_match=8 -F threshold=0.3 -F workers=4

# JSON jobs：运维同步目录（需配置 Compare.SubmissionRoot）
curl -s localhost:8890/api/v1/jobs -H 'Content-Type: application/json' -d '{
  "language": "go",
  "source_dir": "contest-a/p100",
  "threshold": 0.3,
  "workers": 8,
  "omit_matches": true
}'
```

### 出站回调（异步 jobs）

任务进入 `done` / `failed` 且 yaml `Callbacks` 配置了有效目标时，向**全部**目标并行 `POST`（各目标独立密钥/重试）。签名算法与入站相同，密钥与 `Auth.AccessKeys` 分离。**请求不携带回调地址。**

推送体对齐 `GET /jobs/:id`：`job_id`、`status`、进度字段、`pairs`/`parse_errors`（done 时）、`error`（failed 时）。Header：`Idempotency-Key`、`X-Similarity-Job-Id`、`X-Access-Key`、`X-Timestamp`、`X-Nonce`、`X-Sign`。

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
| HTTP | POST | `/api/v1/compare` | Auth 开启时 | 同步比对 |
| HTTP | POST | `/api/v1/jobs` | Auth 开启时 | 异步提交（`submissions` 或 `source_dir`） |
| HTTP | POST | `/api/v1/jobs/upload` | Auth 开启时 | multipart 压缩包（`file` + 可选比对参数字段） |
| HTTP | GET | `/api/v1/jobs/:id` | Auth 开启时 | 查询任务（含进度） |
| gRPC | — | `similarity.Similarity/Health` | 否 | 同健康检查 |
| gRPC | — | `similarity.Similarity/Compare` | Auth 开启时 | 同步比对 |
| gRPC | — | `similarity.Similarity/Submit` | Auth 开启时 | 异步提交 |
| gRPC | — | `similarity.Similarity/GetJob` | Auth 开启时 | 查询任务 |

字段以 [`desc/similarity.api`](desc/similarity.api) / [`pb/similarity.proto`](pb/similarity.proto) 为准。响应：`pairs[]`（`a,b,similarity,matches[]`）；解析失败记入 `parse_errors[]`，不拖垮整批。

### 配置要点（`etc/similarity.yaml`）

| 段 | 说明 |
| --- | --- |
| `Http` / `Grpc` | 协议开关与端口 |
| `Compare.*` | 比对默认值与配额（见上表「逐任务参数」） |
| `Compare.SubmissionRoot` / `MaxArchiveBytes` / `MaxSubmissions` | `source_dir` 根、压缩包与提交规模上限 |
| `Compare.MaxInFlightJobs` / `TaskTTLSeconds` | 在途任务上限（超限业务码 429）、任务 TTL |
| `Auth` | 鉴权开关与 `AccessKeys`；亦可环境变量 `SIMILARITY_ACCESS_KEYS` |
| `Callbacks[]` | 出站目标：`Name`/`URL`/`AccessKeyId`/`SignSecret`/`TimeoutMs`/`MaxRetries`/`RetryBackoffMs`/`AllowPrivateIP`；URL 非空须配 `SignSecret` |

## 算法与论文

流水线：ANTLR 结构 token → n-gram / 部分倒排剪枝 → GST+KR → 相似度与匹配片段。

SourcererCC 风格前缀长度（对 bag 规模 `|b|`、阈值 θ）：

```math
\operatorname{prefix}(|b|, \theta) = |b| - \lceil \theta \cdot |b| \rceil + 1
```

Size filter（两侧指纹长度 `|A|`、`|B|`）：

```math
\min(|A|, |B|) \ge \lceil \theta \cdot \max(|A|, |B|) \rceil
```

相似度（Dice；`covA` / `covB` 为 GST 覆盖的 token 数）：

```math
\operatorname{sim}(A, B) = \frac{\mathrm{cov}A + \mathrm{cov}B}{|A| + |B|}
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

同批 Java 排序：`type1 (1.00) ≥ type2 (1.00) ≥ type3 (0.84) > unrelated (0.00)`。`omit_matches=false` 可返回 tiles；五语言（含 C++ 内联样例）smoke 均通过。HTTP：`health → compare → jobs → upload → 回调` 全链路通过。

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
