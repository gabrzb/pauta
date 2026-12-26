package main

import "strings"

var translations = map[string]map[string]string{
	"pt": {
		"Couldn't open the file. Try again.":                        "Não foi possível abrir o arquivo. Tente de novo.",
		"Couldn't download the file. Try again.":                    "Não foi possível baixar o arquivo. Tente de novo.",
		"Couldn't save or share the file. Try again.":               "Não foi possível salvar ou compartilhar o arquivo. Tente de novo.",
		"Couldn't read the file.":                                   "Não foi possível ler o arquivo.",
		"A folder can't be attached. Drag the files in it.":         "Não dá para anexar uma pasta. Arraste os arquivos dela.",
		"These files are too large to drag. Use the attach button.": "Estes arquivos são grandes demais para arrastar. Use o botão de anexar.",
	},
	"es": {
		"Couldn't open the file. Try again.":                        "No se pudo abrir el archivo. Inténtalo de nuevo.",
		"Couldn't download the file. Try again.":                    "No se pudo descargar el archivo. Inténtalo de nuevo.",
		"Couldn't save or share the file. Try again.":               "No se pudo guardar o compartir el archivo. Inténtalo de nuevo.",
		"Couldn't read the file.":                                   "No se pudo leer el archivo.",
		"A folder can't be attached. Drag the files in it.":         "No se puede adjuntar una carpeta. Arrastra sus archivos.",
		"These files are too large to drag. Use the attach button.": "Estos archivos son demasiado grandes para arrastrar. Usa el botón de adjuntar.",
	},
}

// translate puts a message in the language of the open page, whose tag is like "pt-BR".
func translate(tag, text string) string {
	language, _, _ := strings.Cut(tag, "-")
	if translated, ok := translations[language][text]; ok {
		return translated
	}

	return text
}
