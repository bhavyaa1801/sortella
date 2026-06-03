package report

import(
	"fmt"
	"sortella/internal/models"
)

func GenerateReport(files []models.FileInfo){

	count := make(map[string]int)
	for _,file  := range files{
		count[file.Category]++

	}
	categories := []string{
	"Images",
	"Documents",
	"Videos",
	"Others",
    }
    fmt.Println("Total Files:", len(files))
	for _, category := range categories {
	fmt.Println(category+":", count[category])
}
        
}