# ANTLR 语法与生成

本目录用于从 [antlr/grammars-v4](https://github.com/antlr/grammars-v4) 拉取官方语法，并用 ANTLR4 Go target 生成解析器，再在 `pkg/lang/<lang>` 中用 `StructureListener` 映射为统一 `tokenize.Token`。

## 首版策略

- **运行时前端**（`pkg/lang/{java,python,c,cpp}`）默认使用 `structlex` 结构词法：忽略空白/注释/标识符名，保留关键字与运算符——与 JPlag 结构 token 目标一致，便于无 Java 工具链时仍可构建与测试。
- **Go** 使用标准库 `go/ast`（比通用 ANTLR Go 语法更稳）。
- **本目录**提供 `generate.sh`：需要完整 parse-tree 前端时，生成 ANTLR 代码并替换/增强对应 `Frontend.Tokenize`。

## 推荐语法路径（grammars-v4）

| 语言 | 路径 |
| --- | --- |
| Java | `java/java` |
| Python3 | `python/python3` |
| Go | `golang`（可选；默认仍用 go/ast） |
| C | `c` |
| C++ | `cpp/CPP14` |

## 生成

```bash
# 需本机 Java 11+；脚本会下载 antlr-4.13.2-complete.jar
./grammars/generate.sh java
```

生成物建议放在 `pkg/lang/<lang>/parser/`（gitignore 大文件时可改为按需生成）。

## 扩展语言

1. 新增 `pkg/lang/xxx` 实现 `lang.Frontend`。
2. 在 `MustRegisterDefaults`（或调用方）`Register`。
3. 可选：在本目录增加对应 `.g4` 拉取与 `StructureListener`。
4. 在 `test/testdata` 增加改名/重排样例对。

## C/C++ 限制

首版面向**单文件/少依赖**提交：`structlex` 与 ANTLR 路径均**跳过或弱化预处理**（`#include` 系统头不展开）。完整预处理可作为后续增强。
