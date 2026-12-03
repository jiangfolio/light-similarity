package structlex

import (
	"unicode"
	"unicode/utf8"

	"github.com/jiangbyte/light-similarity/pkg/tokenize"
)

// Options 结构词法选项。
type Options struct {
	Keywords      map[string]string // 源关键字 → 归一化结构符号（大写）
	LineComment   string            // 如 "//" 或 "#"
	BlockComment  [2]string         // 如 {"/*","*/"}
	StringQuotes  []byte            // 如 '"', '\''
	SkipPreprocess bool             // C/C++：跳过 # 行（弱化预处理）
}

// Tokenize 结构词法分析：忽略空白/注释；标识符→IDENT；数字→NUM；字符串→STR；关键字映射为结构 token。
// 这是 JPlag 式结构 tokenization 的可移植实现，各语言前端注入关键字表即可；完整 ANTLR 解析见 grammars/。
func Tokenize(src []byte, opt Options) []tokenize.Token {
	var out []tokenize.Token
	i := 0
	line, col := 1, 1
	bol := true // 行首（仅空白之后仍视为预处理可出现位置）
	for i < len(src) {
		// 1. 空白
		if src[i] == '\n' {
			i++
			line++
			col = 1
			bol = true
			continue
		}
		if src[i] == '\r' || src[i] == ' ' || src[i] == '\t' {
			i++
			col++
			continue
		}
		// 2. 预处理行（C/C++ 首版：整行跳过，避免系统头依赖）
		if opt.SkipPreprocess && bol && src[i] == '#' {
			for i < len(src) && src[i] != '\n' {
				i++
			}
			continue
		}
		bol = false
		// 3. 行注释
		if opt.LineComment != "" && hasPrefix(src, i, opt.LineComment) {
			for i < len(src) && src[i] != '\n' {
				i++
			}
			continue
		}
		// 4. 块注释
		if opt.BlockComment[0] != "" && hasPrefix(src, i, opt.BlockComment[0]) {
			i += len(opt.BlockComment[0])
			for i < len(src) && !hasPrefix(src, i, opt.BlockComment[1]) {
				if src[i] == '\n' {
					line++
					col = 1
				} else {
					col++
				}
				i++
			}
			if i < len(src) {
				i += len(opt.BlockComment[1])
			}
			continue
		}
		start, startLine, startCol := i, line, col
		// 5. 字符串字面量 → STR
		if isQuote(opt.StringQuotes, src[i]) {
			q := src[i]
			i++
			col++
			for i < len(src) {
				if src[i] == '\\' && i+1 < len(src) {
					i += 2
					col += 2
					continue
				}
				if src[i] == q {
					i++
					col++
					break
				}
				if src[i] == '\n' {
					line++
					col = 1
				} else {
					col++
				}
				i++
			}
			out = append(out, tokenize.Token{Kind: tokenize.KindLiteral, Value: "STR", Line: startLine, Column: startCol, Start: start, End: i})
			continue
		}
		// 6. 数字 → NUM
		if unicode.IsDigit(rune(src[i])) {
			for i < len(src) && (unicode.IsDigit(rune(src[i])) || src[i] == '.' || src[i] == 'x' || src[i] == 'X' || isHex(src[i])) {
				i++
				col++
			}
			out = append(out, tokenize.Token{Kind: tokenize.KindLiteral, Value: "NUM", Line: startLine, Column: startCol, Start: start, End: i})
			continue
		}
		// 7. 标识符 / 关键字
		r, w := utf8.DecodeRune(src[i:])
		if unicode.IsLetter(r) || r == '_' {
			for i < len(src) {
				r2, w2 := utf8.DecodeRune(src[i:])
				if unicode.IsLetter(r2) || unicode.IsDigit(r2) || r2 == '_' {
					i += w2
					col += w2
					continue
				}
				break
			}
			word := string(src[start:i])
			if mapped, ok := opt.Keywords[word]; ok {
				out = append(out, tokenize.Token{Kind: tokenize.KindKeyword, Value: mapped, Line: startLine, Column: startCol, Start: start, End: i})
			} else {
				out = append(out, tokenize.Token{Kind: tokenize.KindIdent, Value: "IDENT", Line: startLine, Column: startCol, Start: start, End: i})
			}
			_ = w
			continue
		}
		// 8. 多字符运算符优先
		if op, n := matchOp(src, i); n > 0 {
			out = append(out, tokenize.Token{Kind: tokenize.KindOperator, Value: op, Line: startLine, Column: startCol, Start: start, End: start + n})
			i += n
			col += n
			continue
		}
		// 9. 单字符标点/运算符
		ch := string(src[i])
		kind := tokenize.KindPunct
		if isOpChar(src[i]) {
			kind = tokenize.KindOperator
		}
		out = append(out, tokenize.Token{Kind: kind, Value: ch, Line: startLine, Column: startCol, Start: start, End: start + 1})
		i++
		col++
	}
	return out
}

func hasPrefix(src []byte, i int, p string) bool {
	if i+len(p) > len(src) {
		return false
	}
	return string(src[i:i+len(p)]) == p
}

func isQuote(qs []byte, c byte) bool {
	for _, q := range qs {
		if q == c {
			return true
		}
	}
	return false
}

func isHex(c byte) bool {
	return (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

func isOpChar(c byte) bool {
	switch c {
	case '+', '-', '*', '/', '%', '=', '<', '>', '!', '&', '|', '^', '~', '?':
		return true
	}
	return false
}

var multiOps = []string{
	">>=", "<<=", "===", "!==", ">>>",
	"==", "!=", "<=", ">=", "&&", "||", "++", "--",
	"<<", ">>", "+=", "-=", "*=", "/=", "%=", "&=", "|=", "^=", "->", "::", "=>",
}

func matchOp(src []byte, i int) (string, int) {
	for _, op := range multiOps {
		if hasPrefix(src, i, op) {
			return op, len(op)
		}
	}
	return "", 0
}
