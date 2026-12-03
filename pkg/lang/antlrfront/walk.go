package antlrfront

import (
	"strings"

	"github.com/antlr4-go/antlr/v4"
	"github.com/jiangbyte/light-similarity/pkg/tokenize"
)

// MapFunc 语言包提供：将词法 token 类型/文本映射为结构 Value；返回 ok=false 表示丢弃（空白等）。
type MapFunc func(tokenType int, text string) (kind tokenize.Kind, value string, ok bool)

// FromTokenStream 遍历默认信道 token，经语言 MapFunc 产出统一结构 token 流。
// 解析失败由调用方先检查 ErrorListener；此处只做结构折叠。
func FromTokenStream(stream *antlr.CommonTokenStream, mapFn MapFunc) []tokenize.Token {
	if stream == nil || mapFn == nil {
		return nil
	}
	all := stream.GetAllTokens()
	out := make([]tokenize.Token, 0, len(all)/2)
	em := &Emitter{}
	for _, t := range all {
		if t == nil || t.GetTokenType() < 0 {
			continue // EOF
		}
		if t.GetChannel() != antlr.TokenDefaultChannel {
			continue
		}
		kind, value, ok := mapFn(t.GetTokenType(), t.GetText())
		if !ok || value == "" {
			continue
		}
		em.Emit(kind, value, t)
	}
	out = em.Tokens
	return out
}

// KeywordUpper 把关键字文本规范为大写结构符。
func KeywordUpper(text string) string {
	return strings.ToUpper(text)
}
