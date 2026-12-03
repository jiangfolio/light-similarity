package c

import (
	"bytes"
	"fmt"

	"github.com/antlr4-go/antlr/v4"
	"github.com/jiangbyte/light-similarity/pkg/lang/antlrfront"
	"github.com/jiangbyte/light-similarity/pkg/lang/c/parser"
	"github.com/jiangbyte/light-similarity/pkg/tokenize"
)

// Frontend C：ANTLR + 语言包内弱化预处理（跳过 # 行），面向单文件提交。
type Frontend struct{}

func (Frontend) Language() string     { return "c" }
func (Frontend) Extensions() []string { return []string{".c", ".h"} }

func (Frontend) Tokenize(filename string, src []byte) ([]tokenize.Token, error) {
	_ = filename
	src = stripPreprocessor(src)
	input := antlr.NewInputStream(string(src))
	lex := parser.NewCLexer(input)
	errL := antlrfront.NewErrorListener()
	lex.RemoveErrorListeners()
	lex.AddErrorListener(errL)
	stream := antlr.NewCommonTokenStream(lex, antlr.TokenDefaultChannel)
	stream.Fill()
	p := parser.NewCParser(stream)
	p.RemoveErrorListeners()
	p.AddErrorListener(antlrfront.NewErrorListener())
	_ = p.CompilationUnit()
	toks := antlrfront.FromTokenStream(stream, mapToken)
	if len(toks) == 0 {
		msg := "no tokens"
		if len(errL.Errors) > 0 {
			msg = errL.Errors[0]
		}
		return nil, fmt.Errorf("c tokenize: %s", msg)
	}
	return toks, nil
}

func mapToken(tt int, text string) (tokenize.Kind, string, bool) {
	switch tt {
	case parser.CLexerIdentifier:
		return tokenize.KindIdent, "IDENT", true
	case parser.CLexerIntegerConstant, parser.CLexerFloatingConstant, parser.CLexerDigitSequence:
		return tokenize.KindLiteral, "NUM", true
	case parser.CLexerStringLiteral, parser.CLexerCharacterConstant:
		return tokenize.KindLiteral, "STR", true
	case parser.CLexerAssign:
		return tokenize.KindAssign, "ASSIGN", true
	case parser.CLexerDirective, parser.CLexerMultiLineMacro:
		return 0, "", false
	default:
		if text == "" {
			return 0, "", false
		}
		if (text[0] >= 'a' && text[0] <= 'z') || (text[0] >= 'A' && text[0] <= 'Z') || text[0] == '_' {
			return tokenize.KindKeyword, antlrfront.KeywordUpper(text), true
		}
		return tokenize.KindOperator, text, true
	}
}

// stripPreprocessor 去掉以 # 开头的预处理行（语言特定限制，不进引擎）。
func stripPreprocessor(src []byte) []byte {
	lines := bytes.Split(src, []byte{'\n'})
	var out [][]byte
	for _, line := range lines {
		trim := bytes.TrimLeft(line, " \t")
		if bytes.HasPrefix(trim, []byte{'#'}) {
			out = append(out, nil)
			continue
		}
		out = append(out, line)
	}
	return bytes.Join(out, []byte{'\n'})
}
