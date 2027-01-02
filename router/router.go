package router

import (
	"log"
	"net/http"
	"time"

	"github.com/ggtony233/random_image/process"

	"github.com/ggtony233/random_image/utils"
)

func Router() {

	RC := utils.InitRC()

	RC.ReadConfig(RC.RICPath)
	RC.LoadImagePath()
	RC.ReadOneFile()
	utils.Log("初始化文件读取完成")
	RC.StartAutoRefresh(10 * time.Minute)
	RC.RefreshFilelist(10 * time.Hour)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		utils.Log("一次请求" + utils.Name)
		process.RandomImage(w, r)
	})
	http.HandleFunc("/refresh", func(w http.ResponseWriter, r *http.Request) {
		// 调用刷新函数
		err := RC.ReadOneFile()
		if err != nil {
			log.Printf("%s", err.Error())
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		w.Write([]byte("刷新成功"))

	})
	http.HandleFunc("/dl", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Disposition", "attachment; filename="+utils.Name)
		process.RandomImage(w, r)
	})
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		panic(err)
	}
}
