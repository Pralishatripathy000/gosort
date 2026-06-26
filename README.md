<div align "center">
<img width="1536" height="1024" alt="ce0be05e-ec3a-4a69-b09e-7b647628f0f0" src="https://github.com/user-attachments/assets/82cdc1f8-fbd6-425b-ad80-97497ccecb50" />



<div/>

# 📂 GoSort

> A lightweight CLI tool written in Go that automatically organizes files into folders based on their file type.

![Go](https://img.shields.io/badge/Go-1.24+-00ADD8?logo=go)
![License](https://img.shields.io/badge/License-MIT-green)
![Platform](https://img.shields.io/badge/Platform-Windows%20%7C%20Linux%20%7C%20macOS-blue)

---

## ✨ Overview

GoSort is a simple command-line utility that scans a directory, detects file extensions, creates category folders if needed, and moves each file into its appropriate location.

It was built to explore Go fundamentals including file system operations, maps, loops, functions, error handling, and command-line arguments.

---

## 🚀 Features

- 📁 Organizes files by extension
- 🖼️ Supports Images, Documents, Music, Videos, Archives and Code files
- 📂 Automatically creates folders when required
- ⚡ Fast execution using Go's standard library
- 🖥️ Cross-platform (Windows, Linux & macOS)
- 🧩 Easily extendable by adding new file types

---

## 📦 Supported Categories

| Category | Extensions |
|-----------|------------|
| Images | .jpg .jpeg .png .gif .webp |
| Documents | .pdf .doc .docx .txt .ppt .pptx .xls .xlsx |
| Music | .mp3 .wav .aac |
| Videos | .mp4 .mkv .mov .avi |
| Archives | .zip .rar .7z .tar .gz |
| Code | .go .py .java .cpp .html .css .js |
| Others | Any unsupported extension |

---

## 🛠️ Tech Stack

- Go
- Go Standard Library
  - `os`
  - `filepath`
  - `strings`
  - `fmt`

---

## 📁 Project Structure

```text
gosort/
│
├── main.go
├── go.mod
├── README.md
└── sample/
```

---

## ▶️ Running the Project

Clone the repository

```bash
git clone https://github.com/Pralishatripathy000/gosort.git
```

Navigate to the project

```bash
cd gosort
```

Run

```bash
go run main.go <folder-path>
```

Example

```bash
go run main.go sample
```

---

## 📸 Example Output

```text
Moved: photo.jpg -> Images
Moved: resume.pdf -> Documents
Moved: song.mp3 -> Music
Moved: app.go -> Code
Moved: notes.txt -> Documents
Moved: random.xyz -> Others

Done! Organized 6 files.
```

---

## 💡 Future Improvements

- Recursive folder scanning
- Custom user-defined categories
- Dry-run mode
- Undo last organization
- Duplicate file detection
- Colored terminal output
- Configuration file support
- Parallel processing using Goroutines

---

## 📖 What I Learned

While building GoSort, I explored:

- Working with the file system in Go
- Reading command-line arguments
- Maps and slices
- Functions and modular code
- Error handling
- Working with paths and extensions
- Building a simple CLI application

---

## 📜 License

This project is licensed under the MIT License.
