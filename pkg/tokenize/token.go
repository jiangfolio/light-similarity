package tokenize

// Kind 结构 token 类别（忽略标识符具体名字，保留控制结构与运算符语义）。
type Kind int

const (
	KindUnknown Kind = iota
	KindKeyword
	KindOperator
	KindLiteral
	KindIdent // 统一为 IDENT，不区分具体名字
	KindPunct
	KindCall
	KindAssign
	KindType
	KindDecl
)

// Token 统一结构 token：Kind+归一化值，并保留源码区间便于报告对齐。
type Token struct {
	Kind   Kind
	Value  string // 归一化后的结构符号，如 "IF"、"IDENT"、"NUM"、"+"
	Line   int
	Column int
	Start  int // 字节偏移（含）
	End    int // 字节偏移（不含）
}

// Fingerprint 将 token 流折叠为可比对的整数序列（GST 输入）。
func Fingerprint(tokens []Token) []uint32 {
	out := make([]uint32, len(tokens))
	for i, t := range tokens {
		out[i] = hashToken(t)
	}
	return out
}

func hashToken(t Token) uint32 {
	h := uint32(t.Kind) * 0x9e3779b1
	for i := 0; i < len(t.Value); i++ {
		h = h*31 + uint32(t.Value[i])
	}
	return h
}

// StringSeq 调试用：把 token 流打成可读串。
func StringSeq(tokens []Token) string {
	if len(tokens) == 0 {
		return ""
	}
	b := make([]byte, 0, len(tokens)*6)
	for i, t := range tokens {
		if i > 0 {
			b = append(b, ' ')
		}
		b = append(b, t.Value...)
	}
	return string(b)
}
