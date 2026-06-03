package models

import "time"

type FileInfo struct {
	FileName string
	Path string
	Extension string
	Size int64
	Modifiedtime time.Time
    Category string 

}