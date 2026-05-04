package system

import (
	"net"
	"os"
	"os/user"
	"runtime"

	"github.com/sentinelforge/edr-agent/internal/models"
	"github.com/shirou/gopsutil/v4/host"
)

func Collect(agentVersion string) models.SystemInfo {
	hostname, _ := os.Hostname()
	currentUser, _ := user.Current()
	username := ""
	if currentUser != nil {
		username = currentUser.Username
	}

	osVersion := runtime.GOOS
	if h, err := host.Info(); err == nil {
		osVersion = h.Platform + " " + h.PlatformVersion + " " + h.KernelVersion
	}

	nics := collectNICs()
	primaryIP := ""
	primaryMAC := ""
	for _, nic := range nics {
		if primaryIP == "" && len(nic.Addresses) > 0 {
			primaryIP = nic.Addresses[0]
			primaryMAC = nic.MACAddress
			break
		}
	}

	return models.SystemInfo{
		Hostname:     hostname,
		Username:     username,
		OSVersion:    osVersion,
		IPAddress:    primaryIP,
		MACAddress:   primaryMAC,
		AgentVersion: agentVersion,
		Interfaces:   nics,
	}
}

func collectNICs() []models.NIC {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil
	}

	result := make([]models.NIC, 0, len(interfaces))
	for _, iface := range interfaces {
		if iface.Flags&net.FlagLoopback != 0 || iface.Flags&net.FlagUp == 0 {
			continue
		}
		addrs, _ := iface.Addrs()
		nic := models.NIC{Name: iface.Name, MACAddress: iface.HardwareAddr.String()}
		for _, addr := range addrs {
			ip, _, err := net.ParseCIDR(addr.String())
			if err == nil && ip != nil && !ip.IsLoopback() {
				nic.Addresses = append(nic.Addresses, ip.String())
			}
		}
		if len(nic.Addresses) > 0 || nic.MACAddress != "" {
			result = append(result, nic)
		}
	}
	return result
}
