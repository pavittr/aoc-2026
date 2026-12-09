package utils

import "os"

func ReadFile(fileName string) string {
	if fileData, err := os.ReadFile(fileName); err != nil {
		panic("Couldn't read file " + fileName + ", err " + err.Error())
	} else {
		return string(fileData)
	}

}
