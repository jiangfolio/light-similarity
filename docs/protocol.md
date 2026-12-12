# light-similarity 执行协议（NATS JetStream）

> 破坏性变更：执行入口已从 HTTP/gRPC 迁移到 NATS JetStream。HTTP/gRPC 仅保留 health。

## 1. 拓扑

```
平台 ──TaskSubmit──▶ NATS subject: similarity.tasks.submit ──▶ 节点(worker)
                                                                   │ 跑 compare.Engine
                                                                   │ 落盘 OutputRoot/<run_id>/
平台 ◀─TaskResult── NATS subject: similarity.tasks.result ◀─────────┘
        ▲
        └─ 服务发现：etcd 前缀 /light-similarity/nodes（节点自注册）
```

## 2. 主题 / 流 / durable

| 配置项 | 默认值 | 说明 |
|---|---|---|
| `Nats.SubmitSubject` | `similarity.tasks.submit` | 平台 → 节点 |
| `Nats.ResultSubject` | `similarity.tasks.result` | 节点 → 平台 |
| `Nats.SubmitStream` | `SIMILARITY_TASKS_SUBMIT` | LimitsPolicy + FileStorage，MaxAge 24h |
| `Nats.ResultStream` | `SIMILARITY_TASKS_RESULT` | LimitsPolicy + FileStorage，MaxAge 7d |
| `Nats.Durable` | `light-similarity-workers` | 兼作 queue-group 名，多节点共享消费 |

多节点共享同一 subject/stream/durable → 每个任务恰好被一个节点消费。

## 3. 消息定义（protobuf，二进制编码）

```proto
message FileContent { string path = 1; string content = 2; }
message Submission  { string id = 1; repeated FileContent files = 2; }

message CompareRequest {
  string language = 1;
  repeated Submission submissions = 2;
  int32 min_match = 3;
  double threshold = 4;
  int32 top_k = 5;
  int32 workers = 6;
  int32 tokenize_workers = 7;
  int32 ngram_size = 8;
  int32 max_candidate_pairs = 9;
  int32 max_matches = 10;
  optional bool enable_lsh = 11;
  optional bool omit_matches = 12;
}

message CompareResult {
  string run_id = 1;
  int32 pair_count = 2;
  int32 parse_error_count = 3;
  double max_similarity = 4;
  string output_dir = 5;
  string pairs_file = 6;
  string manifest_file = 7;
  string parse_errors_file = 8;
}

message TaskSubmit { string task_id = 1; CompareRequest request = 2; }
message TaskResult { string task_id = 1; string state = 2; string error = 3; CompareResult result = 4; }
```

契约文件：`pb/similarity.proto`。

## 4. 投递语义（at-least-once）

| 情况 | 动作 |
|---|---|
| `TaskSubmit` protobuf 解码失败 | `Term`（永久丢弃）|
| 运行+落盘成功、结果已发布 | `Ack` |
| 运行失败（`<2` 提交、缺 id/files、配额超限、落盘失败、panic）| 发布 `TaskResult{state=failed,error}` 后 `Ack` |
| 结果发布失败 | `Nak`（重投，可能重复执行）|

- `state="done"` + `result`：引擎跑完且已落盘；`state="failed"` + `error`：终态失败，`result` 为空。
- 幂等：平台发布时带 `Nats-Msg-Id`（JetStream 去重），避免重投导致重复执行。
- 背压：`MaxAckPending = Nats.Concurrency`（`Concurrency=0` 时取 `compare.DefaultMaxConcurrent`，即 8）。

## 5. 结果文件布局

结果落在 `OutputRoot/<run_id>/`（`run_id == task_id`，由节点生成时 task_id 为 32 位十六进制）：

```
OutputRoot/<run_id>/
  manifest.json         # 运行元信息、参数快照、提交清单、pair_count/parse_error_count/max_similarity
  pairs.jsonl           # 相似对明细
  parse_errors.jsonl    # 仅在有解析错误时存在
```

`CompareResult` 中 `output_dir`/`pairs_file`/`manifest_file`/`parse_errors_file` 均为相对 `OutputRoot` 的路径。

## 6. 客户端示例（发布 / 订阅）

```go
nc, _ := nats.Connect("nats://127.0.0.1:4222")
js, _ := nc.JetStream()

// 1) 先订阅结果
sub, _ := nc.SubscribeSync("similarity.tasks.result")

// 2) 发布任务（两份内联提交）
submit := &pb.TaskSubmit{
    TaskId: "biz-task-1001",
    Request: &pb.CompareRequest{
        Submissions: []*pb.Submission{
            {Id: "a", Files: []*pb.FileContent{{Path: "a.py", Content: "def f():\n  return 1\n"}}},
            {Id: "b", Files: []*pb.FileContent{{Path: "b.py", Content: "def g():\n  return 1\n"}}},
        },
        Threshold: 0.3,
    },
}
data, _ := proto.Marshal(submit)
js.Publish("similarity.tasks.submit", data, nats.MsgId(submit.TaskId))

// 3) 收结果
msg, _ := sub.NextMsg(30 * time.Second)
var res pb.TaskResult
proto.Unmarshal(msg.Data, &res)
// res.State == "done"；明细见 res.Result.PairsFile
```

## 7. etcd 注册

- 前缀：`/light-similarity/nodes`（默认）
- key：`<Prefix>/<NodeID>`
- value（JSON）：`schema_version`、`node_id`、`kernel`、`http_addr`、`grpc_addr`、`capabilities`（已注册语言）、`in_flight`、`max_concurrent`、`healthy`、`started_at`
- lease TTL 默认 15s，周期刷新；节点退出时 revoke。

## 8. Health 契约

- HTTP：`GET /api/v1/health` → `{"status":"ok","languages":[...]}`
- gRPC：`similarity.Similarity/Health` → `HealthReply{status, languages}`

## 9. 版本

- 协议版本随 `pb/similarity.proto` 演进；`CompareRequest` 字段号保持稳定，只增不改。
