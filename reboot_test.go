package reboot

import (
	"os"
	"testing"
)

// 保存原始的impl（测试前的真实值）
var originalImpl rebooter

func TestMain(m *testing.M) {
	// 测试开始前，保存macOS初始化后的impl
	originalImpl = impl
	os.Exit(m.Run())
}

// TestIsSupported 测试本库对不同平台的支持性检测
func TestIsSupported(t *testing.T) {
	// 表驱动测试:直接赋值impl模拟不同平台支持状态
	tests := []struct {
		name string
		impl rebooter
		want bool
	}{
		{
			name: "支持Darwin平台",
			impl: &darwinRebooter{},
			want: true,
		},
		// {
		// 	name: "支持Linux平台",
		// 	impl: &linuxRebooter{},
		// 	want: true,
		// },
		// {
		// 	name: "支持Windows平台",
		// 	impl: &windowsRebooter{},
		// 	want: true,
		// },
		{
			name: "未实现的平台",
			impl: nil,
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 先备份当前impl，测试后恢复
			backupImpl := impl
			defer func() { impl = backupImpl }()
			// 这里直接修改的是全局的impl
			impl = tt.impl
			if got := IsSupported(); got != tt.want {
				t.Errorf("IsSupported() = %v, want %v", got, tt.want)
			}
		})
	}
}

// 由于重启会中断测试,暂时通过实际执行重启来进行真实测试...
func TestReboot(t *testing.T) {
	err := Reboot()
	if err != nil {
		t.Errorf("Reboot() error = %v", err)
	}
}
