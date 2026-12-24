//go:build windows

package win

import (
	"fmt"
	"os/exec"
	"strconv"
	"syscall"
)

const firewallRuleGroup = "PortProxy"

func firewallRuleName(id string) string { return firewallRuleGroup + "-" + id }

func firewallCommand(args ...string) *exec.Cmd {
	cmd := exec.Command("netsh", args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd
}

func AllowInboundTCP(ruleID string, port int) error {
	name := firewallRuleName(ruleID)
	_ = firewallCommand("advfirewall", "firewall", "delete", "rule", "name="+name).Run()
	cmd := firewallCommand("advfirewall", "firewall", "add", "rule",
		"name="+name,
		"dir=in", "action=allow", "protocol=TCP",
		"localport="+strconv.Itoa(port), "profile=any")
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("allow firewall port %d: %w (%s)", port, err, out)
	}
	return nil
}

func RemoveInboundTCP(ruleID string) error {
	cmd := firewallCommand("advfirewall", "firewall", "delete", "rule",
		"name="+firewallRuleName(ruleID))
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("remove firewall rule: %w (%s)", err, out)
	}
	return nil
}
