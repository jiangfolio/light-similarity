// Package antlrfront 定义 ANTLR 生成解析器与统一 Token 之间的扩展约定。
//
// 使用流程：
//  1. 运行 grammars/generate.sh <lang|all> 生成 parser 包；
//  2. 在语言包内实现 token 映射（MapFunc）或 StructureListener；
//  3. Frontend.Tokenize：Lex → Parse → FromTokenStream / Walk → []tokenize.Token。
//
// 语言特定逻辑只放在 pkg/lang/<lang>/，禁止在引擎核心硬编码语言分支。
package antlrfront
