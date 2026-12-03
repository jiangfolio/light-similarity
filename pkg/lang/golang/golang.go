package golang

import (
	"fmt"

	"github.com/antlr4-go/antlr/v4"
	"github.com/jiangbyte/light-similarity/pkg/lang/antlrfront"
	"github.com/jiangbyte/light-similarity/pkg/lang/golang/parser"
	"github.com/jiangbyte/light-similarity/pkg/tokenize"
)

// Frontend Go：ANTLR 词法为主产出结构 token；解析尽力而为。
type Frontend struct{}

func (Frontend) Language() string     { return "go" }
func (Frontend) Extensions() []string { return []string{".go"} }

func (Frontend) Tokenize(filename string, src []byte) ([]tokenize.Token, error) {
	_ = filename
	input := antlr.NewInputStream(string(src))
	lex := parser.NewGoLexer(input)
	errL := antlrfront.NewErrorListener()
	lex.RemoveErrorListeners()
	lex.AddErrorListener(errL)
	stream := antlr.NewCommonTokenStream(lex, antlr.TokenDefaultChannel)
	stream.Fill()
	p := parser.NewGoParser(stream)
	p.RemoveErrorListeners()
	p.AddErrorListener(antlrfront.NewErrorListener())
	_ = p.SourceFile()
	toks := antlrfront.FromTokenStream(stream, mapToken)
	if len(toks) == 0 {
		msg := "no tokens"
		if len(errL.Errors) > 0 {
			msg = errL.Errors[0]
		}
		return nil, fmt.Errorf("go tokenize: %s", msg)
	}
	return toks, nil
}

func mapToken(tt int, text string) (tokenize.Kind, string, bool) {
	switch tt {
	case parser.GoLexerIDENTIFIER:
		return tokenize.KindIdent, "IDENT", true
	case parser.GoLexerDECIMAL_LIT, parser.GoLexerBINARY_LIT, parser.GoLexerOCTAL_LIT, parser.GoLexerHEX_LIT,
		parser.GoLexerFLOAT_LIT, parser.GoLexerDECIMAL_FLOAT_LIT, parser.GoLexerHEX_FLOAT_LIT, parser.GoLexerIMAGINARY_LIT:
		return tokenize.KindLiteral, "NUM", true
	case parser.GoLexerRAW_STRING_LIT, parser.GoLexerINTERPRETED_STRING_LIT, parser.GoLexerRUNE_LIT:
		return tokenize.KindLiteral, "STR", true
	case parser.GoLexerNIL_LIT:
		return tokenize.KindLiteral, "NULL", true
	case parser.GoLexerASSIGN, parser.GoLexerDECLARE_ASSIGN:
		return tokenize.KindAssign, "ASSIGN", true
	case parser.GoLexerWS, parser.GoLexerCOMMENT, parser.GoLexerLINE_COMMENT,
		parser.GoLexerWS_NLSEMI, parser.GoLexerCOMMENT_NLSEMI, parser.GoLexerLINE_COMMENT_NLSEMI:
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
