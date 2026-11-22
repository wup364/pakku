// SPDX-License-Identifier: MIT
// Copyright (C) 2019 WuPeng <wup364@outlook.com>.

// 入口包

package pakku

import (
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"sync"

	"github.com/wup364/pakku/internal/mloader"
	"github.com/wup364/pakku/internal/modules/appcache"
	"github.com/wup364/pakku/internal/modules/appconfig"
	"github.com/wup364/pakku/internal/modules/appevent"
	"github.com/wup364/pakku/internal/modules/appservice"
	"github.com/wup364/pakku/internal/modules/appstaticpage"
	"github.com/wup364/pakku/ipakku"
	"github.com/wup364/pakku/pkg/fileutil"
	"github.com/wup364/pakku/pkg/logs"
	"github.com/wup364/pakku/pkg/reflectutil"
)

// NewApplication 新建应用加载器
func NewApplication(name string) ipakku.ApplicationBootBuilder {
	boot := &ApplicationBootBuilder{
		locker:  new(sync.Mutex),
		modules: make([]ipakku.Module, 0),
		loader:  mloader.NewDefault(name),
	}
	//
	boot.mevent = &ModuleEventBuilder{boot: boot}
	boot.pkModules = &PakkuModuleBuilder{boot: boot}
	boot.csModules = &CustomModuleBuilder{boot: boot}
	boot.pkconf = &PakkuConfigureBuilder{
		boot:       boot,
		showBanner: true,
	}
	return boot
}

// bannerPlaceholderPattern banner中变量占位符 ${key}
var bannerPlaceholderPattern = regexp.MustCompile(`\$\{([^}]+)\}`)

// ApplicationBootBuilder 程序启动引导
type ApplicationBootBuilder struct {
	locker    *sync.Mutex
	modules   []ipakku.Module
	loader    ipakku.Loader
	mevent    *ModuleEventBuilder
	pkModules *PakkuModuleBuilder
	csModules *CustomModuleBuilder
	pkconf    *PakkuConfigureBuilder
	pakapp    ipakku.PakkuApplication
}

// PakkuConfigure 应用配置操作
func (boot *ApplicationBootBuilder) PakkuConfigure() ipakku.PakkuConfigure {
	return boot.pkconf
}

// PakkuModules 默认模块启用操作
func (boot *ApplicationBootBuilder) PakkuModules() ipakku.PakkuModuleBuilder {
	return boot.pkModules
}

// CustomModules 自定义模块操作
func (boot *ApplicationBootBuilder) CustomModules() ipakku.CustomModuleBuilder {
	return boot.csModules
}

// ModuleEvents 模块事件监听器
func (boot *ApplicationBootBuilder) ModuleEvents() ipakku.ModuleEventBuilder {
	return boot.mevent
}

// Application 获取Application实例
func (boot *ApplicationBootBuilder) Application() ipakku.PakkuApplication {
	if boot.pakapp != nil {
		return boot.pakapp
	}

	return &PakkuApplication{
		Application: boot.loader.GetApplication(),
	}
}

// BootStart 启动程序&加载模块
func (boot *ApplicationBootBuilder) BootStart() ipakku.PakkuApplication {
	boot.locker.Lock()
	defer boot.locker.Unlock()

	if boot.pakapp != nil {
		return boot.pakapp
	}

	if boot.pkconf.showBanner {
		boot.printBanner()

	} else {

		cwd, _ := os.Getwd()
		instanceID := strings.ToUpper(boot.loader.GetInstanceID())
		name := boot.loader.GetParam(ipakku.PARAMS_KEY_APPNAME).ToString(ipakku.DEFT_VAL_APPNAME)
		fmt.Printf("pid: %d\r\n", os.Getpid())
		fmt.Printf("name: %s\r\n", name)
		fmt.Printf("instance: %s\r\n", instanceID)
		fmt.Printf("cwd: %s\r\n\r\n", cwd)
	}

	boot.loader.Loads(boot.modules...)

	boot.pakapp = &PakkuApplication{
		Application: boot.loader.GetApplication(),
	}

	return boot.pakapp
}

// addModule 加载模块
func (boot *ApplicationBootBuilder) addModule(mt ipakku.Module) {
	if !boot.modulesIsExist(mt) {
		boot.modules = append(boot.modules, mt)
	}
}

// addModules 加载模块
func (boot *ApplicationBootBuilder) addModules(mts ...ipakku.Module) {
	for i := 0; i < len(mts); i++ {
		if !boot.modulesIsExist(mts[i]) {
			boot.modules = append(boot.modules, mts[i])
		}
	}
}

// modulesIsExist 是否已经添加过了
func (boot *ApplicationBootBuilder) modulesIsExist(mt ipakku.Module) bool {
	if len(boot.modules) == 0 {
		return false
	}
	for i := 0; i < len(boot.modules); i++ {
		if boot.getModuleName(boot.modules[i]) == boot.getModuleName(mt) {
			return true
		}
	}
	return false
}

// getModuleName 获取模块名字(ID)
func (boot *ApplicationBootBuilder) getModuleName(mt ipakku.Module) string {
	if moduleName := mt.AsModule().Name; len(moduleName) == 0 {
		if mtype := reflectutil.GetNotPtrRefType(mt); nil == mtype {
			panic(fmt.Errorf("unable to obtain this object type: %T", mt))
		} else {
			return mtype.Name()
		}
	} else {
		return moduleName
	}
}

// resolveBannerPlaceholders 解析banner文本中的变量占位符${key}, 通过loader.GetParam(key)获取值进行替换
// app.name 未设置时使用默认值, 实例内置变量(pid/cwd)取运行时值, 其他参数不存在时保留占位符原文
func (boot *ApplicationBootBuilder) resolveBannerPlaceholders(banner string) string {
	return bannerPlaceholderPattern.ReplaceAllStringFunc(banner, func(placeholder string) string {
		key := placeholder[2 : len(placeholder)-1]
		switch key {
		case "pid":
			return fmt.Sprintf("%d", os.Getpid())
		case "cwd":
			if cwd, err := os.Getwd(); nil == err {
				return cwd
			}
			return placeholder
		default:
			if val := boot.loader.GetParam(key); !val.IsNill() {
				if str := val.ToString(""); len(str) > 0 {
					return str
				}
			}
			return placeholder
		}
	})
}

// printBanner 打印一些特殊记号
func (boot *ApplicationBootBuilder) printBanner() {

	// 优先尝试读取应用名称对应的banner文件
	bannerPath := "banner.txt"
	if !fileutil.IsFile(bannerPath) {
		name := boot.loader.GetParam(ipakku.PARAMS_KEY_APPNAME).ToString(ipakku.DEFT_VAL_APPNAME)
		bannerPath = name + "-banner.txt"
	}

	// 如果不存在, 则尝试读取默认banner.txt文件
	if fileutil.IsFile(bannerPath) {
		if banner, err := fileutil.ReadFileAsText(bannerPath); nil != err {
			logs.Error(err)
		} else {
			// 解析banner中的变量占位符${key}后输出
			fmt.Println(boot.resolveBannerPlaceholders(banner))
		}
		return
	}

	// 如果两个文件都不存在, 则生成默认banner并写入banner.txt
	banner := "" +
		"                 _      _            \r\n" +
		" _ __     __ _  | | __ | | __  _   _ \r\n" +
		"| '_ \\   / _` | | |/ / | |/ / | | | |\r\n" +
		"| |_) | | (_| | |   <  |   <  | |_| |\r\n" +
		"| .__/   \\__,_| |_|\\_\\ |_|\\_\\  \\__,_|\r\n" +
		"|_|   \r\n" +
		"pid: ${pid}\r\n" +
		"name: ${app.name}\r\n" +
		"instance: ${app.instance-id}\r\n" +
		"cwd: ${cwd}\r\n"

	if err := fileutil.WriteTextFile(bannerPath, banner); nil != err {
		logs.Error(err)
	} else {
		// 解析banner中的变量占位符${key}后输出
		fmt.Println(boot.resolveBannerPlaceholders(banner))
	}
}

// PakkuApplication 应用实例
type PakkuApplication struct {
	ipakku.Application
	pakgter ipakku.PakkuModulesGetter
}

// PakkuModules 获取默认携带的模块
func (pa *PakkuApplication) PakkuModules() ipakku.PakkuModulesGetter {
	if pa.pakgter == nil {
		pa.pakgter = &PakkuModulesGetter{app: pa.Application}
	}
	return pa.pakgter
}

// PakkuConfigureBuilder 应用配置
type PakkuConfigureBuilder struct {
	boot       *ApplicationBootBuilder
	showBanner bool
}

// SetLoggerOutput 设置日志输出方式
func (pkcf *PakkuConfigureBuilder) SetLoggerOutput(w io.Writer) ipakku.PakkuConfigure {
	logs.SetOutput(w)
	return pkcf
}

// SetLoggerLevel 设置日志输出级别 NONE DEBUG INFO ERROR
func (pkcf *PakkuConfigureBuilder) SetLoggerLevel(lv logs.LoggerLeve) ipakku.PakkuConfigure {
	logs.SetLoggerLevel(lv)
	return pkcf
}

// DisableBanner 禁止Banner输出
func (pkcf *PakkuConfigureBuilder) DisableBanner() ipakku.PakkuConfigure {
	pkcf.showBanner = false
	return pkcf
}

// PakkuModules 默认携带的模块
func (pkcf *PakkuConfigureBuilder) PakkuModules() ipakku.PakkuModuleBuilder {
	return pkcf.boot.pkModules
}

// PakkuModules 默认携带的模块
func (pkcf *PakkuConfigureBuilder) CustomModules() ipakku.CustomModuleBuilder {
	return pkcf.boot.csModules
}

// PakkuModuleBuilder 默认携带模块构造器
type PakkuModuleBuilder struct {
	boot *ApplicationBootBuilder
}

// EnableAppConfig 启用配置模块
func (pkm *PakkuModuleBuilder) EnableAppConfig() ipakku.PakkuModuleBuilder {
	pkm.boot.addModule(new(appconfig.AppConfig))
	return pkm
}

// EnableAppCache 启用缓存模块
func (pkm *PakkuModuleBuilder) EnableAppCache() ipakku.PakkuModuleBuilder {
	pkm.boot.addModule(new(appcache.AppCache))
	return pkm
}

// EnableAppEvent 启用事件模块
func (pkm *PakkuModuleBuilder) EnableAppEvent() ipakku.PakkuModuleBuilder {
	pkm.boot.addModule(new(appevent.AppEvent))
	return pkm
}

// EnableAppService 启用网络服务[WEB|RPC]模块
func (pkm *PakkuModuleBuilder) EnableAppService() ipakku.PakkuModuleBuilder {
	pkm.boot.addModule(new(appservice.AppService))
	return pkm
}

// EnableAppStaticPage 启用静态页面模块, 依赖 AppService 模块
func (pkm *PakkuModuleBuilder) EnableAppStaticPage() ipakku.PakkuModuleBuilder {
	pkm.EnableAppService()
	pkm.boot.addModules(new(appstaticpage.StaticPageLoader))
	return pkm
}

// PakkuModules 默认携带的模块
func (pkm *PakkuModuleBuilder) CustomModules() ipakku.CustomModuleBuilder {
	return pkm.boot.csModules
}

// ModuleEvents 模块事件监听器
func (pkm *PakkuModuleBuilder) ModuleEvents() ipakku.ModuleEventBuilder {
	return pkm.boot.mevent
}

// BootStart 启动程序&加载模块
func (pkm *PakkuModuleBuilder) BootStart() ipakku.PakkuApplication {
	return pkm.boot.BootStart()
}

// PakkuModulesGetter 获取默认携带的模块
type PakkuModulesGetter struct {
	app ipakku.Application
}

// GetAppConfig 获得配置模块
func (pg *PakkuModulesGetter) GetAppConfig() ipakku.AppConfig {
	var result ipakku.AppConfig
	if err := pg.app.Modules().GetModules(&result); nil != err {
		return nil
	}
	return result
}

// GetAppCache 获得缓存模块
func (pg *PakkuModulesGetter) GetAppCache() ipakku.AppCache {
	var result ipakku.AppCache
	if err := pg.app.Modules().GetModules(&result); nil != err {
		return nil
	}
	return result
}

// GetAppEvent 获得事件模块
func (pg *PakkuModulesGetter) GetAppEvent() ipakku.AppEvent {
	var result ipakku.AppEvent
	if err := pg.app.Modules().GetModules(&result); nil != err {
		return nil
	}
	return result
}

// GetAppService 获得网络服务[WEB|RPC]模块
func (pg *PakkuModulesGetter) GetAppService() ipakku.AppService {
	var result ipakku.AppService
	if err := pg.app.Modules().GetModules(&result); nil != err {
		return nil
	}
	return result
}

// CustomModuleBuilder 自定义模块构造器
type CustomModuleBuilder struct {
	boot *ApplicationBootBuilder
}

// AddModule 加载模块
func (cms *CustomModuleBuilder) AddModule(mt ipakku.Module) ipakku.CustomModuleBuilder {
	cms.boot.addModule(mt)
	return cms
}

// AddModules 加载模块
func (cms *CustomModuleBuilder) AddModules(mts ...ipakku.Module) ipakku.CustomModuleBuilder {
	cms.boot.addModules(mts...)
	return cms
}

// ModuleEvents 模块事件监听器
func (csm *CustomModuleBuilder) ModuleEvents() ipakku.ModuleEventBuilder {
	return csm.boot.mevent
}

// BootStart 启动程序&加载模块
func (csm *CustomModuleBuilder) BootStart() ipakku.PakkuApplication {
	return csm.boot.BootStart()
}

// ModuleEventBuilder 模块事件监听器
type ModuleEventBuilder struct {
	boot *ApplicationBootBuilder
}

// Listen 监听模块生命周期事件
func (meb ModuleEventBuilder) Listen(name string, event ipakku.ModuleEvent, val ipakku.OnModuleEvent) ipakku.ModuleEventBuilder {
	meb.boot.Application().Modules().OnModuleEvent(name, event, val)
	return meb
}

// BootStart 加载&启动程序
func (meb ModuleEventBuilder) BootStart() ipakku.PakkuApplication {
	return meb.boot.BootStart()
}
