package main

import (
	"log"
	"os"

	promptuifile "github.com/zetako/promptui-file"
)

func main() {
	h, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}
	selected, err := promptuifile.FileSelectFromWithOptions(h, promptuifile.FileSelectOptions{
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
