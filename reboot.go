package reboot

import (
	"errors"
	"runtime"
)

// 定义内部重启函数接口,以便分平台实现和统一调用
type rebooter interface {
	Reboot() error
}

var impl rebooter

// Reboot 公共入口函数 兜底实现
// 兜底实现+不支持的平台调用时候返回此错误
func Reboot() error {
	if impl == nil {
		return errors.New("unsupported operating system: " + runtime.GOOS)
	}

	return impl.Reboot()
}

// IsSupported 判断本库是否实现了当前操作系统的重启功能
// 返回true：本库支持该平台；
// 返回false：本库未实现该平台的重启功能，调用Reboot函数会返回错误提示不支持该平台
func IsSupported() bool {
	return impl != nil
}
