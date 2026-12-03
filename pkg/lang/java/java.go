package java

import (
	"github.com/jiangbyte/light-similarity/pkg/lang/structlex"
	"github.com/jiangbyte/light-similarity/pkg/tokenize"
)

// Frontend Java 结构 tokenization（关键字表 + structlex；ANTLR Java 语法见 grammars/）。
type Frontend struct{}

func (Frontend) Language() string      { return "java" }
func (Frontend) Extensions() []string  { return []string{".java"} }

func (Frontend) Tokenize(filename string, src []byte) ([]tokenize.Token, error) {
	_ = filename
	return structlex.Tokenize(src, structlex.Options{
		Keywords:     keywords,
		LineComment:  "//",
		BlockComment: [2]string{"/*", "*/"},
		StringQuotes: []byte{'"', '\''},
	}), nil
}

var keywords = map[string]string{
	"abstract": "ABSTRACT", "assert": "ASSERT", "boolean": "TYPE", "break": "BREAK",
	"byte": "TYPE", "case": "CASE", "catch": "CATCH", "char": "TYPE", "class": "CLASS",
	"const": "CONST", "continue": "CONTINUE", "default": "DEFAULT", "do": "DO",
	"double": "TYPE", "else": "ELSE", "enum": "ENUM", "extends": "EXTENDS",
	"final": "FINAL", "finally": "FINALLY", "float": "TYPE", "for": "FOR",
	"if": "IF", "implements": "IMPLEMENTS", "import": "IMPORT", "instanceof": "INSTANCEOF",
	"int": "TYPE", "interface": "INTERFACE", "long": "TYPE", "native": "NATIVE",
	"new": "NEW", "package": "PACKAGE", "private": "PRIVATE", "protected": "PROTECTED",
	"public": "PUBLIC", "return": "RETURN", "short": "TYPE", "static": "STATIC",
	"strictfp": "STRICTFP", "super": "SUPER", "switch": "SWITCH", "synchronized": "SYNC",
	"this": "THIS", "throw": "THROW", "throws": "THROWS", "transient": "TRANSIENT",
	"try": "TRY", "void": "VOID", "volatile": "VOLATILE", "while": "WHILE",
	"true": "BOOL", "false": "BOOL", "null": "NULL",
}
