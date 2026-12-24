//go:build windows

package win

import (
	"fmt"
	"os/exec"
	"strconv"
)

const firewallRuleGroup = "PortProxy"

func firewallRuleName(id string) string { return firewallRuleGroup + "-" + id }

func AllowInboundTCP(ruleID string, port int) error {
	name := firewallRuleName(ruleID)
	_ = exec.Command("netsh", "advfirewall", "firewall", "delete", "rule", "name="+name).Run()
	cmd := exec.Command("netsh", "advfirewall", "firewall", "add", "rule",
		"name="+name,
		"group="+firewallRuleGroup,
		"dir=in", "action=allow", "protocol=TCP",
		"localport="+strconv.Itoa(port), "profile=any")
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("allow firewall port %d: %w (%s)", port, err, out)
	}
	return nil
}

func RemoveInboundTCP(ruleID string) error {
	cmd := exec.Command("netsh", "advfirewall", "firewall", "delete", "rule",
		"name="+firewallRuleName(ruleID))
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("remove firewall rule: %w (%s)", err, out)
	}
	return nil
}
