package main

import (
	"fmt"
)

func main() {
	directory := "/Users/boogy/Desktop/logtest/"
	err := FolderWipe(directory)
	if err != nil {
		fmt.Print("invalid folder", err)
	} else {
		fmt.Print("folder has been successfully wiped")
	}
}
