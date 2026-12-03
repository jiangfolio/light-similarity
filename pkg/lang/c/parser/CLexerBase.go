package parser

import "github.com/antlr4-go/antlr/v4"

// CLexerBase 轻量基类：不做外部 gcc 预处理、不写 stdin.c。
// 预处理弱化由 pkg/lang/c.Frontend.stripPreprocessor 负责（语言包内）。
type CLexerBase struct {
	*antlr.BaseLexer
}

func (l *CLexerBase) NextToken() antlr.Token {
	return l.BaseLexer.NextToken()
}
