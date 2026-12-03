#!/usr/bin/env bash
# 从 grammars-v4 拉取语法，经 Go/transformGrammar.py 改写后生成 ANTLR Go 解析器。
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
LANG_NAME="${1:-}"
if [[ -z "$LANG_NAME" ]]; then
  echo "usage: $0 <java|python3|c|cpp14|golang|all>" >&2
  exit 2
fi

JAR_DIR="$ROOT/grammars/tools"
JAR="$JAR_DIR/antlr-4.13.2-complete.jar"
mkdir -p "$JAR_DIR"
if [[ ! -f "$JAR" ]]; then
  echo "downloading ANTLR jar..."
  curl -fsSL -o "$JAR" "https://www.antlr.org/download/antlr-4.13.2-complete.jar"
fi
RAW="https://raw.githubusercontent.com/antlr/grammars-v4/master"
API="https://api.github.com/repos/antlr/grammars-v4/contents"

gen_one() {
  local key=$1 out_rel=$2 path=$3
  shift 3
  local files=("$@")
  local out="$ROOT/$out_rel"
  local work="$ROOT/grammars/.tmp/$key"
  rm -rf "$out" "$work"
  mkdir -p "$out" "$work/parser"

  # 1. 下载 .g4 到 work/parser（供 transformGrammar 约定路径）
  for f in "${files[@]}"; do
    curl -fsSL -o "$work/parser/$f" "$RAW/$path/$f"
  done

  # 2. 下载 Go 支撑与 transform
  curl -fsSL -o "$work/transformGrammar.py" "$RAW/$path/Go/transformGrammar.py"
  local names
  names=$(curl -fsSL "$API/$path/Go" | python3 -c "import sys,json; print('\n'.join(x['name'] for x in json.load(sys.stdin) if x['name'].endswith('.go')))")
  for gf in $names; do
    curl -fsSL -o "$out/$gf" "$RAW/$path/Go/$gf"
  done

  # 3. this. → p./l.
  (cd "$work" && python3 transformGrammar.py)

  # 4. 生成到 out
  (cd "$work/parser" && java -jar "$JAR" -Dlanguage=Go -o "$out" -package parser -listener -visitor "${files[@]}")
  # C 官方 Go base 会调 gcc 并写 stdin.c；本仓库用语言包 strip，覆盖为无副作用基类
  if [[ "$key" == "c" ]]; then
    cat > "$out/CLexerBase.go" << 'GOEOF'
package parser

import "github.com/antlr4-go/antlr/v4"

// CLexerBase 轻量基类：不做外部 gcc 预处理、不写 stdin.c。
type CLexerBase struct {
	*antlr.BaseLexer
}

func (l *CLexerBase) NextToken() antlr.Token {
	return l.BaseLexer.NextToken()
}
GOEOF
  fi
  echo "generated $key -> $out_rel ($(du -sh "$out" | cut -f1))"
}

run_all() {
  gen_one java pkg/lang/java/parser java/java JavaLexer.g4 JavaParser.g4
  gen_one python3 pkg/lang/python/parser python/python3 Python3Lexer.g4 Python3Parser.g4
  gen_one golang pkg/lang/golang/parser golang GoLexer.g4 GoParser.g4
  gen_one c pkg/lang/c/parser c CLexer.g4 CParser.g4
  gen_one cpp14 pkg/lang/cpp/parser cpp CPP14Lexer.g4 CPP14Parser.g4
}

case "$LANG_NAME" in
  all) run_all ;;
  java) gen_one java pkg/lang/java/parser java/java JavaLexer.g4 JavaParser.g4 ;;
  python3) gen_one python3 pkg/lang/python/parser python/python3 Python3Lexer.g4 Python3Parser.g4 ;;
  golang) gen_one golang pkg/lang/golang/parser golang GoLexer.g4 GoParser.g4 ;;
  c) gen_one c pkg/lang/c/parser c CLexer.g4 CParser.g4 ;;
  cpp14) gen_one cpp14 pkg/lang/cpp/parser cpp CPP14Lexer.g4 CPP14Parser.g4 ;;
  *) echo "unsupported: $LANG_NAME" >&2; exit 2 ;;
esac
