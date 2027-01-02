package utils

import (
	"encoding/json"
	"errors"
	"log"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"gitee.com/ggtony/folder-scan/filescan"
	zs "github.com/ggtony233/RW_zstd/pkg/rwbyzstd"
)

var ImageData []byte
var Type string
var Name string
var CacheLock sync.RWMutex
var FileList TrueFilelist

type Myfile struct {
	filescan.FileMap
}
type TrueFilelist struct {
	RootPath string   `json:"rootpath"`
	Files    []Myfile `json:"filelist"`
}
type RIConfig struct {
	RootPath        string `json:"image_root_path"` //图片的根目录
	RICPath         string //用于保存配置文件，目前包含扫描的根目录，后续会增加，文件列表//通过环境变量设置
	FileListLoction string `json:"filelist_path"` //文件列表的路径
	FileListDir     string //文件列表父路径
}

// 通过环境变量初始化得到配置，较为关键的是Ipath，扫描图片的根目录,其余你可以运行后看看
// 所有变量分别为RICPATH:设置文件路径，IPATH：扫描图片的根目录，FLIST_DIR:扫描结果储存的位置，当然，你可以手动指定这几个变量的值，或者重新实现它
func InitRC() *RIConfig {
	configpath := os.Getenv("RICPATH")

	if configpath == "" {

		configpath = "config/RIConfig.json"
		log.Printf("环境变量RICONFIG未设置,回退为默认位置%s", configpath)
	}
	//遵循环境变量

	iamgerootpath := os.Getenv("IPATH")
	filelistdir := os.Getenv("FLIST_DIR")

	if iamgerootpath == "" {
		iamgerootpath = "/app/images"
		log.Printf("环境变量IPath未设置,回退为默认位置%s", iamgerootpath)
	}

	if filelistdir == "" {
		filelistdir = "filelist"
		log.Printf("环境变量FLIST_DIR未设置,回退为默认位置%s", filelistdir)
	}
	RIC := &RIConfig{
		RootPath:    iamgerootpath,
		RICPath:     configpath,
		FileListDir: filelistdir,
	}
	_, err := os.Stat(configpath)
	if os.IsNotExist(err) {

		tmp := filepath.Dir(configpath)

		if !IsExists(tmp) {
			err1 := os.MkdirAll(tmp, 0755)
			log.Printf("配置文件不存在,创建配置文件目录%s", tmp)
			if err1 != nil {
				log.Printf("创建配置文件目录失败,异常:%s\n", err1.Error())
				os.Exit(1)
			}

		}
		RIC.WriteOut()
	}
	return RIC
}

// 读取本地存储文件
func (RICO *RIConfig) ReadConfig(RICpath string) {

	jconfig, err := os.ReadFile(RICpath)
	if err != nil {
		log.Fatal(err.Error())
	}
	err = json.Unmarshal(jconfig, RICO)
	log.Printf("测试-%v", RICO)
	if err != nil {
		log.Fatal(err.Error())
	}

}
func (RICO *RIConfig) LoadImagePath() {
	//读取json文件
	CacheLock.Lock()
	//获取文件列表位置
	RICO.GetJsonPath()

	jsonfile, _ := zs.ZLoad(RICO.FileListLoction)
	CacheLock.Unlock()
	if jsonfile == nil {
		RICO.GenJsonFile()
		jsonfile, _ = zs.ZLoad(RICO.FileListLoction)

		//generate json file
		//		utils.GenJsonFile()
		//		jsonfile, _ = os.ReadFile(jsonlocation)
	}

	err := json.Unmarshal(jsonfile, &FileList)
	if err != nil || len(FileList.Files) == 0 {
		panic(err)
	}
	//	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	//return FileList.RootPath + FileList.Files[r.Intn(len(FileList.Files))].Path
	//如果每天只展示一张图片，则直接读取json文件，否则运行json生成函数，并写入json文件
	//读取json文件，返回图片路径

}
func (RICO *RIConfig) RandomImagePath() string {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	return FileList.RootPath + FileList.Files[r.Intn(len(FileList.Files))].Path
}
func (RICO *RIConfig) ReadOneFile() error {

	Ipath := RICO.RandomImagePath()
	if Ipath == "null" {
		return errors.New("图片列表为空,请检查json文件是否存在或是否正确")

	}
	Log("读取图片...")
	data, err := os.ReadFile(Ipath)
	if err != nil {
		return err
	}
	Name = GenFileName(Ipath)
	Log("图片" + Name + "读取成功")
	CacheLock.Lock()
	defer CacheLock.Unlock()

	Type = http.DetectContentType(data)
	ImageData = data
	return nil
}
func GenFileName(s string) string {
	FileName := strings.Split(s, "/")
	return FileName[len(FileName)-2] + FileName[len(FileName)-1]
}
func GetFile() ([]byte, string, string) {
	CacheLock.RLock()
	defer CacheLock.RUnlock()
	return ImageData, Type, Name
}

// StartAutoRefresh 启动定时缓存刷新
func (RICO *RIConfig) StartAutoRefresh(interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		for range ticker.C {
			if err := RICO.ReadOneFile(); err != nil {
				os.Stdout.WriteString("缓存刷新失败：" + err.Error())
			}
		}
	}()
}
func (RICO *RIConfig) RefreshFilelist(interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		for range ticker.C {
			os.Stdout.WriteString("刷新图片列表...")
			RICO.GenJsonFile()
			RICO.LoadImagePath()
			os.Stdout.WriteString("图片列表已刷新")
		}
	}()
}
