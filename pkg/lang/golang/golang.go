package golang

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"

	"github.com/jiangbyte/light-similarity/pkg/tokenize"
)

// Frontend Go 结构 tokenization：基于 go/ast 遍历，忽略标识符名，保留控制结构与运算符。
// （Go 官方 parser 比通用 ANTLR Go 语法更稳；其它语言走 structlex / ANTLR 扩展点。）
type Frontend struct{}

func (Frontend) Language() string     { return "go" }
func (Frontend) Extensions() []string { return []string{".go"} }

func (Frontend) Tokenize(filename string, src []byte) ([]tokenize.Token, error) {
	if filename == "" {
		filename = "stdin.go"
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filename, src, parser.SkipObjectResolution)
	if err != nil {
		return nil, fmt.Errorf("go parse: %w", err)
	}
	var out []tokenize.Token
	add := func(pos token.Pos, kind tokenize.Kind, val string) {
		p := fset.Position(pos)
		out = append(out, tokenize.Token{
			Kind: kind, Value: val,
			Line: p.Line, Column: p.Column,
			Start: p.Offset, End: p.Offset + len(val),
		})
	}
	ast.Inspect(f, func(n ast.Node) bool {
		if n == nil {
			return true
		}
		switch x := n.(type) {
		case *ast.FuncDecl:
			add(x.Pos(), tokenize.KindKeyword, "FUNC")
		case *ast.IfStmt:
			add(x.Pos(), tokenize.KindKeyword, "IF")
		case *ast.ForStmt, *ast.RangeStmt:
			add(n.Pos(), tokenize.KindKeyword, "FOR")
		case *ast.SwitchStmt, *ast.TypeSwitchStmt:
			add(n.Pos(), tokenize.KindKeyword, "SWITCH")
		case *ast.SelectStmt:
			add(x.Pos(), tokenize.KindKeyword, "SELECT")
		case *ast.DeferStmt:
			add(x.Pos(), tokenize.KindKeyword, "DEFER")
		case *ast.GoStmt:
			add(x.Pos(), tokenize.KindKeyword, "GO")
		case *ast.ReturnStmt:
			add(x.Pos(), tokenize.KindKeyword, "RETURN")
		case *ast.BranchStmt:
			add(x.Pos(), tokenize.KindKeyword, x.Tok.String())
		case *ast.AssignStmt:
			add(x.Pos(), tokenize.KindAssign, "ASSIGN")
		case *ast.CallExpr:
			add(x.Pos(), tokenize.KindCall, "CALL")
		case *ast.BinaryExpr:
			add(x.OpPos, tokenize.KindOperator, x.Op.String())
		case *ast.UnaryExpr:
			add(x.OpPos, tokenize.KindOperator, x.Op.String())
		case *ast.BasicLit:
			switch x.Kind {
			case token.INT, token.FLOAT, token.IMAG:
				add(x.Pos(), tokenize.KindLiteral, "NUM")
			case token.STRING, token.CHAR:
				add(x.Pos(), tokenize.KindLiteral, "STR")
			}
		case *ast.Ident:
			// 类型名/内建保留字有限处理；其余一律 IDENT
			switch x.Name {
			case "true", "false":
				add(x.Pos(), tokenize.KindLiteral, "BOOL")
			case "nil":
				add(x.Pos(), tokenize.KindLiteral, "NULL")
			case "int", "int8", "int16", "int32", "int64",
				"uint", "uint8", "uint16", "uint32", "uint64",
				"float32", "float64", "string", "bool", "byte", "rune", "error":
				add(x.Pos(), tokenize.KindType, "TYPE")
			default:
				add(x.Pos(), tokenize.KindIdent, "IDENT")
			}
		case *ast.GenDecl:
			add(x.Pos(), tokenize.KindDecl, x.Tok.String())
		case *ast.InterfaceType:
			add(x.Pos(), tokenize.KindKeyword, "INTERFACE")
		case *ast.StructType:
			add(x.Pos(), tokenize.KindKeyword, "STRUCT")
		case *ast.MapType:
			add(x.Pos(), tokenize.KindKeyword, "MAP")
		case *ast.ChanType:
			add(x.Pos(), tokenize.KindKeyword, "CHAN")
		}
		return true
	})
	return out, nil
}
