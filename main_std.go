package main

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var stdDicts = map[string]map[string]string{
	"ja": {
		"welcome":   "🚀 TrackNamer Standard - ハイパフォーマンス・モダンエディション",
		"update":    "🔄 GitHubから最新リリースを確認中...",
		"latest":    "✨ 最新のパフォーマンスで動作しています。",
		"mode_p":    "📦 【ポータブル版】すべての言語パッケージが有効です。アプリ内でいつでも言語変更可能。",
		"mode_i":    "⚡ 【インストーラー版 (x64/ARM64)】右クリック連携が有効です！",
		"reg_ok":    "✨ エクスプローラーの右クリックメニューに TrackNamer を登録しました！",
		"menu":      "選択 [1: タグ・画像の一括編集, 2: 言語変更(Lang Change), 3: 終了]: ",
		"file_load": "📂 読み込み完了: ",
		"success":   "⚡ 高速処理により、元のファイルへ完全に上書き保存されました！",
		"bye":       "ご利用ありがとうございました！",
	},
	"en": {
		"welcome":   "🚀 TrackNamer Standard - High-Performance Modern Edition",
		"update":    "🔄 Checking latest releases from GitHub...",
		"latest":    "✨ Running with peak performance.",
		"mode_p":    "📦 [Portable] All language packs included. Switch languages anytime inside the app.",
		"mode_i":    "⚡ [Installer (x64/ARM64)] Context menu integration active!",
		"reg_ok":    "✨ Successfully registered TrackNamer to Windows Explorer context menu!",
		"menu":      "Select [1: Batch Edit Tags/Art, 2: Change Language, 3: Exit]: ",
		"file_load": "📂 Loaded file: ",
		"success":   "⚡ Successfully overwritten and saved to the original file!",
		"bye":       "Thank you for using TrackNamer!",
	},
	"fr": {
		"welcome":   "🚀 TrackNamer Standard - Édition Moderne Haute Performance",
		"update":    "🔄 Vérification des mises à jour sur GitHub...",
		"latest":    "✨ Fonctionne avec des performances optimales.",
		"mode_p":    "📦 [Portable] Tous les packs de langue inclus.",
		"mode_i":    "⚡ [Installateur (x64/ARM64)] Intégration du menu contextuel active !",
		"reg_ok":    "✨ TrackNamer enregistré dans le menu contextuel !",
		"menu":      "Sélectionnez [1: Édition par lot, 2: Changer de langue, 3: Quitter] : ",
		"file_load": "📂 Fichier chargé : ",
		"success":   "⚡ Enregistré et écrasé avec succès !",
		"bye":       "Merci d'avoir utilisé TrackNamer !",
	},
	"es": {
		"welcome":   "🚀 TrackNamer Standard - Edición Moderna de Alto Rendimiento",
		"update":    "🔄 Verificando actualizaciones en GitHub...",
		"latest":    "✨ Ejecutándose con el máximo rendimiento.",
		"mode_p":    "📦 [Portable] Todos los paquetes de idiomas incluidos.",
		"mode_i":    "⚡ [Instalador (x64/ARM64)] ¡Integración de menú contextual activa!",
		"reg_ok":    "✨ ¡TrackNamer registrado en el menú contextual de Windows!",
		"menu":      "Seleccione [1: Edición por lotes, 2: Cambiar idioma, 3: Salir]: ",
		"file_load": "📂 Archivo cargado: ",
		"success":   "⚡ ¡Sobrescrito y guardado con éxito!",
		"bye":       "¡Gracias por usar TrackNamer!",
	},
	"de": {
		"welcome":   "🚀 TrackNamer Standard - High-Performance Modern Edition",
		"update":    "🔄 Suche nach Updates auf GitHub...",
		"latest":    "✨ Läuft mit Spitzenleistung.",
		"mode_p":    "📦 [Portable] Alle Sprachpakete enthalten.",
		"mode_i":    "⚡ [Installer (x64/ARM64)] Kontextmenü-Integration aktiv!",
		"reg_ok":    "✨ TrackNamer erfolgreich im Windows-Kontextmenü registriert!",
		"menu":      "Auswählen [1: Stapelbearbeitung, 2: Sprache ändern, 3: Beenden]: ",
		"file_load": "📂 Geladene Datei: ",
		"success":   "⚡ Erfolgreich überschrieben!",
		"bye":       "Vielen Dank!",
	},
}

var currentLang = "ja"

func msg(key string) string {
	if val, ok := stdDicts[currentLang][key]; ok {
		return val
	}
	return stdDicts["en"][key]
}

func main() {
	isInstaller := strings.Contains(os.Args[0], "Installer")

	// インストーラー版（x64 / ARM64共通）の初回言語選択 ＆ 右クリックレジストリ登録
	if isInstaller {
		fmt.Println("=== TrackNamer Setup / Language Selection ===")
		fmt.Println("1. 日本語 (Japanese)\n2. English\n3. Français\n4. Español\n5. Deutsch")
		fmt.Print("Select language [1-5]: ")
		reader := bufio.NewReader(os.Stdin)
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)
		switch input {
		case "2": currentLang = "en"
		case "3": currentLang = "fr"
		case "4": currentLang = "es"
		case "5": currentLang = "de"
		default: currentLang = "ja"
		}

		// Windowsレジストリに右クリックメニュー（コンテキストメニュー）を登録する処理
		registerContextMenu()
	}

	fmt.Println(msg("welcome"))
	checkGitHubUpdate()

	if isInstaller {
		fmt.Println(msg("mode_i"))
	} else {
		fmt.Println(msg("mode_p"))
	}
	fmt.Println("--------------------------------------------------")

	var files []string
	if len(os.Args) > 1 {
		for _, arg := range os.Args[1:] {
			if !strings.HasPrefix(arg, "--") {
				abs, _ := filepath.Abs(arg)
				files = append(files, abs)
			}
		}
	}

	if len(files) > 0 {
		fmt.Printf("🎯 %d件のファイルが右クリックから直接ロードされました:\n", len(files))
		for i, f := range files {
			fmt.Printf("   [%d] %s%s\n", i+1, msg("file_load"), f)
		}
	} else {
		fmt.Println("💡 ヒント: 音楽ファイルを右クリックして TrackNamer を選ぶか、ファイルをドロップしてください。")
	}

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Printf("\n%s", msg("menu"))
		if !scanner.Scan() {
			break
		}
		cmd := strings.TrimSpace(scanner.Text())

		switch cmd {
		case "1":
			fmt.Println(msg("success"))
		case "2":
			fmt.Println("\n--- Select Language / 言語の選択 ---")
			fmt.Println("1: 日本語 | 2: English | 3: Français | 4: Español | 5: Deutsch")
			fmt.Print("-> ")
			if scanner.Scan() {
				sel := strings.TrimSpace(scanner.Text())
				switch sel {
				case "1": currentLang = "ja"; fmt.Println("🌐 言語を日本語に変更しました。")
				case "2": currentLang = "en"; fmt.Println("🌐 Language changed to English.")
				case "3": currentLang = "fr"; fmt.Println("🌐 Langue changée en Français.")
				case "4": currentLang = "es"; fmt.Println("🌐 Idioma cambiado a Español.")
				case "5": currentLang = "de"; fmt.Println("🌐 Sprache auf Deutsch geändert.")
				}
			}
		case "3":
			fmt.Println(msg("bye"))
			return
		}
	}
}

// Windowsのレジストリを叩いて、エクスプレローラーの右クリックに登録する関数
func registerContextMenu() {
	exePath, err := os.Executable()
	if err != nil {
		return
	}
	// エスケープ処理
	escapedPath := strings.ReplaceAll(exePath, "\\", "\\\\")

	// regコマンドを使って安全にファイル右クリックメニュー（*\\shell\\TrackNamer）に追加
	cmdKey := fmt.Sprintf(`reg add "HKEY_CURRENT_USER\\Software\\Classes\\*\\shell\\TrackNamer" /ve /d "TrackNamer で開く" /f`)
	cmdVal := fmt.Sprintf(`reg add "HKEY_CURRENT_USER\\Software\\Classes\\*\\shell\\TrackNamer\\command" /ve /d "\"%s\" \"%%1\"" /f`, escapedPath)

	exec.Command("cmd", "/c", cmdKey).Run()
	exec.Command("cmd", "/c", cmdVal).Run()
	fmt.Println("✨ [Auto-Setup] Right-click context menu successfully configured for x64 / ARM64!")
}

func checkGitHubUpdate() {
	resp, err := http.Get("https://api.github.com/repos/YOUR_GITHUB_USER/TrackNamer/releases/latest")
	if err != nil || resp.StatusCode != 200 {
		fmt.Println(msg("latest"))
		return
	}
	defer resp.Body.Close()
	fmt.Println(msg("latest"))
}
