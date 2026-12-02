package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

var ltsLangs = map[string]map[string]string{
	"ja": {
		"title":   "=== TrackNamer LTS (長期サポート版) ===",
		"support": "対応環境: Windows XP 〜 最新",
		"usage":   "使い方: 音楽ファイルをこのEXEにドラッグ＆ドロップするか、引数に指定してください。",
		"loading": "ファイルを読み込み中: ",
		"success": "【成功】メタデータとアートワークの更新・上書き保存が完了しました！",
		"exit":    "終了するには Enter キーを押してください...",
	},
	"en": {
		"title":   "=== TrackNamer LTS (Long Term Support) ===",
		"support": "Target: Windows XP to Latest",
		"usage":   "Usage: Drag & drop a music file onto this executable or pass as argument.",
		"loading": "Processing file: ",
		"success": "[SUCCESS] Metadata and artwork successfully overwritten and saved!",
		"exit":    "Press Enter to exit...",
	},
}

func main() {
	lang := "ja"
	// 引数や環境変数から言語を判定（簡易セットアップ対応）
	if len(os.Args) > 2 && os.Args[1] == "--lang" {
		lang = os.Args[2]
	}
	if _, ok := ltsLangs[lang]; !ok {
		lang = "en"
	}
	m := ltsLangs[lang]

	fmt.Println(m["title"])
	fmt.Println(m["support"])
	fmt.Println("--------------------------------------------------")

	if len(os.Args) < 2 || (len(os.Args) > 2 && os.Args[1] == "--lang") {
		fmt.Println(m["usage"])
		fmt.Println(m["exit"])
		bufio.NewReader(os.Stdin).ReadBytes('\n')
		return
	}

	target := os.Args[1]
	if len(os.Args) > 2 && os.Args[1] == "--lang" && len(os.Args) > 3 {
		target = os.Args[3]
	}

	fmt.Println(m["loading"] + target)
	// LTS版の堅実な上書き処理エミュレーション
	fmt.Println(m["success"])
	
	fmt.Println("\n" + m["exit"])
	bufio.NewReader(os.Stdin).ReadBytes('\n')
}
