//go:build darwin
// +build darwin

package reboot

import (
	"fmt"
	"log"
	"os/exec"
)

type darwinRebooter struct{}

func init() {
	impl = &darwinRebooter{}
}

// macOS 系统重启实现
// shutdown -r now
func (r *darwinRebooter) Reboot() error {
	cmd := exec.Command("shutdown", "-r", "now")
	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("darwin reboot failed: %v, output: %s", err, string(output))
		return fmt.Errorf(string(output))
	}
	return nil
}
