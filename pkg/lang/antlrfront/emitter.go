package antlrfront

import (
	"github.com/jiangbyte/light-similarity/pkg/tokenize"
	"github.com/antlr4-go/antlr/v4"
)

// Emitter 供各语言 StructureListener 收集统一结构 token。
type Emitter struct {
	Tokens []tokenize.Token
}

// Emit 追加结构 token。
func (e *Emitter) Emit(kind tokenize.Kind, value string, tok antlr.Token) {
	if tok == nil {
		e.Tokens = append(e.Tokens, tokenize.Token{Kind: kind, Value: value})
		return
	}
	start := tok.GetStart()
	stop := tok.GetStop()
	if stop < start {
		stop = start
	}
	e.Tokens = append(e.Tokens, tokenize.Token{
		Kind:   kind,
		Value:  value,
		Line:   tok.GetLine(),
		Column: tok.GetColumn(),
		Start:  start,
		End:    stop + 1,
	})
}

// EmitRaw 无源位置时追加。
func (e *Emitter) EmitRaw(kind tokenize.Kind, value string) {
	e.Tokens = append(e.Tokens, tokenize.Token{Kind: kind, Value: value})
}

// ErrorListener 收集词法/语法错误，不直接 panic。
type ErrorListener struct {
	*antlr.DefaultErrorListener
	Errors []string
}

func NewErrorListener() *ErrorListener {
	return &ErrorListener{DefaultErrorListener: antlr.NewDefaultErrorListener()}
}

func (l *ErrorListener) SyntaxError(_ antlr.Recognizer, _ any, line, column int, msg string, _ antlr.RecognitionException) {
	l.Errors = append(l.Errors, msg)
	_ = line
	_ = column
}
