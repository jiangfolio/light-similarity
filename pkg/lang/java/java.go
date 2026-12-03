package java

import (
	"fmt"

	"github.com/antlr4-go/antlr/v4"
	"github.com/jiangbyte/light-similarity/pkg/lang/antlrfront"
	"github.com/jiangbyte/light-similarity/pkg/lang/java/parser"
	"github.com/jiangbyte/light-similarity/pkg/tokenize"
)

// Frontend Java：ANTLR JavaLexer/Parser + 结构 token 映射（语言包内）。
type Frontend struct{}

func (Frontend) Language() string     { return "java" }
func (Frontend) Extensions() []string { return []string{".java"} }

func (Frontend) Tokenize(filename string, src []byte) ([]tokenize.Token, error) {
	_ = filename
	// 1. 词法 + 语法（校验结构，错误不拖垮调用方）
	input := antlr.NewInputStream(string(src))
	lex := parser.NewJavaLexer(input)
	errL := antlrfront.NewErrorListener()
	lex.RemoveErrorListeners()
	lex.AddErrorListener(errL)
	stream := antlr.NewCommonTokenStream(lex, antlr.TokenDefaultChannel)
	stream.Fill()
	p := parser.NewJavaParser(stream)
	p.RemoveErrorListeners()
	p.AddErrorListener(antlrfront.NewErrorListener())
	_ = p.Compilationunit()
	// 2. 结构 token 以词法流为准；无 token 才失败
	toks := antlrfront.FromTokenStream(stream, mapToken)
	if len(toks) == 0 {
		msg := "no tokens"
		if len(errL.Errors) > 0 {
			msg = errL.Errors[0]
		}
		return nil, fmt.Errorf("java tokenize: %s", msg)
	}
	return toks, nil
}

func mapToken(tt int, text string) (tokenize.Kind, string, bool) {
	switch tt {
	case parser.JavaLexerWS, parser.JavaLexerCOMMENT, parser.JavaLexerLINE_COMMENT:
		return 0, "", false
	case parser.JavaLexerIDENTIFIER:
		return tokenize.KindIdent, "IDENT", true
	case parser.JavaLexerDECIMAL_LITERAL, parser.JavaLexerHEX_LITERAL, parser.JavaLexerOCT_LITERAL,
		parser.JavaLexerBINARY_LITERAL, parser.JavaLexerFLOAT_LITERAL, parser.JavaLexerHEX_FLOAT_LITERAL:
		return tokenize.KindLiteral, "NUM", true
	case parser.JavaLexerSTRING_LITERAL, parser.JavaLexerCHAR_LITERAL, parser.JavaLexerTEXT_BLOCK:
		return tokenize.KindLiteral, "STR", true
	case parser.JavaLexerBOOL_LITERAL:
		return tokenize.KindLiteral, "BOOL", true
	case parser.JavaLexerNULL_LITERAL:
		return tokenize.KindLiteral, "NULL", true
	case parser.JavaLexerBOOLEAN, parser.JavaLexerBYTE, parser.JavaLexerCHAR, parser.JavaLexerDOUBLE,
		parser.JavaLexerFLOAT, parser.JavaLexerINT, parser.JavaLexerLONG, parser.JavaLexerSHORT,
		parser.JavaLexerVOID, parser.JavaLexerVAR:
		return tokenize.KindType, "TYPE", true
	case parser.JavaLexerASSIGN, parser.JavaLexerADD_ASSIGN, parser.JavaLexerSUB_ASSIGN,
		parser.JavaLexerMUL_ASSIGN, parser.JavaLexerDIV_ASSIGN, parser.JavaLexerAND_ASSIGN,
		parser.JavaLexerOR_ASSIGN, parser.JavaLexerXOR_ASSIGN, parser.JavaLexerMOD_ASSIGN,
		parser.JavaLexerLSHIFT_ASSIGN, parser.JavaLexerRSHIFT_ASSIGN, parser.JavaLexerURSHIFT_ASSIGN:
		return tokenize.KindAssign, "ASSIGN", true
	default:
		// 关键字 / 运算符 / 标点：保留符号文本（关键字大写）
		if text == "" {
			return 0, "", false
		}
		if isAlpha(text[0]) {
			return tokenize.KindKeyword, antlrfront.KeywordUpper(text), true
		}
		return tokenize.KindOperator, text, true
	}
}

func isAlpha(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || b == '_'
}
