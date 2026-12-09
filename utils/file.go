package utils

import "os"

func ReadList(fileName string) string {
	if fileData, err := os.ReadFile(fileName); err != nil {
		panic("COuldn't read file " + fileName + ", err " + err.Error())
	} else {
		return string(fileData)
	}

}
