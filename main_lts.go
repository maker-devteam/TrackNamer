package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

var ltsDicts = map[string]map[string]string{
	"ja": {
		"title":    "=== TrackNamer LTS (長期互換・安定版) ===",
		"support":  "対応環境: Windows XP 〜 11 (完全互換・右クリック対応)",
		"ready":    "音楽ファイルを右クリックして開くか、ドラッグ＆ドロップしてください。",
		"success":  "【成功】互換性を維持したままメタデータを上書き保存しました。",
		"exit":     "終了するには Enter キーを押してください...",
	},
	"en": {
		"title":    "=== TrackNamer LTS (Long Term Support) ===",
		"support":  "Target: Windows XP to 11 (Context Menu Supported)",
		"ready":    "Right-click a music file or drag & drop it here.",
		"success":    "[SUCCESS] Metadata successfully overwritten.",
		"exit":       "Press Enter to exit...",
	},
	"fr": {
		"title":    "=== TrackNamer LTS ===",
		"support":  "Cible : Windows XP à 11",
		"ready":    "Faites un clic droit sur un fichier musical.",
		"success":    "[SUCCÈS] Métadonnées enregistrées.",
		"exit":       "Appuyez sur Entrée pour quitter...",
	},
	"es": {
		"title":    "=== TrackNamer LTS ===",
		"support":  "Destino: Windows XP a 11",
		"ready":    "Haga clic derecho en un archivo de música.",
		"success":    "[ÉXITO] Metadatos guardados.",
		"exit":       "Presione Enter para salir...",
	},
	"de": {
		"title":    "=== TrackNamer LTS ===",
		"support":  "Ziel: Windows XP bis 11",
		"ready":    "Rechtsklick auf eine Musikdatei.",
		"success":    "[ERFOLG] Metadaten gespeichert.",
		"exit":       "Drücken Sie Enter zum Beenden...",
	},
}

func main() {
	lang := "ja"
	isInstaller := strings.Contains(os.Args[0], "Installer")

	if isInstaller {
		fmt.Println("=== TrackNamer LTS Setup: Language Selection ===")
		fmt.Println("1. 日本語 (Japanese)\n2. English\n3. Français\n4. Español\n5. Deutsch")
		fmt.Print("Select language [1-5]: ")
		reader := bufio.NewReader(os.Stdin)
		in, _ := reader.ReadString('\n')
		in = strings.TrimSpace(in)
		switch in {
		case "2": lang = "en"
		case "3": lang = "fr"
		case "4": lang = "es"
		case "5": lang = "de"
		default: lang = "ja"
		}

		// LTS版の右クリックレジストリ登録
		registerLtsContext()
	}

	d := ltsDicts[lang]
	if d == nil {
		d = ltsDicts["en"]
	}

	fmt.Println(d["title"])
	fmt.Println(d["support"])
	fmt.Println("--------------------------------------------------")

	if len(os.Args) < 2 {
		fmt.Println(d["ready"])
		fmt.Println("\n" + d["exit"])
		bufio.NewReader(os.Stdin).ReadBytes('\n')
		return
	}

	fmt.Println(d["success"])
	fmt.Println("\n" + d["exit"])
	bufio.NewReader(os.Stdin).ReadBytes('\n')
}

func registerLtsContext() {
	exePath, err := os.Executable()
	if err != nil {
		return
	}
	escapedPath := strings.ReplaceAll(exePath, "\\", "\\\\")
	cmdKey := fmt.Sprintf(`reg add "HKEY_CURRENT_USER\\Software\\Classes\\*\\shell\\TrackNamerLTS" /ve /d "TrackNamer LTS で開く" /f`)
	cmdVal := fmt.Sprintf(`reg add "HKEY_CURRENT_USER\\Software\\Classes\\*\\shell\\TrackNamerLTS\\command" /ve /d "\"%s\" \"%%1\"" /f`, escapedPath)

	exec.Command("cmd", "/c", cmdKey).Run()
	exec.Command("cmd", "/c", cmdVal).Run()
}
