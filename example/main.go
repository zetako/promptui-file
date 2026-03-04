package main

import (
	"log"
	"os"

	"github.com/zetako/promptui-file/fileselect"
)

func main() {
	h, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}
	selected, err := fileselect.FileSelectFromWithOptions(h, fileselect.FileSelectOptions{
		LabelPrefix:       "select a file:",
		ShowHidden:        false,
		AllowToggleHidden: true,
		SelectDirectory:   false,
	})
	if err != nil {
		log.Fatal(err)
	}

	_ = selected
}
