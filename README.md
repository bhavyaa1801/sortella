# Sortella

Sortella is a command-line file organization tool built in Go.

It automatically scans a directory, classifies files based on their extensions, creates category folders, and moves files into their respective locations.

## Features

* Scan directories for files
* Classify files by extension
* Automatically create category folders
* Organize files into folders
* Generate summary reports
* Modular Go project structure

## Project Structure

sortella/
├── cmd/
├── internal/
│   ├── scanner/
│   ├── classifier/
│   ├── organizer/
│   ├── report/
│   └── models/
├── testdata/
└── README.md

## Supported Categories

| Extension | Category  |
| --------- | --------- |
| .jpg      | Images    |
| .png      | Images    |
| .jpeg     | Images    |
| .pdf      | Documents |
| .doc      | Documents |
| .docx     | Documents |
| .mp4      | Videos    |
| .mkv      | Videos    |
| .avi      | Videos    |

Unknown extensions are placed in the **Others** category.

## How It Works

1. Scan files
2. Extract metadata
3. Classify by extension
4. Create category folders
5. Move files
6. Generate report

## Example

Before:

Downloads/
├── photo.jpg
├── resume.pdf
└── movie.mp4

After:

Downloads/
├── Images/
│   └── photo.jpg
├── Documents/
│   └── resume.pdf
└── Videos/
└── movie.mp4

## Technologies

* Go
* File System APIs
* Maps
* Structs
* Error Handling

## Future Improvements

* Recursive directory scanning
* Duplicate file handling
* Undo operation
* Configurable categories
* Logging support

## Author

Bhavya 
