package python

import (
	"github.com/jiangbyte/light-similarity/pkg/lang/structlex"
	"github.com/jiangbyte/light-similarity/pkg/tokenize"
)

// Frontend Python3 结构 tokenization。
type Frontend struct{}

func (Frontend) Language() string     { return "python" }
func (Frontend) Extensions() []string { return []string{".py"} }

func (Frontend) Tokenize(filename string, src []byte) ([]tokenize.Token, error) {
	_ = filename
	return structlex.Tokenize(src, structlex.Options{
		Keywords:     keywords,
		LineComment:  "#",
		BlockComment: [2]string{`"""`, `"""`}, // 简化：三引号当块注释/字符串由引号路径处理
		StringQuotes: []byte{'"', '\''},
	}), nil
}

var keywords = map[string]string{
	"False": "BOOL", "None": "NULL", "True": "BOOL", "and": "AND", "as": "AS",
	"assert": "ASSERT", "async": "ASYNC", "await": "AWAIT", "break": "BREAK",
	"class": "CLASS", "continue": "CONTINUE", "def": "DEF", "del": "DEL",
	"elif": "ELIF", "else": "ELSE", "except": "EXCEPT", "finally": "FINALLY",
	"for": "FOR", "from": "FROM", "global": "GLOBAL", "if": "IF", "import": "IMPORT",
	"in": "IN", "is": "IS", "lambda": "LAMBDA", "nonlocal": "NONLOCAL", "not": "NOT",
	"or": "OR", "pass": "PASS", "raise": "RAISE", "return": "RETURN", "try": "TRY",
	"while": "WHILE", "with": "WITH", "yield": "YIELD",
}
