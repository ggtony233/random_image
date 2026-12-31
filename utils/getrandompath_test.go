package utils

import (
	"encoding/json"
	"os"
	"testing"
)

func TestGenFileName(t *testing.T) {

	filename := GenFileName("/a/b/c/d/f/e/g.xxx")
	t.Log(filename)
	if filename != "eg.xxx" {
		t.Error("GenFileName error")
	}
}
func TestReadOneFile(t *testing.T) {
	RIC := InitRC()
	RIC.GetJsonPath()
	RIC.RootPath = "/home/ggtony/ShareLibrar/Images"
	RIC.WriteOut()
	jsondata, _ := os.ReadFile(RIC.FileListLoction)
	FileList := TrueFilelist{
		RootPath: "",
		Files:    nil,
	}
	json.Unmarshal(jsondata, &FileList)
	data, _ := json.Marshal(FileList)
	os.WriteFile(RIC.FileListLoction, data, 0644)
	err := RIC.ReadOneFile()
	if err != nil {
		t.Error(err)
	}

}
