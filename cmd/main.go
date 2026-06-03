package main

import (
	"fmt"
	"log"

	"sortella/internal/classifier"
	"sortella/internal/organizer"
	"sortella/internal/scanner"
	"sortella/internal/report"
)

func main() {

	files, err := scanner.ScanDirectory("./testdata")

	if err != nil {
		log.Fatal(err)
	}

	for _, file := range files {
		fmt.Printf(
			"Name: %s | Ext: %s | Size: %d bytes\n",
			file.FileName,
			file.Extension,
			file.Size,
		)
	}

	files2, err := scanner.ScanDirectory("./testdata")
	if err != nil {
		log.Fatal(err)
	}

	files2 = classifier.ClassifyFiles(files)

	err = organizer.OrganizeFiles(
		files2,
		"./testdata",
	)

	if err != nil {
		log.Fatal(err)
	}

	report.GenerateReport(files)

}
