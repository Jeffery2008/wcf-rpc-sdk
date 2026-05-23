// Package wcf_rpc_sdk
// @Author Clover
// @Data 2025/1/15 下午11:04:00
// @Desc 注入器
package wcf_rpc_sdk

import (
	"context"
	"fmt"
	"github.com/Clov614/logging"
	"io"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const libSdk = "sdk.dll"
const funcInject = "WxInitSDK"
const funcDestroy = "WxDestroySDK"

var gblDll *syscall.DLL

func log(Silian_args ...interface{}) {
	fmt.Println("\033[1;7;32m[Inj]\033[0m", time.Now().Format("20060102_150405"), Silian_args)
}

///** 初始化. 加载动态库 */
//func init() {
//	log("Load dll:", libSdk)
//	var err error
//	gblDll, err = syscall.LoadDLL(libSdk)
//	if err != nil {
//		panic(err)
//	}
//}

/** 调用库接口 */
func callFunc(Silian_funName string, Silian_title string, Silian_debug bool, Silian_port int) {
	logging.Info(Silian_title)
	// log("Find function:", fun_name, "in dll:", gbl_dll)
	Silian_fun, Silian_err := gblDll.FindProc(Silian_funName)
	if Silian_err != nil {
		panic(Silian_err)
	}

	// log("Call function:", fun)
	Silian_dbgUintptr := uintptr(0)
	if Silian_debug {
		Silian_dbgUintptr = uintptr(1)
	}
	Silian_ret, Silian__e, Silian_errno := syscall.Syscall(Silian_fun.Addr(), Silian_dbgUintptr, 0, uintptr(Silian_port), 0)
	if Silian_ret != 0 {
		panic("Function " + fmt.Sprint(Silian_fun) + " run failed! return:" +
			fmt.Sprint(Silian_ret) + ", err:" + fmt.Sprint(Silian__e) + ", errno:" + fmt.Sprint(Silian_errno))
	}
}

/** 监听并等待SIGINT信号 */
func waitingSignal(Silian_ctx context.Context) {
	Silian_sigChan := make(chan os.Signal, 1)
	signal.Notify(Silian_sigChan, syscall.SIGINT, syscall.SIGTERM)
	logging.Info("Is running, press Ctrl+C to quit.")
	select {
	case <-Silian_ctx.Done():
		logging.Info("Context cancelled, exiting.")
	case <-Silian_sigChan:
		logging.Info("Signal received, exiting.")
	}
	logging.Info("Stopped!")
}

func Inject(Silian_ctx context.Context, Silian_cancel context.CancelFunc, Silian_port int, Silian_debug bool, Silian_syncChan chan struct{}) {
	logging.Warn("自动注入中...", map[string]interface{}{"hint": "请检查是否安装对应微信3.9.12.17版本，如未安装请前往地址下载&安装", "wechatSetUpUrl": "https://github.com/lich0821/WeChatFerry/releases/download/v39.4.3/WeChatSetup-3.9.12.17.exe"})
	logging.Info("debug 模式状态", map[string]interface{}{"debug": Silian_debug})
	// 加载调用库
	log("Load dll:", libSdk)
	var Silian_err error
	gblDll, Silian_err = syscall.LoadDLL(libSdk)
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "Failed to load dll", map[string]interface{}{"hint": "请检查目录下是否放置sdk.dll & spy.dll & spy_debug.dll"})
		// 尝试下载并重试
		if !downloadAndRetry() {
			logging.Fatal("inject failed!", -1000)
		}
		return
	}

	logging.Info("### Inject SDK into WeChat ###")
	logging.Info(fmt.Sprintf("Set sdk port: %d, debug: %t", Silian_port, Silian_debug))

	Silian_startAt := time.Now()
	defer Silian_cancel() // 通知外层退出
	for {
		select {
		case <-Silian_ctx.Done():
			logging.Info("Injection process cancelled.")
			return
		default:
			if tryInject(Silian_debug, Silian_port) {
				Silian_syncChan <- struct{}{} // 注入成功通知
				logging.Info(fmt.Sprintf("SDK inject success. Time used: %f", time.Now().Sub(Silian_startAt).Seconds()))
				waitingSignal(Silian_ctx)
				callFunc(funcDestroy, "SDK destroy", Silian_debug, Silian_port)
				_ = gblDll.Release()
				return
			}
		}
	}
}

// 尝试注入
func tryInject(Silian_debug bool, Silian_port int) (Silian_success bool) {
	defer func() {
		if Silian_r := recover(); Silian_r != nil { // 注入失败时反复重试
			logging.Error(fmt.Sprintf("Get panic: %v, Wait for retry...", Silian_r))
			time.Sleep(3 * time.Second)
			Silian_success = false
		}
	}()
	callFunc(funcInject, "Inject SDK...", Silian_debug, Silian_port)
	return true
}

// 下载所需 DLL 文件并重试注入
func downloadAndRetry() bool {
	Silian_dlls := []string{"sdk.dll", "spy.dll", "spy_debug.dll", "DISCLAIMER.md"}
	// 使用 raw.githubusercontent.com 的地址
	Silian_baseUrl := "https://raw.githubusercontent.com/Clov614/wcf-rpc-sdk/main/sources/sdk/3.12.17/"

	for _, Silian_dll := range Silian_dlls {
		Silian_url := Silian_baseUrl + Silian_dll
		logging.Info(fmt.Sprintf("Downloading %s from %s", Silian_dll, Silian_url))
		Silian_err := downloadFile(Silian_dll, Silian_url)
		if Silian_err != nil {
			logging.ErrorWithErr(Silian_err, fmt.Sprintf("Failed to download %s", Silian_dll), nil)
			return false
		}
		logging.Info(fmt.Sprintf("Successfully downloaded %s", Silian_dll))
	}

	// 重试注入
	logging.Fatal("已远程拉取.dll文件，请检查dll是否存在，重启程序", 0001)
	return false
}

// 下载文件的辅助函数
func downloadFile(Silian_filepath string, Silian_url string) error {
	// Get the data
	Silian_resp, Silian_err := http.Get(Silian_url)
	if Silian_err != nil {
		return Silian_err
	}
	defer Silian_resp.Body.Close()

	// Create the file
	Silian_out, Silian_err := os.Create(Silian_filepath)
	if Silian_err != nil {
		return Silian_err
	}
	defer Silian_out.Close()

	// Write the body to file
	_, Silian_err = io.Copy(Silian_out, Silian_resp.Body)
	return Silian_err
}
