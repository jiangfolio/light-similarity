package cpp

import (
	"bytes"
	"fmt"

	"github.com/antlr4-go/antlr/v4"
	"github.com/jiangbyte/light-similarity/pkg/lang/antlrfront"
	"github.com/jiangbyte/light-similarity/pkg/lang/cpp/parser"
	"github.com/jiangbyte/light-similarity/pkg/tokenize"
)

// Frontend C++：ANTLR CPP14 + 语言包内跳过预处理行。
type Frontend struct{}

func (Frontend) Language() string     { return "cpp" }
func (Frontend) Extensions() []string { return []string{".cpp", ".cc", ".cxx", ".hpp", ".hh"} }

func (Frontend) Tokenize(filename string, src []byte) ([]tokenize.Token, error) {
	_ = filename
	src = stripPreprocessor(src)
	input := antlr.NewInputStream(string(src))
	lex := parser.NewCPP14Lexer(input)
	errL := antlrfront.NewErrorListener()
	lex.RemoveErrorListeners()
	lex.AddErrorListener(errL)
	stream := antlr.NewCommonTokenStream(lex, antlr.TokenDefaultChannel)
	stream.Fill()
	p := parser.NewCPP14Parser(stream)
	p.RemoveErrorListeners()
	p.AddErrorListener(antlrfront.NewErrorListener())
	_ = p.TranslationUnit()
	toks := antlrfront.FromTokenStream(stream, mapToken)
	if len(toks) == 0 {
		msg := "no tokens"
		if len(errL.Errors) > 0 {
			msg = errL.Errors[0]
		}
		return nil, fmt.Errorf("cpp tokenize: %s", msg)
	}
	return toks, nil
}

func mapToken(tt int, text string) (tokenize.Kind, string, bool) {
	switch tt {
	case parser.CPP14LexerIdentifier:
		return tokenize.KindIdent, "IDENT", true
	case parser.CPP14LexerIntegerLiteral, parser.CPP14LexerFloatingLiteral:
		return tokenize.KindLiteral, "NUM", true
	case parser.CPP14LexerStringLiteral, parser.CPP14LexerCharacterLiteral:
		return tokenize.KindLiteral, "STR", true
	case parser.CPP14LexerAssign:
		return tokenize.KindAssign, "ASSIGN", true
	case parser.CPP14LexerWhitespace, parser.CPP14LexerNewline, parser.CPP14LexerBlockComment,
		parser.CPP14LexerLineComment, parser.CPP14LexerDirective:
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
