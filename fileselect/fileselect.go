package fileselect

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/manifoldco/promptui"
)

type entry struct {
	Label          string
	Path           string
	IsDir          bool
	IsBack         bool
	IsCurrentDir   bool
	IsToggleHidden bool
}

type FileSelectOptions struct {
	ShowHidden        bool
	AllowToggleHidden bool
	SelectDirectory   bool
	LabelPrefix       string
	DisableFinalPrint bool
}

// FileSelect starts from the current working directory and returns
// the full path of the file selected by user.
func FileSelect() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return FileSelectFrom(cwd)
}

// FileSelectFrom starts from startDir and returns
// the full path of the file selected by user.
func FileSelectFrom(startDir string) (string, error) {
	return FileSelectFromWithOptions(startDir, FileSelectOptions{})
}

// FileSelectWithOptions starts from the current working directory and returns
// the full path of the file selected by user.
func FileSelectWithOptions(opts FileSelectOptions) (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return FileSelectFromWithOptions(cwd, opts)
}

// FileSelectFromWithOptions starts from startDir and returns
// the full path of the file selected by user.
func FileSelectFromWithOptions(startDir string, opts FileSelectOptions) (string, error) {
	currentDir, err := filepath.Abs(startDir)
	if err != nil {
		return "", err
	}
	showHidden := opts.ShowHidden
	labelPrefix := strings.TrimSpace(opts.LabelPrefix)

	for {
		items, err := readEntries(currentDir, showHidden, opts.AllowToggleHidden, opts.SelectDirectory)
		if err != nil {
			return "", err
		}

		templates := &promptui.SelectTemplates{
			Label:    "{{ . }}",
			Active:   "▸ {{ .Label | cyan }}",
			Inactive: "  {{ .Label }}",
			Selected: "✔ {{ .Label | green }}",
			// Details:  "\n{{ if .IsToggleHidden }}Type: action{{ else if .IsDir }}Type: directory{{ else }}Type: file{{ end }}\nPath: {{ .Path }}\n",
			Details: "\nPath: {{ .Path }}\n",
		}

		label := fmt.Sprintf("current at: %s", currentDir)
		if labelPrefix != "" {
			label = fmt.Sprintf("%s\n%s", labelPrefix, label)
		}

		selectPrompt := promptui.Select{
			Label:        label,
			Items:        items,
			Templates:    templates,
			Size:         20,
			HideSelected: true,
		}

		idx, _, err := selectPrompt.Run()
		if err != nil {
			return "", err
		}

		picked := items[idx]
		switch {
		case picked.IsToggleHidden:
			showHidden = !showHidden
		case picked.IsCurrentDir:
			if !opts.DisableFinalPrint {
				fmt.Printf("✔ %s\n", picked.Path)
			}
			return picked.Path, nil
		case picked.IsBack:
			currentDir = filepath.Dir(currentDir)
		case picked.IsDir:
			currentDir = picked.Path
		default:
			if !opts.DisableFinalPrint {
				fmt.Printf("✔ %s\n", picked.Path)
			}
			return picked.Path, nil
		}
	}
}

func readEntries(dir string, showHidden bool, allowToggleHidden bool, selectDirectory bool) ([]entry, error) {
	dirEntries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	dirs := make([]entry, 0)
	files := make([]entry, 0)

	for _, d := range dirEntries {
		name := d.Name()
		if !showHidden && strings.HasPrefix(name, ".") {
			continue
		}

		fullPath := filepath.Join(dir, name)
		if d.IsDir() {
			dirs = append(dirs, entry{
				Label: fmt.Sprintf("%s/", name),
				Path:  fullPath,
				IsDir: true,
			})
			continue
		}

		if !selectDirectory {
			files = append(files, entry{
				Label: name,
				Path:  fullPath,
			})
		}
	}

	sort.Slice(dirs, func(i, j int) bool {
		return strings.ToLower(dirs[i].Label) < strings.ToLower(dirs[j].Label)
	})
	sort.Slice(files, func(i, j int) bool {
		return strings.ToLower(files[i].Label) < strings.ToLower(files[j].Label)
	})

	extra := 1
	if allowToggleHidden {
		extra++
	}
	if selectDirectory {
		extra++
	}
	items := make([]entry, 0, len(dirs)+len(files)+extra)
	if allowToggleHidden {
		toggleLabel := "show hidden: off"
		if showHidden {
			toggleLabel = "show hidden: on"
		}

		items = append(items, entry{
			Label:          toggleLabel,
			IsToggleHidden: true,
		})
	}
	if selectDirectory {
		items = append(items, entry{
			Label:        "./",
			Path:         dir,
			IsDir:        true,
			IsCurrentDir: true,
		})
	}
	items = append(items, entry{
		Label:  "../",
		Path:   filepath.Dir(dir),
		IsDir:  true,
		IsBack: true,
	})
	items = append(items, dirs...)
	items = append(items, files...)

	return items, nil
}
