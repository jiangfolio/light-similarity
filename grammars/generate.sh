#!/usr/bin/env bash
# 下载 ANTLR jar 并从 grammars-v4 生成 Go 解析器骨架。
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
LANG_NAME="${1:-}"
if [[ -z "$LANG_NAME" ]]; then
  echo "usage: $0 <java|python3|c|cpp14|golang>" >&2
  exit 2
fi

JAR_DIR="$ROOT/grammars/tools"
JAR="$JAR_DIR/antlr-4.13.2-complete.jar"
mkdir -p "$JAR_DIR"
if [[ ! -f "$JAR" ]]; then
  echo "downloading ANTLR jar..."
  curl -fsSL -o "$JAR" "https://www.antlr.org/download/antlr-4.13.2-complete.jar"
fi

TMP="$ROOT/grammars/.tmp"
mkdir -p "$TMP"
case "$LANG_NAME" in
  java)
    OUT="$ROOT/pkg/lang/java/parser"
    URL_BASE="https://raw.githubusercontent.com/antlr/grammars-v4/master/java/java"
    FILES=(JavaLexer.g4 JavaParser.g4)
    ;;
  python3)
    OUT="$ROOT/pkg/lang/python/parser"
    URL_BASE="https://raw.githubusercontent.com/antlr/grammars-v4/master/python/python3"
    FILES=(Python3Lexer.g4 Python3Parser.g4)
    ;;
  c)
    OUT="$ROOT/pkg/lang/c/parser"
    URL_BASE="https://raw.githubusercontent.com/antlr/grammars-v4/master/c"
    FILES=(C.g4)
    ;;
  cpp14)
    OUT="$ROOT/pkg/lang/cpp/parser"
    URL_BASE="https://raw.githubusercontent.com/antlr/grammars-v4/master/cpp"
    FILES=(CPP14Lexer.g4 CPP14Parser.g4)
    ;;
  golang)
    OUT="$ROOT/pkg/lang/golang/parser"
    URL_BASE="https://raw.githubusercontent.com/antlr/grammars-v4/master/golang"
    FILES=(GoLexer.g4 GoParser.g4)
    ;;
  *)
    echo "unsupported: $LANG_NAME" >&2
    exit 2
    ;;
esac

G4DIR="$TMP/$LANG_NAME"
mkdir -p "$G4DIR" "$OUT"
for f in "${FILES[@]}"; do
  curl -fsSL -o "$G4DIR/$f" "$URL_BASE/$f"
done

java -jar "$JAR" -Dlanguage=Go -o "$OUT" -package parser -visitor -listener "$G4DIR"/*.g4
echo "generated into $OUT"
echo "next: implement StructureListener mapping parse tree -> tokenize.Token"
