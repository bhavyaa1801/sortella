package classifier

import(
	"sortella/internal/models"
)

func ClassifyFiles(files []models.FileInfo) []models.FileInfo{
        
	var categories = map[string]string{
	".jpg":  "Images",
	".jpeg": "Images",
	".png":  "Images",

	".pdf":  "Documents",
	".doc":  "Documents",
	".docx": "Documents",

	".mp4":  "Videos",
	".mkv":  "Videos",
	".avi":  "Videos",
}

   for i := range files {

	category, exists := categories[files[i].Extension]

	if exists {
		files[i].Category = category
	} else {
		files[i].Category = "Others"
	}
}

return files

}