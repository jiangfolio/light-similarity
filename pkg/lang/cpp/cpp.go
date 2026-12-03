package cpp

import (
	"github.com/jiangbyte/light-similarity/pkg/lang/structlex"
	"github.com/jiangbyte/light-similarity/pkg/tokenize"
)

// Frontend C++ 结构 tokenization（同 C：跳过预处理行，单文件路径）。
type Frontend struct{}

func (Frontend) Language() string     { return "cpp" }
func (Frontend) Extensions() []string { return []string{".cpp", ".cc", ".cxx", ".hpp", ".hh"} }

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
	"alignas": "ALIGNAS", "alignof": "ALIGNOF", "and": "AND", "and_eq": "AND_EQ",
	"asm": "ASM", "auto": "AUTO", "bitand": "BITAND", "bitor": "BITOR", "bool": "TYPE",
	"break": "BREAK", "case": "CASE", "catch": "CATCH", "char": "TYPE", "char16_t": "TYPE",
	"char32_t": "TYPE", "class": "CLASS", "compl": "COMPL", "const": "CONST",
	"constexpr": "CONSTEXPR", "const_cast": "CONST_CAST", "continue": "CONTINUE",
	"decltype": "DECLTYPE", "default": "DEFAULT", "delete": "DELETE", "do": "DO",
	"double": "TYPE", "dynamic_cast": "DYNAMIC_CAST", "else": "ELSE", "enum": "ENUM",
	"explicit": "EXPLICIT", "export": "EXPORT", "extern": "EXTERN", "false": "BOOL",
	"float": "TYPE", "for": "FOR", "friend": "FRIEND", "goto": "GOTO", "if": "IF",
	"inline": "INLINE", "int": "TYPE", "long": "TYPE", "mutable": "MUTABLE",
	"namespace": "NAMESPACE", "new": "NEW", "noexcept": "NOEXCEPT", "not": "NOT",
	"not_eq": "NOT_EQ", "nullptr": "NULL", "operator": "OPERATOR", "or": "OR",
	"or_eq": "OR_EQ", "private": "PRIVATE", "protected": "PROTECTED", "public": "PUBLIC",
	"register": "REGISTER", "reinterpret_cast": "REINTERPRET_CAST", "return": "RETURN",
	"short": "TYPE", "signed": "SIGNED", "sizeof": "SIZEOF", "static": "STATIC",
	"static_assert": "STATIC_ASSERT", "static_cast": "STATIC_CAST", "struct": "STRUCT",
	"switch": "SWITCH", "template": "TEMPLATE", "this": "THIS", "thread_local": "THREAD_LOCAL",
	"throw": "THROW", "true": "BOOL", "try": "TRY", "typedef": "TYPEDEF", "typeid": "TYPEID",
	"typename": "TYPENAME", "union": "UNION", "unsigned": "UNSIGNED", "using": "USING",
	"virtual": "VIRTUAL", "void": "VOID", "volatile": "VOLATILE", "wchar_t": "TYPE",
	"while": "WHILE", "xor": "XOR", "xor_eq": "XOR_EQ",
}
