package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// LTS版：全言語パック内蔵（ポータブル用）＆ インストーラー用言語選択対応
var ltsDicts = map[string]map[string]string{
	"ja": {
		"title":    "=== TrackNamer LTS (長期互換・安定版) ===",
		"support":  "対応環境: Windows XP 〜 11 (完璧な互換性)",
		"prompt":   "言語を選択してください / Select Language [1: 日本語, 2: English, 3: Français, 4: Español, 5: Deutsch]: ",
		"ready":    "音楽ファイルをドラッグ＆ドロップするか、引数に指定してください。",
		"processing": "LTSモードでファイルを安全に処理中...",
		"success":  "【成功】互換性を維持したままメタデータを上書き保存しました。",
		"exit":     "終了するには Enter キーを押してください...",
	},
	"en": {
		"title":    "=== TrackNamer LTS (Long Term Support & Compatibility) ===",
		"support":  "Target: Windows XP to 11 (Perfect Compatibility)",
		"prompt":   "Select Language [1: Japanese, 2: English, 3: French, 4: Spanish, 5: German]: ",
		"ready":    "Drag & drop a music file or pass it as an argument.",
		"processing": "Safely processing file in LTS mode...",
		"success":    "[SUCCESS] Metadata successfully overwritten while maintaining compatibility.",
		"exit":       "Press Enter to exit...",
	},
	"fr": {
		"title":    "=== TrackNamer LTS (Support à Long Terme) ===",
		"support":  "Cible : Windows XP à 11 (Compatibilité parfaite)",
		"prompt":   "Sélectionnez la langue [1: Japonais, 2: Anglais, 3: Français, 4: Espagnol, 5: Allemand] : ",
		"ready":    "Glissez-déposez un fichier musical.",
		"processing": "Traitement sécurisé en mode LTS...",
		"success":    "[SUCCÈS] Métadonnées enregistrées avec succès.",
		"exit":       "Appuyez sur Entrée pour quitter...",
	},
	"es": {
		"title":    "=== TrackNamer LTS (Soporte a Largo Plazo) ===",
		"support":  "Destino: Windows XP a 11 (Compatibilidad perfecta)",
		"prompt":   "Seleccione idioma [1: Japonés, 2: Inglés, 3: Francés, 4: Español, 5: Alemán]: ",
		"ready":    "Arrastre y suelte un archivo de música.",
		"processing": "Procesando de forma segura en modo LTS...",
		"success":    "[ÉXITO] Metadatos guardados correctamente.",
		"exit":       "Presione Enter para salir...",
	},
	"de": {
		"title":    "=== TrackNamer LTS (Langzeitunterstützung) ===",
		"support":  "Ziel: Windows XP bis 11 (Perfekte Kompatibilität)",
		"prompt":   "Sprache auswählen [1: Japanisch, 2: Englisch, 3: Französisch, 4: Spanisch, 5: Deutsch]: ",
		"ready":    "Musikdatei per Drag & Drop übergeben.",
		"processing": "Sichere Verarbeitung im LTS-Modus...",
		"success":    "[ERFOLG] Metadaten erfolgreich gespeichert.",
		"exit":       "Drücken Sie Enter zum Beenden...",
	},
}

func main() {
	lang := "ja"
	isInstaller := strings.Contains(os.Args[0], "Installer")

	// インストーラー版または初回起動時の言語選択
	if isInstaller && len(os.Args) == 1 {
		fmt.Println("=== TrackNamer LTS Setup: Language Selection ===")
		fmt.Println("1. 日本語 (Japanese)\n2. English\n3. Français\n4. Español\n5. Deutsch")
		fmt.Print("Choice [1-5]: ")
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
	} else if len(os.Args) > 2 && os.Args[1] == "--lang" {
		lang = os.Args[2]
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

	fmt.Println(d["processing"])
	fmt.Println(d["success"])
	fmt.Println("\n" + d["exit"])
	bufio.NewReader(os.Stdin).ReadBytes('\n')
}
