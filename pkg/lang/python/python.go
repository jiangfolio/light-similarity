package python

import (
	"fmt"
	"strings"

	"github.com/antlr4-go/antlr/v4"
	"github.com/jiangbyte/light-similarity/pkg/lang/antlrfront"
	"github.com/jiangbyte/light-similarity/pkg/lang/python/parser"
	"github.com/jiangbyte/light-similarity/pkg/tokenize"
)

// Frontend Python3：ANTLR 词法/语法；结构 token 由语言包 MapFunc 映射。
type Frontend struct{}

func (Frontend) Language() string     { return "python" }
func (Frontend) Extensions() []string { return []string{".py"} }

func (Frontend) Tokenize(filename string, src []byte) ([]tokenize.Token, error) {
	_ = filename
	// 1. 保证文件以换行结尾，便于 INDENT/DEDENT
	s := string(src)
	if !strings.HasSuffix(s, "\n") {
		s += "\n"
	}
	input := antlr.NewInputStream(s)
	lex := parser.NewPython3Lexer(input)
	lex.Reset()
	errL := antlrfront.NewErrorListener()
	lex.RemoveErrorListeners()
	lex.AddErrorListener(errL)
	stream := antlr.NewCommonTokenStream(lex, antlr.TokenDefaultChannel)
	stream.Fill()
	// 2. 尽力解析；失败仍可用词法流（结构检测以 token 为主）
	p := parser.NewPython3Parser(stream)
	p.RemoveErrorListeners()
	p.AddErrorListener(antlrfront.NewErrorListener())
	_ = p.File_input()
	toks := antlrfront.FromTokenStream(stream, mapToken)
	if len(toks) == 0 {
		msg := "no tokens"
		if len(errL.Errors) > 0 {
			msg = errL.Errors[0]
		}
		return nil, fmt.Errorf("python tokenize: %s", msg)
	}
	return toks, nil
}

func mapToken(tt int, text string) (tokenize.Kind, string, bool) {
	switch tt {
	case parser.Python3LexerNEWLINE, parser.Python3LexerINDENT, parser.Python3LexerDEDENT:
		return 0, "", false
	case parser.Python3LexerNAME, parser.Python3LexerUNDERSCORE:
		return tokenize.KindIdent, "IDENT", true
	case parser.Python3LexerNUMBER, parser.Python3LexerINTEGER, parser.Python3LexerDECIMAL_INTEGER,
		parser.Python3LexerOCT_INTEGER, parser.Python3LexerHEX_INTEGER, parser.Python3LexerBIN_INTEGER,
		parser.Python3LexerFLOAT_NUMBER, parser.Python3LexerIMAG_NUMBER:
		return tokenize.KindLiteral, "NUM", true
	case parser.Python3LexerSTRING, parser.Python3LexerSTRING_LITERAL, parser.Python3LexerBYTES_LITERAL:
		return tokenize.KindLiteral, "STR", true
	case parser.Python3LexerTRUE, parser.Python3LexerFALSE:
		return tokenize.KindLiteral, "BOOL", true
	case parser.Python3LexerNONE:
		return tokenize.KindLiteral, "NULL", true
	case parser.Python3LexerASSIGN:
		return tokenize.KindAssign, "ASSIGN", true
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
