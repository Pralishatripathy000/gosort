package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var categories = map[string][]string{
	"Images":    {".jpg", ".jpeg", ".png", ".gif", ".webp"},
	"Documents": {".pdf", ".doc", ".docx", ".txt", ".ppt", ".pptx", ".xls", ".xlsx"},
	"Videos":    {".mp4", ".mkv", ".mov", ".avi"},
	"Music":     {".mp3", ".wav", ".aac"},
	"Archives":  {".zip", ".rar", ".7z", ".tar", ".gz"},
	"Code":      {".go", ".py", ".java", ".cpp", ".html", ".css", ".js"},
}

func getCategory(ext string) string {
	ext = strings.ToLower(ext)

	for category, extensions := range categories {
		for _, e := range extensions {
			if ext == e {
				return category
			}
		}
	}

	return "Others"
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <folder-path>")
		return
	}

	folderPath := os.Args[1]

	files, err := os.ReadDir(folderPath)
	if err != nil {
		fmt.Println("Error reading folder:", err)
		return
	}

	movedCount := 0

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		oldPath := filepath.Join(folderPath, file.Name())
		ext := filepath.Ext(file.Name())
		category := getCategory(ext)

		newFolder := filepath.Join(folderPath, category)
		os.MkdirAll(newFolder, os.ModePerm)

		newPath := filepath.Join(newFolder, file.Name())

		err := os.Rename(oldPath, newPath)
		if err != nil {
			fmt.Println("Could not move:", file.Name())
			continue
		}

		fmt.Println("Moved:", file.Name(), "->", category)
		movedCount++
	}

	fmt.Println()
	fmt.Printf("Done! Organized %d files.\n", movedCount)
}