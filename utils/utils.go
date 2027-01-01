package utils

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"gitee.com/ggtony/folder-scan/filescan"
	"gitee.com/ggtony/folder-scan/task"
	zs "github.com/ggtony233/RW_zstd/pkg/rwbyzstd"
)

func (RICO *RIConfig) WriteOut() {
	JByte, _ := json.Marshal(RICO)
	err := os.WriteFile(RICO.RICPath, JByte, 0644)
	// //err = os.WriteFile("config/RIConfig.json", []byte(`{"image_root_path":"/WindowsData/Windows Data/Picture/水淼Aqua 213套合集[48.9G]"}`), 0644)
	if err != nil {
		log.Printf("创建配置文件失败,异常:%s\n", err.Error())
		os.Exit(1)
	}
	log.Println("初始化配置文件")
}

// 获取json文件名(路径)
func (RICO *RIConfig) GetJsonPath() {
	if !IsExists(RICO.FileListDir) {
		err := os.MkdirAll(RICO.FileListDir, 0755)
		if err != nil {
			panic(err)
		}
	}
	//return "filelist/" + strings.ReplaceAll(configRead(), "/", "_") + ".json"
	//return strings.ReplaceAll("/app/images", "/", "_") + ".json"

	// safedir := strings.ReplaceAll(RICO.RootPath, string(os.PathSeparator), "_")
	// safedir = strings.ReplaceAll(safedir, ":", "_")
	// return filepath.Join(RICO.FileListLoction, safedir+".json")
	if RICO.FileListLoction == "" {
		hash := sha256.Sum256([]byte(RICO.RootPath))
		RICO.FileListLoction = filepath.Join(RICO.FileListDir, hex.EncodeToString(hash[:])+".json")
	}
}

// 生成json文件
func (RICO *RIConfig) GenJsonFile() {
	fpath := filepath.Clean(RICO.RootPath)
	//fpath := "/app/images

	RICO.GetJsonPath()
	var wg sync.WaitGroup
	log.Printf("开始扫描目录:%s\n", fpath)
	Root := filescan.New(fpath)
	filescan.Scan(&Root)
	MaxLine := make(chan struct{}, runtime.NumCPU())
	var result []byte
	var err error
	wg.Add(1)
	go task.Filefound(&Root, MaxLine, &wg)
	wg.Wait()
	filescan.Count = 0
	filescan.LongCount = 0
	flist := make([]filescan.FileMap, 100000)
	L := filescan.Field(&Root, flist, 100000, "Image", fpath)
	var outputfile struct {
		Files []filescan.FileMap `json:"filelist"`

		RootPath string `json:"rootpath"`
	}
	outputfile.Files = flist[:L]
	outputfile.RootPath = RICO.RootPath
	result, err = json.Marshal(outputfile)
	if err != nil {
		fmt.Printf("Map转化为byte数组失败,异常:%s\n", err)
		panic(err)
	}
	//添加后缀，避免大量更改
	RICO.FileListLoction += ".zst"
	CacheLock.Lock()
	defer CacheLock.Unlock()
	err = zs.Zsave(result, RICO.FileListLoction)
	//	err = os.WriteFile(RICO.FileListLoction, result, 0644)
	if err != nil {
		panic(err)
	}
}
func Log(s string) {
	log.Println(s + "\n")
}
func IsExists(path string) bool {
	_, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return false
		}
	}
	return true
}
