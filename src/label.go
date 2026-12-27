package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"label/appendJSON"
	"os"
	"path/filepath"
)

const (
	reset  = "\x1b[0m"
	red    = "\x1b[31m"
	green  = "\x1b[32m"
	yellow = "\x1b[33m"
	bold   = "\x1b[1m"
)

func formatItemList(itemList []appendJSON.LabelData) {
	fmt.Print("Items with " + red + bold + os.Args[2] + reset + " (")
	fmt.Print(len(itemList))
	fmt.Print(" items):\n")

	for _, item := range itemList {
		fmt.Println("\"" + green + item.FileName + reset + "\" at: " + red + item.FilePath + reset)
	}
}

func checkForFile(filename string) bool {
	wd, _ := os.Getwd()
	items, _ := os.ReadDir(wd)
	for _, entry := range items {
		if entry.Name() == filename {
			return true
		} else {

		}
	}
	return false

}

func fetchFilePath(filename string) string {
	wd, _ := os.Getwd()
	path := filepath.Join(wd, filename)
	return path
}

func scanFor(labels []os.DirEntry, query string) bool {
	for _, entry := range labels {
		if entry.Name() == query+".json" {
			return true
		} else {

		}
	}
	return false
}

func main() {

	home, _ := os.UserHomeDir()
	dir := filepath.Join(home, "label", "labels")
	labels, _ := os.ReadDir(dir)
	args := os.Args

	switch args[1] {
	case "new":

		path := filepath.Join(dir, args[2]+".json")

		if scanFor(labels, args[2]) == true {
			fmt.Println("Label \"" + args[2] + "\" already exists")
		} else {
			os.Create(path)
		}
	case "slap":
		path := filepath.Join(dir, args[2]+".json")
		if scanFor(labels, args[2]) && checkForFile(args[3]) {
			f := appendJSON.LabelData{FileName: args[3], FilePath: fetchFilePath(args[3])}
			bitch := appendJSON.AppendToLabelFile(f, path)
			if bitch == 0 {
				fmt.Printf("Error: File \"%v\" already has label \"%v\"", args[3], args[2])
			} else {
				fmt.Printf("Added label \"%v\" to file \"%v\"", args[2], args[3])
			}
		} else {
			fmt.Printf("Error: Label %v doesn't exist", args[2])
		}
	case "rip":
		if len(args) < 4 {
			fmt.Println("Usage: label rip <Filename> <Labelname>")
			return
		}
		path := filepath.Join(dir, args[3]+".json")
		removed, err := appendJSON.RemoveFromLabelFile(fetchFilePath(args[2]), path)
		if errors.Is(err, os.ErrNotExist) {
			fmt.Printf("Error: Label %v doesn't exist\n", args[3])
		} else if err != nil {
			fmt.Println("Error:", err)
		} else if !removed {
			fmt.Printf("File \"%v\" doesn't have label \"%v\"\n", args[2], args[3])
		} else {
			fmt.Printf("Removed label \"%v\" from file \"%v\"\n", args[3], args[2])
		}
	case "check":
		rawJson, _ := os.ReadFile(filepath.Join(dir, args[2]+".json"))
		var items []appendJSON.LabelData
		json.Unmarshal(rawJson, &items)
		formatItemList(items)
	case "help":
		// fmt.Print("Label -- Written by: Louisa Alessa Otto (github: https://github.com/loulessthanthree/)\n==============================================================================\n\nUsage: label <option> <parameter1> [<parameter2>]\n\nOptions:\n> 'help'                        - Shows this help screen\n> 'new <Labelname>'             - Creates new label\n> 'slap <Labelname> <Filename>' - Puts an already existing label onto a file in your current working dir\n> 'check <Labelname>'           - Lists every item with specified label\n> 'rip <Filename> <Labelname>'  - Removes specified label from specified file\n> 'version'                     - Prints out the current 'Label' version\n> 'trash <Labelname>'           - Trashes specified label\n> 'inventory'                   - Outputs your whole inventory of labels\n")
		fmt.Print("Label -- Written by: Louisa Alessa Otto (github: https://github.com/loulessthanthree/)\n==============================================================================\n\n")
		fmt.Print("Usage: label <option> <parameter1> [<parameter2>]\n\nOptions:")
		fmt.Print("\n> 'help'                        - Shows this help screen")
		fmt.Print("\n> 'new <Labelname>'             - Creates new label")
		fmt.Print("\n> 'slap <Labelname> <Filename>' - Puts an already existing label onto a file in your current working dir")
		fmt.Print("\n> 'check <Labelname>'           - Lists every item with specified label")
		fmt.Print("\n> 'rip <Filename> <Labelname>'  - Removes specified label from specified file")
		fmt.Print("\n> 'version'                     - Prints out the current 'Label' version")
		fmt.Print("\n> 'trash <Labelname>'           - Trashes specified label")
		fmt.Print("\n> 'inventory'                   - Outputs your whole inventory of labels\n")

	case "version":
		fmt.Println("Label -- Written by: Louisa Alessa Otto (github: https://github.com/loulessthanthree/)\n==============================================================================\n\nVersion: Label@1.1.3")
	case "trash":
		if scanFor(labels, args[2]) {
			os.Remove(filepath.Join(dir, args[2]+".json"))
			fmt.Printf("Successfully trashed label \"%v\"", args[2])
		} else {
			fmt.Printf("Couldn't find label \"%v\"", args[2])
		}
	case "inventory":
		for _, item := range labels {
			rawJson, _ := os.ReadFile(filepath.Join(dir, item.Name()+".json"))
			var items []appendJSON.LabelData
			json.Unmarshal(rawJson, &items)
			fmt.Printf("Label \""+red+bold+"%v"+reset+"\"\n", item.Name())
		}
	}
}
