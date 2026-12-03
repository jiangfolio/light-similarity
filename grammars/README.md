# ANTLR 语法与生成

所有内置语言统一走 **ANTLR4 Go target**。生成脚本会：

1. 从 [antlr/grammars-v4](https://github.com/antlr/grammars-v4) 拉取 `.g4`  
2. 应用官方 `Go/transformGrammar.py`（`this.` → `p.`/`l.`）  
3. 下载 Go base 类并 `antlr -Dlanguage=Go` 生成到 `pkg/lang/<lang>/parser/`

```bash
./grammars/generate.sh all
# 或：java | python3 | golang | c | cpp14
```

依赖：JDK 11+、本目录 `tools/antlr-4.13.2-complete.jar`（脚本自动下载）、`github.com/antlr4-go/antlr/v4`。

## 扩语言

1. 在 `generate.sh` 增加语法路径与输出目录  
2. `pkg/lang/<lang>` 实现 `Frontend`：Parse + `antlrfront.FromTokenStream` 映射  
3. `MustRegisterDefaults` 注册 + 测试样例  

结构映射（IDENT/NUM/关键字等）**只写在语言包内**，不要改引擎核心。
