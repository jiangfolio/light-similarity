package c

import (
	"github.com/jiangbyte/light-similarity/pkg/lang/structlex"
	"github.com/jiangbyte/light-similarity/pkg/tokenize"
)

// Frontend C 结构 tokenization。
// 限制：首版跳过 #include/#define 等预处理行，面向单文件/少依赖提交；不做完整预处理器。
type Frontend struct{}

func (Frontend) Language() string     { return "c" }
func (Frontend) Extensions() []string { return []string{".c", ".h"} }

func (Frontend) Tokenize(filename string, src []byte) ([]tokenize.Token, error) {
	_ = filename
	return structlex.Tokenize(src, structlex.Options{
		Keywords:       keywords,
		LineComment:    "//",
		BlockComment:   [2]string{"/*", "*/"},
		StringQuotes:   []byte{'"', '\''},
		SkipPreprocess: true,
	}), nil
}

var keywords = map[string]string{
	"auto": "AUTO", "break": "BREAK", "case": "CASE", "char": "TYPE", "const": "CONST",
	"continue": "CONTINUE", "default": "DEFAULT", "do": "DO", "double": "TYPE", "else": "ELSE",
	"enum": "ENUM", "extern": "EXTERN", "float": "TYPE", "for": "FOR", "goto": "GOTO",
	"if": "IF", "inline": "INLINE", "int": "TYPE", "long": "TYPE", "register": "REGISTER",
	"restrict": "RESTRICT", "return": "RETURN", "short": "TYPE", "signed": "SIGNED",
	"sizeof": "SIZEOF", "static": "STATIC", "struct": "STRUCT", "switch": "SWITCH",
	"typedef": "TYPEDEF", "union": "UNION", "unsigned": "UNSIGNED", "void": "VOID",
	"volatile": "VOLATILE", "while": "WHILE", "_Bool": "TYPE", "_Complex": "TYPE",
}
