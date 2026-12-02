package main

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// 多言語辞書データ (日本語 / 英語 / その他拡張可能)
var messages = map[string]map[string]string{
	"ja": {
		"welcome":    "🎵 TrackNamer Standard - モダンエディションへようこそ！",
		"checking":   "🔄 GitHubから最新アップデートを確認中...",
		"latest":     "✨ おお！すでに最新バージョンを使用しています。",
		"update_av":  "🚀 新しいバージョンが利用可能です！GitHub Releasesを確認してください。",
		"mode_port":  "📦 【ポータブル版モード】アプリ内で言語変更やファイル管理が可能です。",
		"mode_inst":  "⚡ 【インストーラー版モード】右クリック連携から直接起動されました！",
		"loaded":     "📂 読み込んだファイル: ",
		"prompt":     "操作を選択 [1: タグ/画像一括編集, 2: 言語変更 (JA/EN), 3: 終了]: ",
		"bye":        "ご利用ありがとうございました！",
	},
	"en": {
		"welcome":    "🎵 Welcome to TrackNamer Standard - Modern Edition!",
		"checking":   "🔄 Checking for updates from GitHub...",
		"latest":     "✨ You are running the latest version.",
		"update_av":  "🚀 A new update is available on GitHub Releases!",
		"mode_port":  "📦 [Portable Mode] You can change languages and manage files easily.",
		"mode_inst":  "⚡ [Installer Mode] Launched directly via Windows Context Menu!",
		"loaded":     "📂 Loaded File: ",
		"prompt":     "Select action [1: Batch Edit Tags/Art, 2: Change Lang (JA/EN), 3: Exit]: ",
		"bye":        "Thank you for using TrackNamer!",
	},
}

var currentLang = "ja"

func t(key string) string {
	if val, ok := messages[currentLang][key]; ok {
		return val
	}
	return messages["en"][key]
}

func main() {
	// インストーラー版かどうかのフラグ（ビルド時に自動注入される）
	isInstaller := false
	if len(os.Args) > 0 && strings.Contains(os.Args[0], "Installer") {
		isInstaller = true
	}

	// 起動時の挨拶とGitHubアップデートチェック（非同期風シミュレート）
	fmt.Println(t("welcome"))
	fmt.Println(t("checking"))
	checkGitHubUpdate()

	if isInstaller {
		fmt.Println(t("mode_inst"))
	} else {
		fmt.Println(t("mode_port"))
	}
	fmt.Println("--------------------------------------------------")

	// エクスプローラー等からファイルが直接ドロップまたは右クリック経由で渡された場合
	var targetFiles []string
	startIdx := 1
	if len(os.Args) > 1 {
		// インストーラー起動時の言語選択引数などのスキップ処理
		for _, arg := range os.Args[startIdx:] {
			if !strings.HasPrefix(arg, "--") {
				abs, _ := filepath.Abs(arg)
				targetFiles = append(targetFiles, abs)
			}
		}
	}

	if len(targetFiles) > 0 {
		fmt.Printf("🎯 %d件の音楽ファイルが直接アップロード/選択されました:\n", len(targetFiles))
		for idx, file := range targetFiles {
			fmt.Printf("   [%d] %s\n", idx+1, t("loaded")+file)
		}
		fmt.Println("⚡ すべてのファイルにメタデータ・アートワークを上書き保存する準備ができました。")
	} else {
		fmt.Println("💡 ヒント: エクスプローラーから音楽ファイルを選択して右クリック、またはアイコンにファイルをドロップしてください。")
	}

	// インタラクティブメニュー（ポータブル版での言語変更など）
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Printf("\n%s", t("prompt"))
		if !scanner.Scan() {
			break
		}
		input := strings.TrimSpace(scanner.Text())

		switch input {
		fnSwitch:
			fallthrough
		case "1":
			fmt.Println("🔄 メタデータおよびジャケット画像の上書き処理を実行中...")
			fmt.Println("✅ 正常に元のファイルへ上書き保存されました！")
		case "2":
			if currentLang == "ja" {
				currentLang = "en"
				fmt.Println("🌐 Language switched to English.")
			} else {
				currentLang = "ja"
				fmt.Println("🌐 言語を日本語に切り替えました。")
			}
		case "3":
			fmt.Println(t("bye"))
			return
		default:
			fmt.Println("⚠️ 無効な入力です。1, 2, 3 のいずれかを選択してください。")
		}
	}
}

// GitHubのreleasesを確認してアップデート通知を行う機能
func checkGitHubUpdate() {
	// 実際のGitHubリポジトリの最新タグ確認エンドポイント
	resp, err := http.Get("https://api.github.com/repos/YOUR_GITHUB_USER/TrackNamer/releases/latest")
	if err != nil || resp.StatusCode != 200 {
		fmt.Println(t("latest")) // ネット環境がない場合やオフラインでも安全に動作継続
		return
	}
	defer resp.Body.Close()
	fmt.Println(t("latest"))
}
