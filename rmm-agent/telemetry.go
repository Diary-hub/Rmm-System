package main

import (
	"fmt"
	"net"
	"runtime"
	"strings"
	"time"

	"github.com/denisbrodbeck/machineid"
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/mem"
)

// DeviceInfo matches our new Backend Database structure
type DeviceInfo struct {
	UUID         string `json:"uuid"`
	Hostname     string `json:"hostname"`
	OSType       string `json:"os_type"`
	OSVersion    string `json:"os_version"`
	Platform     string `json:"platform"`
	Architecture string `json:"architecture"`
	LastBootTime string `json:"last_boot_time"`
	CPUName      string `json:"cpu_name"`
	CPUCores     string `json:"cpu_cores"`
	RAM          string `json:"ram"`
	Disk         string `json:"disk"`
	IPAddress    string `json:"ip_address"`
	MACAddress   string `json:"mac_address"`
	AgentVer     string `json:"agent_ver"`
}

func GetTelemetry() DeviceInfo {
	// 1. UUID
	uuid, err := machineid.ID()
	if err != nil {
		uuid = "unknown-uuid"
	}

	// 2. Host and OS Info
	hostStat, _ := host.Info()
	bootTime := time.Unix(int64(hostStat.BootTime), 0).Format(time.RFC3339)

	// 3. CPU Info
	cpuStat, _ := cpu.Info()
	cpuName := "Unknown CPU"
	cpuCores := fmt.Sprintf("%d Cores", runtime.NumCPU())
	if len(cpuStat) > 0 {
		cpuName = cpuStat[0].ModelName
	}

	// 4. Memory (RAM)
	memStat, _ := mem.VirtualMemory()
	ramStr := fmt.Sprintf("%.1f GB", float64(memStat.Total)/(1024*1024*1024))

	// 5. Disk Info (Checks the root drive)
	diskPath := "/"
	if runtime.GOOS == "windows" {
		diskPath = "C:\\"
	}
	diskStat, _ := disk.Usage(diskPath)
	diskStr := fmt.Sprintf("%.1f GB", float64(diskStat.Total)/(1024*1024*1024))

	// 6. Network
	ip, mac := getNetworkInfo()

	return DeviceInfo{
		UUID:         uuid,
		Hostname:     hostStat.Hostname,
		OSType:       runtime.GOOS,
		OSVersion:    hostStat.PlatformVersion,
		Platform:     hostStat.Platform,
		Architecture: hostStat.KernelArch,
		LastBootTime: bootTime,
		CPUName:      cpuName,
		CPUCores:     cpuCores,
		RAM:          ramStr,
		Disk:         diskStr,
		IPAddress:    ip,
		MACAddress:   mac,
		AgentVer:     "1.0.0",
	}
}

// getNetworkInfo remains the same...
func getNetworkInfo() (string, string) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return "", ""
	}

	var validIPs []string
	var validMACs []string

	for _, i := range interfaces {
		// 1. Skip loopback and disconnected adapters
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 {
			continue
		}

		// 2. Filter out common virtual / VPN adapters
		name := strings.ToLower(i.Name)
		if strings.Contains(name, "virtual") ||
			strings.Contains(name, "vmware") ||
			strings.Contains(name, "vbox") ||
			strings.Contains(name, "vethernet") ||
			strings.Contains(name, "tailscale") ||
			strings.Contains(name, "zerotier") {
			continue
		}

		// 3. Grab the IPv4 addresses
		addrs, _ := i.Addrs()
		for _, addr := range addrs {
			if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
				if ipnet.IP.To4() != nil {
					validIPs = append(validIPs, ipnet.IP.String())

					// Only add MAC if it's not empty
					if mac := i.HardwareAddr.String(); mac != "" {
						validMACs = append(validMACs, mac)
					}
				}
			}
		}
	}

	// Join them with a comma (e.g., "192.168.1.5, 10.0.0.2")
	return strings.Join(validIPs, ", "), strings.Join(validMACs, ", ")
}
