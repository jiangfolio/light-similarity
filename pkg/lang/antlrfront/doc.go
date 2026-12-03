// Package antlrfront 定义 ANTLR 生成解析器与统一 Token 之间的扩展约定。
//
// 使用流程：
//  1. 运行 grammars/generate.sh <lang> 生成 parser 包；
//  2. 实现 StructureListener，在 Enter*/Exit* 中 emit 结构 token（忽略标识符名）；
//  3. 在对应 Frontend.Tokenize 中：Lex → Parse → Walk(listener) → []tokenize.Token。
//
// 依赖：github.com/antlr4-go/antlr/v4
// 首版内置前端默认走 structlex / go/ast，本包仅作扩展点说明与辅助类型。
package antlrfront

import "github.com/jiangbyte/light-similarity/pkg/tokenize"

// Emitter 供 StructureListener 收集结构 token。
type Emitter struct {
	Tokens []tokenize.Token
}

// Emit 追加一个结构 token。
func (e *Emitter) Emit(t tokenize.Token) {
	e.Tokens = append(e.Tokens, t)
}
