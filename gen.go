package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

const template = `
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

var sc = bufio.NewScanner(os.Stdin)
var w = bufio.NewWriter(os.Stdout)

func init() {
	sc.Split(bufio.ScanWords)
	// 必要に応じてバッファサイズを拡張（長い文字列が来る場合）
	// const initialBufSize = 4096
	// const maxBufSize = 1000000
	// sc.Buffer(make([]byte, initialBufSize), maxBufSize)
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func read[T any]() T {
	sc.Scan()
	text := sc.Text()

	var v any
	var err error

	switch any(*new(T)).(type) {
	case int:
		var i int
		i, err = strconv.Atoi(text)
		if err != nil {
			panic(err)
		}
		v = i
	case string:
		v = text
	default:
		panic("unsupported type")
	}

	return v.(T)
}

func readN[T any](n int) []T {
	res := make([]T, n)
	for i := 0; i < n; i++ {
		res[i] = read[T]()
	}
	return res
}

func readAll[T any]() []T {
	var res []T
	for sc.Scan() {
		text := sc.Text()
		var v any
		switch any(*new(T)).(type) {
		case int:
			i, _ := strconv.Atoi(text)
			v = i
		case string:
			v = text
		}
		res = append(res, v.(T))
	}
	return res
}

func outputSlice[T any](arr []T) {
	for i, v := range arr {
		if i > 0 {
			fmt.Fprint(w, " ")
		}
		fmt.Fprint(w, v)
	}
	fmt.Fprintln(w)
}

func main() {
	defer w.Flush()
}
`

func main() {
	// 1. フラグの定義
	// C#だと変数を定義してParseする感じですが、Goでは「ポインタ」が返ってきます
	// -p "フォルダ名" のように指定します。デフォルト値は "" (空文字) です。
	parentDir := flag.String("p", "", "親フォルダを指定します (例: ITP1)")

	// 2. 解析実行
	flag.Parse()

	// 3. フラグ以外の引数（問題IDのリスト）を取得
	// flag.Parse() した後じゃないと取れません
	args := flag.Args()

	if len(args) < 1 {
		fmt.Println("使用法: go run gen.go [-p 親フォルダ] [問題ID...]")
		return
	}

	for _, problemID := range args {
		// *parentDir でポインタの中身（文字列）を取り出す
		createProblem(problemID, *parentDir)
	}
}

func createProblem(id string, parent string) {
	// パスを結合
	// parentが空文字("")なら、そのまま "id" だけになるので直下に作られます
	targetDir := filepath.Join(parent, id)

	// 4. フォルダを作成 (MkdirAllに変更)
	// C#の Directory.CreateDirectory と同じ挙動（親も再帰的に作る）になります。
	// Mkdir だと親フォルダがない時にエラーになりますが、MkdirAll なら親ごと作ってくれます。
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		fmt.Printf("エラー: フォルダ作成失敗 %s: %v\n", targetDir, err)
		return
	}

	filePath := filepath.Join(targetDir, "main.go")

	// ファイルが存在するかチェック（上書き防止）
	if _, err := os.Stat(filePath); err == nil {
		fmt.Printf("スキップ: %s (既に存在します)\n", filePath)
		return
	}

	err := os.WriteFile(filePath, []byte(template), 0644)
	if err != nil {
		fmt.Printf("エラー: ファイル書き込み失敗 %s: %v\n", filePath, err)
		return
	}

	fmt.Printf("作成完了: %s\n", filePath)
}
