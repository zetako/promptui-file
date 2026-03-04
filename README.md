# promptui-file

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

	"github.com/zetako/promptui-file/fileselect"
)

func main() {
	_, err := fileselect.FileSelectWithOptions(fileselect.FileSelectOptions{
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
