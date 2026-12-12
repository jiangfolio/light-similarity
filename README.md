<div align="center">

# light-similarity

**基于 go-zero 的代码相似度检测**

结构 token · GST + Karp–Rabin · 大批量剪枝 · NATS 执行入口 + CLI

[![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![go-zero](https://img.shields.io/badge/go--zero-1.9.2-blue)](https://go-zero.dev/)
[![NATS](https://img.shields.io/badge/NATS-JetStream-27aae1?logo=nats&logoColor=white)](https://nats.io/)
[![etcd](https://img.shields.io/badge/etcd-registry-419eda)](https://etcd.io/)
[![ANTLR](https://img.shields.io/badge/ANTLR-4-red)](https://www.antlr.org/)
[![License](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](./LICENSE)

</div>

---

## 特性

- **结构 token**：统一 ANTLR Go target；忽略标识符名，保留控制结构 / 运算符 / 字面量类别
- **精比**：Greedy String Tiling + Karp–Rabin（`MinMatch` 可配，默认 12）
- **大批量剪枝**：SourcererCC 风格部分倒排（θ 前缀 / size / 上界）；可选 MinHash + LSH
- **NATS 执行入口**：JetStream pub/sub；`TaskSubmit` → `similarity.tasks.submit`，`TaskResult` ← `similarity.tasks.result`（protobuf 二进制，at-least-once）
- **服务发现**：etcd 自注册（前缀 `/light-similarity/nodes`），供平台发现与负载快照
- **离线 CLI**：本地 `compare` / `batch`（进程内直连引擎，不依赖 NATS/etcd）
- **两级并发**：提交级 Tokenize 池 + GST worker 池；候选对可按 Shared 截断 `MaxCandidatePairs`
- **多语言可扩展**：内置 Java / Python / Go / C / C++；新语言 = 生成 parser + `Frontend` + 注册
- **逐任务参数**：`min_match` / `threshold` / `top_k` / `workers` / `tokenize_workers` / `ngram_size` / `enable_lsh` / `omit_matches` 等；未传用代码默认
- **可观测**：Prometheus；HTTP/gRPC 仅暴露 health

> 破坏性变更：执行入口已从 HTTP/gRPC 迁移到 NATS；HMAC 鉴权与出站回调已移除。详见 [`docs/protocol.md`](docs/protocol.md)。

## 技术选型

- 运行时：Go 1.27 · [go-zero](https://github.com/zeromicro/go-zero)（health 服务骨架）
- 队列 / 注册：[NATS JetStream](https://nats.io) · [etcd](https://etcd.io)
- 解析：[antlr4-go](https://github.com/antlr4-go/antlr) · [grammars-v4](https://github.com/antlr/grammars-v4)
- 算法：JPlag 结构 token 思路 · Wise GST+KR · SourcererCC 候选过滤
- 契约：`pb/similarity.proto`（执行契约 + health）

```text
.
├── common/           统一错误码与 HTTP 包络（health 使用）
├── desc/             HTTP API 文档（仅 health）
├── pb/               protobuf 执行契约（TaskSubmit/TaskResult/CompareRequest/CompareResult）
├── etc/              运行配置（similarity.yaml）
├── docs/             protocol.md（NATS 执行协议）
├── cmd/              CLI（compare / batch）
├── internal/
│   ├── config/       配置结构与校验
│   ├── queue/        NATS JetStream worker（订阅/ack/nak/term）
│   ├── registry/     etcd 节点注册
│   ├── netutil/      广告地址推导
│   ├── svc/          依赖装配 + 执行器（RunCompare）
│   ├── logic/        pb↔引擎转换
│   ├── server/       gRPC（仅 Health）
│   └── handler/      HTTP（仅 health）
├── pkg/
│   ├── tokenize/     统一 Token 模型
│   ├── lang/         Frontend 注册与各语言 ANTLR 前端
│   ├── index/        n-gram / 部分倒排 / LSH
│   ├── compare/      GST+KR、批量编排、引擎
│   ├── ingest/       目录 / zip / tar.gz 统一摄入（CLI 使用）
│   └── resultfile/   结果落盘（manifest/pairs/parse_errors）+ TTL GC
├── grammars/         .g4 拉取与 generate.sh
└── test/
    ├── testdata/     Type-1～4 样例对
    ├── integration/  克隆类型矩阵与准确率
    └── e2e/          NATS/etcd 端到端（拉起真实服务）
```

## 环境要求

| 项 | 说明 |
| --- | --- |
| Go | 1.27+（编译本项目） |
| JDK | 11+（仅重新生成 ANTLR 解析器时需要） |
| NATS | 运行服务端需 JetStream（`nats-server -js`） |
| etcd | 运行服务端需 etcd（服务发现注册） |
| 网络 | `./grammars/generate.sh` 需访问 grammars-v4 / antlr.org |

## 快速开始

```bash
make tidy
make build
make build-cli
make run
# 等价：./bin/light-similarity -f etc/similarity.yaml
```

启动前需 NATS（JetStream）与 etcd 可用，并在 [`etc/similarity.yaml`](etc/similarity.yaml) 配置 `Nats.Url` 与 `EtcdRegistry.Endpoints`。

| 服务 | 默认地址 |
| --- | --- |
| HTTP（health） | `http://127.0.0.1:8890` |
| gRPC（health） | `127.0.0.1:8891` |
| Prometheus（HTTP） | `http://127.0.0.1:9093/metrics` |
| Prometheus（gRPC） | `http://127.0.0.1:9094/metrics` |
| NATS 提交主题 | `similarity.tasks.submit` |
| NATS 结果主题 | `similarity.tasks.result` |

冒烟：

```bash
curl -s localhost:8890/api/v1/health
# => {"code":0,"message":"OK","data":{"status":"ok","languages":["java","python","go","c","cpp"]}}
```

## 执行协议（NATS）

执行入口为 NATS JetStream pub/sub，完整契约见 [`docs/protocol.md`](docs/protocol.md)。

```proto
message TaskSubmit { string task_id = 1; CompareRequest request = 2; }
message TaskResult { string task_id = 1; string state = 2; string error = 3; CompareResult result = 4; }
```

- 提交：发布 `TaskSubmit`（protobuf）到 `similarity.tasks.submit`；`task_id` 可空（节点生成并在结果回传），建议带 `Nats-Msg-Id` 做 JetStream 去重
- 结果：订阅 `similarity.tasks.result`，按 `task_id` 匹配；`state` 为 `done`/`failed`
- `CompareRequest` 输入二选一：内联 `submissions[]`（`id` + `files[]`，文件正文 `content` 直接内联），或 `source_dir`（相对 `Compare.SubmissionRoot`，源码预放到 NFS 共享目录，适合大语料）
- 结果明细落盘，`CompareResult` 只回摘要（`output_dir` / `pairs_file` / `manifest_file` 等相对 `OutputRoot`）

客户端示例见 [`docs/protocol.md`](docs/protocol.md) §6。

### 逐任务 Compare 参数

NATS `CompareRequest` 与 CLI 均可覆盖；未传则用 `pkg/compare` 代码默认（如 `MinMatch=12`、`Threshold=0.3`）。

| 字段 | 覆盖规则 | 说明 |
| --- | --- | --- |
| `language` | 非空 | 语言提示 / 扩展过滤 |
| `min_match` / `threshold` / `top_k` | `>0` | GST / 阈值 / TopK |
| `workers` | `>0` | GST 并发（默认 `MaxConcurrent=8`） |
| `tokenize_workers` | `>0` | tokenize 并发；0 复用 workers |
| `ngram_size` / `max_candidate_pairs` / `max_matches` | `>0` | n-gram、候选截断、tiles 上限 |
| `enable_lsh` / `omit_matches` | 显式布尔 | 指针语义：缺省不覆盖；批量（NATS）默认省略 matches |

仍仅 yaml：`Compare.MaxSourceBytes` / `MaxArchiveBytes` / `MaxSubmissions` / `MaxFilesPerSubmission` / `OutputRoot` / `TaskTTLSeconds` 等。

### CLI

```bash
# 两文件精比：stdout 打印摘要；明细在 --output-dir/<run_id>/
./bin/light-similarity-cli compare a.java b.java --lang java --omit-matches=false

# 目录或压缩包（布局同上）；--dir 与 --archive 互斥
./bin/light-similarity-cli batch --dir ./subs --lang java --workers 8 --output-dir ./similarity-out
./bin/light-similarity-cli batch --archive ./subs.zip --lang java --threshold 0.4 --top-k 50
```

目录 / 压缩包布局（`pkg/ingest`）：顶层一目录 = 一份提交（多文件），提交 `id` = 顶层目录名；扁平时每个源文件 = 一份提交。扩展名 `.java` / `.py` / `.go` / `.c|.h` / `.cpp|.cc|.cxx|.hpp|.hh`。

### 结果外置

一律落盘；协议只回摘要，**不内联** `pairs[]`。

目录：`{OutputRoot}/{run_id}/`（`run_id == task_id`）

| 文件 | 内容 |
| --- | --- |
| `manifest.json` | 参数快照；每份提交的文件列表（`path` / `bytes` / **`content` 源码正文**） |
| `pairs.jsonl` | 一行一对：`a`/`b` + **必填** `a_files`/`b_files` + `similarity` + `matches` |
| `parse_errors.jsonl` | 解析失败（有错才写） |

**前端展示建议**（业务系统解析）：

1. 拉 `manifest`：按提交 id 取文件 `content`，渲染完整源码
2. 拉 `pairs`：列表展示谁和谁、`similarity`
3. 点开一对：用 `matches[]` 的 `a_file`/`b_file` + 源码行号在两侧高亮「哪里相似」

## 配置要点（`etc/similarity.yaml`）

| 段 | 说明 |
| --- | --- |
| `Http` / `Grpc` | 仅 health 的协议开关与端口 |
| `Compare.*` | 服务端配额（`MaxSourceBytes` / `MaxSubmissions` / `MaxFilesPerSubmission` / `OutputRoot` / `TaskTTLSeconds`） |
| `EtcdRegistry` | `Endpoints` / `Prefix`（默认 `/light-similarity/nodes`）/ `NodeID` / `AdvertiseHTTP|GRPC` / `LeaseTTLSeconds` |
| `Nats` | `Url` / `SubmitStream` / `ResultStream` / `SubmitSubject` / `ResultSubject` / `Durable` / `Concurrency` / `AckWaitSeconds` / `MaxDeliver` |

> etcd 与 NATS 为必须接入项，启动时校验；`Nats.Concurrency` 为 0 时取 `compare.DefaultMaxConcurrent`（8）作为 `MaxAckPending`。

### NFS 共享（多节点）

`TaskResult` 只回结果**摘要**（`output_dir` / `pairs_file` / `manifest_file` 等相对路径），明细文件在节点 `Compare.OutputRoot` 下。多节点部署时把 `OutputRoot` 指向 **NFS 挂载点**，即可跨节点共享结果明细；大语料输入同理，把 `SubmissionRoot` 指向 NFS、消息只传相对 `source_dir`：

```yaml
Compare:
  SubmissionRoot: /mnt/similarity-nfs/submissions   # NFS 共享（大语料输入，消息传相对 source_dir）
  OutputRoot: /mnt/similarity-nfs/outputs           # NFS 共享（结果明细）
```

```bash
docker run --rm \
  -v /mnt/similarity-nfs:/mnt/similarity-nfs \
  -p 8890:8890 -p 8891:8891 \
  light-similarity:latest
```

单节点无需 NFS：`OutputRoot` 用本地路径（默认 `outputs`）。NFS 由平台/运维挂载，应用只写挂载路径，不负责搭建 NFS。

## Docker

镜像仓库：`registry.cn-beijing.aliyuncs.com/jiangbytecr/light-similarity`。

拉取（指定版本，或 `latest`）：

```bash
docker pull registry.cn-beijing.aliyuncs.com/jiangbytecr/light-similarity:v0.3.0
docker pull registry.cn-beijing.aliyuncs.com/jiangbytecr/light-similarity:latest
```

运行（挂载自己的配置 + NFS；NATS/etcd 为外部依赖）：

```bash
docker run --rm \
  -v /path/to/similarity.yaml:/etc/light-similarity/similarity.yaml:ro \
  -v /mnt/similarity-nfs:/mnt/similarity-nfs \
  -p 8890:8890 -p 8891:8891 \
  registry.cn-beijing.aliyuncs.com/jiangbytecr/light-similarity:v0.3.0

curl -s localhost:8890/api/v1/health
```

| 端口 | 用途 |
| --- | --- |
| `8890` | HTTP health |
| `8891` | gRPC health |

配置里填好 `Nats.Url`、`EtcdRegistry.Endpoints`，以及多节点场景的 `SubmissionRoot`/`OutputRoot`（指向 NFS 挂载点）。镜像内置默认配置在 `/etc/light-similarity/similarity.yaml`，通常用 `-v` 挂载自己的配置覆盖。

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

样例：`test/testdata/clones/` · 矩阵 / 准确率：`test/integration/clone_types_test.go`、`e2e_accuracy_test.go`；NATS 端到端：`test/e2e/task_test.go`。

## 评测报告

复现：

```bash
go test ./test/integration/ -v -count=1
go test ./test/integration/ -run TestE2ELargeScaleSpeed -count=1 -timeout 30m -v
go test ./test/e2e/ -v -count=1            # NATS/etcd 端到端（自动拉起服务）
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

同批 Java 排序：`type1 (1.00) ≥ type2 (1.00) ≥ type3 (0.84) > unrelated (0.00)`。`omit_matches=false` 时 pairs.jsonl 含带文件地址的 tiles；五语言 smoke 通过。NATS 端到端：`submit → 引擎 → result`（done/failed/bad-message）与 etcd 注册全链路通过。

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
