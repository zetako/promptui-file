# promptui-file

[![Go Reference](https://pkg.go.dev/badge/github.com/zetako/promptui-file.svg)](https://pkg.go.dev/github.com/zetako/promptui-file)
[![Go Version](https://img.shields.io/badge/Go-1.22-00ADD8?logo=go)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

A file/directory selector built on top of `github.com/manifoldco/promptui`.

- Directory navigation (`../`)
- Optional hidden file display
- Optional hidden file toggle entry in the list
- Optional directory selection mode (select current directory via `./`)
- Optional final selected path output (`✔ /abs/path`)

## Install

```bash
go get github.com/zetako/promptui-file
```

## Usage

```go
package main

import (
	"log"

	promptuifile "github.com/zetako/promptui-file"
)

func main() {
	_, err := promptuifile.FileSelectWithOptions(promptuifile.FileSelectOptions{
		LabelPrefix:       "Select target file:",
		ShowHidden:        false,
		AllowToggleHidden: true,
		SelectDirectory:   false,
	})
	if err != nil {
		log.Fatal(err)
	}
}
```

## License

MIT
