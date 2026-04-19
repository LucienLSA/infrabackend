package main

import (
	"flag"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"aidoc-backend/internal/app"
	"aidoc-backend/internal/pkg/config"
	"aidoc-backend/internal/pkg/database"
	"aidoc-backend/internal/pkg/migrator"
	repoauth "aidoc-backend/internal/repo/auth"
	connRepo "aidoc-backend/internal/repo/connection"
	cpuRepo "aidoc-backend/internal/repo/cpu"
	gpuRepo "aidoc-backend/internal/repo/cpu" // Using CPU repo for GPU models too since they're unified
	envRepo "aidoc-backend/internal/repo/envcheck"
	slRepo "aidoc-backend/internal/repo/serverlist"
	swRepo "aidoc-backend/internal/repo/software/softwarerepo"
	storageRepo "aidoc-backend/internal/repo/storage"
	tasksRepo "aidoc-backend/internal/repo/tasks"

	"gorm.io/datatypes"
)

func main() {
	modules := flag.String("modules", "", "modules: users,software,tasks,gpu,cpu,storage,serverlist,envcheck,connection or all")
	count := flag.Int("count", 50, "records per table")
	drop := flag.Bool("drop", false, "delete existing rows before seeding")
	dry := flag.Bool("dry-run", false, "print plan only")
	flag.Parse()

	cfg := config.MustLoad("")
	dbClient, err := database.NewClient(cfg.Database)
	if err != nil {
		panic(err)
	}
	defer dbClient.Close()

	_ = &app.Context{Config: cfg, DB: dbClient, Log: nil, Auth: nil}
	if err := migrator.ApplyAll(dbClient.DB(), cfg); err != nil {
		panic(err)
	}

	mset := parseModules(*modules)
	if *dry {
		fmt.Printf("modules=%v count=%d drop=%v\n", mset, *count, *drop)
		return
	}
	if contains(mset, "users") || containsAll(mset) {
		if *drop {
			dbClient.DB().Exec("DELETE FROM auth_account_groups")
			dbClient.DB().Exec("DELETE FROM auth_groups")
			dbClient.DB().Exec("DELETE FROM auth_info")
		}
		seedUsers(dbClient, cfg)
	}
	if contains(mset, "software") || containsAll(mset) {
		if *drop {
			dbClient.DB().Exec("DELETE FROM software_packages")
		}
		seedSoftware(dbClient, *count)
	}
	if contains(mset, "tasks") || containsAll(mset) {
		if *drop {
			dbClient.DB().Exec("DELETE FROM tasks")
		}
		seedTasks(dbClient, *count)
	}
	var gpuItems []gpuRepo.ServerModel
	var cpuItems []cpuRepo.ServerModel
	var stgItems []storageRepo.StorageServerModel
	if contains(mset, "gpu") || containsAll(mset) {
		if *drop {
			dbClient.DB().Exec("DELETE FROM gpu_servers")
		}
		gpuItems = seedGPU(dbClient, *count)
	}
	if contains(mset, "cpu") || containsAll(mset) {
		if *drop {
			dbClient.DB().Exec("DELETE FROM cpu_servers")
		}
		cpuItems = seedCPU(dbClient, *count)
	}
	if contains(mset, "storage") || containsAll(mset) {
		if *drop {
			dbClient.DB().Exec("DELETE FROM storage_servers")
		}
		stgItems = seedStorage(dbClient, *count)
	}
	if *drop && (len(gpuItems) > 0 || len(cpuItems) > 0 || len(stgItems) > 0 || contains(mset, "serverlist") || containsAll(mset)) {
		dbClient.DB().Exec("DELETE FROM device_info")
	}
	if len(gpuItems)+len(cpuItems)+len(stgItems) > 0 {
		seedDeviceInfoAligned(dbClient, gpuItems, cpuItems, stgItems)
	} else if contains(mset, "serverlist") || containsAll(mset) {
		seedDeviceInfoFromDB(dbClient)
	}
	if contains(mset, "connection") || containsAll(mset) {
		if *drop {
			dbClient.DB().Exec("DELETE FROM connection_info")
			dbClient.DB().Exec("DELETE FROM port_info")
			dbClient.DB().Exec("DELETE FROM cable_info")
		}
		seedConnection(dbClient, *count)
	}
	if contains(mset, "envcheck") || containsAll(mset) {
		if *drop {
			dbClient.DB().Exec("DELETE FROM env_check_records")
			dbClient.DB().Exec("DELETE FROM gpu_check_results")
			dbClient.DB().Exec("DELETE FROM env_check_upload_logs")
			dbClient.DB().Exec("DELETE FROM check_tasks")
			dbClient.DB().Exec("DELETE FROM servers")
			dbClient.DB().Exec("DELETE FROM check_configs")
		}
		seedEnvCheck(dbClient, *count)
	}
}

func parseModules(s string) []string {
	if s == "" {
		return []string{"all"}
	}
	parts := strings.Split(s, ",")
	var out []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func containsAll(ms []string) bool {
	for _, m := range ms {
		if m == "all" {
			return true
		}
	}
	return false
}
func contains(ms []string, t string) bool {
	for _, m := range ms {
		if m == t {
			return true
		}
	}
	return false
}

func seedSoftware(c *database.Client, n int) {
	rnd := rand.New(rand.NewSource(time.Now().UnixNano()))
	items := make([]swRepo.PackageModel, 0, n)
	arches := []string{"amd64", "arm64", "ppc64le"}
	oss := []string{"Ubuntu 22.04", "CentOS Stream 9", "Rocky Linux 9"}
	names := []string{"htop", "curl", "vim", "git", "tmux", "nginx", "redis", "python3", "nodejs", "docker"}
	for i := 0; i < n; i++ {
		pkg := names[rnd.Intn(len(names))]
		ext := []string{".deb", ".rpm"}[rnd.Intn(2)]
		name := fmt.Sprintf("%s-%d%s", pkg, i, ext)
		ver := fmt.Sprintf("%d.%d.%d", rnd.Intn(2)+1, rnd.Intn(10), rnd.Intn(10))
		arch := arches[rnd.Intn(len(arches))]
		osName := oss[rnd.Intn(len(oss))]
		path := fmt.Sprintf("/repo/%s/%s/%s/%s/%s", osName, pkg, ver, arch, name)
		if len(path) > 180 {
			path = path[:180]
		}
		items = append(items, swRepo.PackageModel{
			Name:        name,
			Version:     ver,
			Arch:        arch,
			OS:          osName,
			SizeBytes:   uint64(4096 + rnd.Intn(50_000_000)),
			RepoAbsPath: path,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		})
	}
	_ = c.DB().Create(&items).Error
	fmt.Printf("seeded software_packages: %d\n", len(items))
	for i := 0; i < len(items) && i < 5; i++ {
		m := items[i]
		fmt.Printf("- %s %s %s %s %s\n", m.Name, m.Version, m.Arch, m.OS, m.RepoAbsPath)
	}
}

func seedTasks(c *database.Client, n int) {
	rnd := rand.New(rand.NewSource(time.Now().UnixNano()))
	statuses := []string{"pending", "running", "completed", "failed"}
	items := make([]tasksRepo.TaskModel, 0, n)
	for i := 0; i < n; i++ {
		items = append(items, tasksRepo.TaskModel{
			TaskID:      fmt.Sprintf("tsk-%d-%d", time.Now().Unix(), i),
			Type:        "seed",
			Status:      statuses[rnd.Intn(len(statuses))],
			Payload:     "{}",
			Result:      "{}",
			LogsPath:    fmt.Sprintf("/var/log/seed/%d.log", i),
			CreatedAt:   time.Now(),
			StartedAt:   time.Now(),
			CompletedAt: func() *time.Time { t := time.Now(); return &t }(),
		})
	}
	_ = c.DB().Create(&items).Error
	fmt.Printf("seeded tasks: %d\n", len(items))
	for i := 0; i < len(items) && i < 5; i++ {
		m := items[i]
		fmt.Printf("- %s %s\n", m.TaskID, m.Status)
	}
}

func seedGPU(c *database.Client, n int) []gpuRepo.ServerModel {
	rnd := rand.New(rand.NewSource(time.Now().UnixNano()))
	statuses := []string{"online", "offline", "error", "maintenance"}
	models := []string{"A100", "H100", "L40S", "H200"}
	locs := []string{"rack-1", "rack-2", "rack-3"}
	items := make([]gpuRepo.ServerModel, 0, n)
	for i := 0; i < n; i++ {
		items = append(items, gpuRepo.ServerModel{
			Name:        fmt.Sprintf("gpu-%03d", i),
			IPAddress:   fmt.Sprintf("10.0.0.%d", i+10),
			Status:      statuses[rnd.Intn(len(statuses))],
			GPUCount:    rnd.Intn(8) + 1,
			GPUModel:    models[rnd.Intn(len(models))],
			TotalMemory: []string{"128GB", "256GB", "512GB"}[rnd.Intn(3)], // Using TotalMemory instead of Memory
			CPUInfo:     []string{"Intel", "AMD"}[rnd.Intn(2)],
			Description: "seed",
			Location:    locs[rnd.Intn(len(locs))],
			LastUpdate:  time.Now(),
			CPUModel:    []string{"Intel Xeon", "AMD EPYC"}[rnd.Intn(2)],                    // Add CPU model for consistency
			OS:          []string{"Ubuntu 22.04", "CentOS 8", "Rocky Linux 9"}[rnd.Intn(3)], // Add OS for consistency
			DiskCount:   rnd.Intn(10) + 1,                                                   // Add disk count for consistency
		})
	}
	rows := make([]map[string]any, 0, len(items))
	for _, it := range items {
		rows = append(rows, map[string]any{
			"device_info_id": nil,
			"name":           it.Name,
			"ip_address":     it.IPAddress,
			"status":         it.Status,
			"cpu_model":      it.CPUModel,
			"cpu_cores":      it.CPUCores,
			"memory":         it.Memory,
			"location":       it.Location,
			"last_update":    it.LastUpdate,
			"os":             it.OS,
			"kernel":         it.Kernel,
			"total_memory":   it.TotalMemory,
			"disk_count":     it.DiskCount,
			"cpu_usage":      it.CPUUsage,
			"memory_usage":   it.MemoryUsage,
			"disk_usage":     it.DiskUsage,
			"load_average":   it.LoadAverage,
			"uptime":         it.Uptime,
			"network_info":   it.NetworkInfo,
			"processes_count": it.ProcessesCount,
			"temperature":    it.Temperature,
			"power_status":   it.PowerStatus,
			"services_status": it.ServicesStatus,
			"description":    it.Description,
			"ssh_username":   it.SSHUsername,
			"ssh_password":   it.SSHPassword,
			"ssh_port":       it.SSHPort,
			"oob_ip":         it.OobIP,
			"oob_username":   it.OobUsername,
			"oob_password":   it.OobPassword,
			"gpu_type":       it.GPUType,
			"gpu_count":      it.GPUCount,
			"gpu_model":      it.GPUModel,
			"gpu_usage":      it.GPUUsage,
			"cpu_info":       it.CPUInfo,
		})
	}

	if err := c.DB().Table("gpu_servers").Create(&rows).Error; err != nil {
		panic(fmt.Errorf("seed gpu_servers failed: %w", err))
	}
	fmt.Printf("seeded gpu_servers: %d\n", len(items))
	for i := 0; i < len(items) && i < 5; i++ {
		m := items[i]
		fmt.Printf("- %s %s %s %s\n", m.Name, m.IPAddress, m.Status, m.GPUModel)
	}
	return items
}

func seedCPU(c *database.Client, n int) []cpuRepo.ServerModel {
	rnd := rand.New(rand.NewSource(time.Now().UnixNano()))
	statuses := []string{"online", "offline", "error", "maintenance"}
	cpuModels := []string{"Xeon Gold 6338", "EPYC 9654", "Xeon Platinum 8480"}
	locs := []string{"rack-1", "rack-2", "rack-3"}
	items := make([]cpuRepo.ServerModel, 0, n)
	for i := 0; i < n; i++ {
		items = append(items, cpuRepo.ServerModel{
			Name:           fmt.Sprintf("cpu-%03d", i),
			IPAddress:      fmt.Sprintf("10.0.1.%d", i+10),
			Status:         statuses[rnd.Intn(len(statuses))],
			CPUModel:       cpuModels[rnd.Intn(len(cpuModels))],
			CPUCores:       rnd.Intn(64) + 8,
			Memory:         "128GB",
			Location:       locs[rnd.Intn(len(locs))],
			LastUpdate:     time.Now(),
			OS:             []string{"Ubuntu", "CentOS", "Rocky"}[rnd.Intn(3)],
			Kernel:         []string{"5.15", "6.2", "5.4"}[rnd.Intn(3)],
			TotalMemory:    "128GB",
			DiskCount:      rnd.Intn(16),
			CPUUsage:       "10%",
			MemoryUsage:    "20%",
			DiskUsage:      "30%",
			LoadAverage:    "1.0",
			Uptime:         "1d",
			NetworkInfo:    "eth0",
			ProcessesCount: 100,
			Temperature:    "50C",
			PowerStatus:    "ok",
			ServicesStatus: "ok",
			Description:    "seed",
			SSHUsername:    "root",
			SSHPassword:    "root",
			SSHPort:        22,
		})
	}
	_ = c.DB().Create(&items).Error
	fmt.Printf("seeded cpu_servers: %d\n", len(items))
	for i := 0; i < len(items) && i < 5; i++ {
		m := items[i]
		fmt.Printf("- %s %s %s %s\n", m.Name, m.IPAddress, m.Status, m.CPUModel)
	}
	return items
}

func seedStorage(c *database.Client, n int) []storageRepo.StorageServerModel {
	rnd := rand.New(rand.NewSource(time.Now().UnixNano()))
	statuses := []string{"online", "offline", "error", "maintenance"}
	types := []string{"nvme", "sata", "sas"}
	items := make([]storageRepo.StorageServerModel, 0, n)
	for i := 0; i < n; i++ {
		items = append(items, storageRepo.StorageServerModel{
			Name:              fmt.Sprintf("stg-%03d", i),
			IPAddress:         fmt.Sprintf("10.0.2.%d", i+10),
			Status:            statuses[rnd.Intn(len(statuses))],
			StorageType:       types[rnd.Intn(len(types))],
			TotalCapacity:     "100TB",
			UsedCapacity:      "10TB",
			AvailableCapacity: "90TB",
			OS:                "Ubuntu",
			Kernel:            "5.15",
			CPUModel:          "Xeon",
			CPUCores:          16,
			TotalMemory:       "64GB",
			CPUUsage:          "10%",
			MemoryUsage:       "20%",
			Temperature:       "40C",
			IOPS:              "100k",
			Throughput:        "1GB/s",
			Latency:           "1ms",
			PowerStatus:       "ok",
			LastUpdate:        time.Now(),
			SSHUsername:       "root",
			SSHPassword:       "root",
			SSHPort:           22,
		})
	}
	_ = c.DB().Create(&items).Error
	fmt.Printf("seeded storage_servers: %d\n", len(items))
	for i := 0; i < len(items) && i < 5; i++ {
		m := items[i]
		fmt.Printf("- %s %s %s %s\n", m.Name, m.IPAddress, m.Status, m.StorageType)
	}
	return items
}

func seedDeviceInfoAligned(c *database.Client, gpus []gpuRepo.ServerModel, cpus []cpuRepo.ServerModel, stgs []storageRepo.StorageServerModel) {
	items := make([]slRepo.DeviceInfo, 0, len(gpus)+len(cpus)+len(stgs))
	for _, g := range gpus {
		cabinet := normCabinet(g.Location)
		items = append(items, slRepo.DeviceInfo{DeviceRole: "H200 GPU服务器", Hostname: g.Name, DeviceName: g.Name, Cabinet: cabinet, BusinessIP: g.IPAddress, ManageIP: g.IPAddress, OperationSys: "Ubuntu22.04"})
	}
	for _, citem := range cpus {
		cabinet := normCabinet(citem.Location)
		items = append(items, slRepo.DeviceInfo{DeviceRole: "通用服务器", Hostname: citem.Name, DeviceName: citem.Name, Cabinet: cabinet, BusinessIP: citem.IPAddress, ManageIP: citem.IPAddress, OperationSys: citem.OS})
	}
	for _, s := range stgs {
		cabinet := "R1"
		items = append(items, slRepo.DeviceInfo{DeviceRole: "存储服务器", Hostname: s.Name, DeviceName: s.Name, Cabinet: cabinet, BusinessIP: s.IPAddress, ManageIP: s.IPAddress, OperationSys: s.OS})
	}
	if len(items) == 0 {
		return
	}
	_ = c.DB().Create(&items).Error
	fmt.Printf("seeded device_info: %d\n", len(items))
	for i := 0; i < len(items) && i < 5; i++ {
		m := items[i]
		fmt.Printf("- %s %s %s\n", m.Hostname, m.DeviceName, m.DeviceRole)
	}
}

func seedDeviceInfoFromDB(c *database.Client) {
	var gpus []gpuRepo.ServerModel
	var cpus []cpuRepo.ServerModel
	var stgs []storageRepo.StorageServerModel
	_ = c.DB().Find(&gpus).Error
	_ = c.DB().Find(&cpus).Error
	_ = c.DB().Find(&stgs).Error
	seedDeviceInfoAligned(c, gpus, cpus, stgs)
}

func normCabinet(loc string) string {
	l := strings.ToLower(strings.TrimSpace(loc))
	if l == "rack-1" {
		return "R1"
	}
	if l == "rack-2" {
		return "R2"
	}
	if l == "rack-3" {
		return "R3"
	}
	if l == "r1" || l == "rack1" {
		return "R1"
	}
	if l == "r2" || l == "rack2" {
		return "R2"
	}
	if l == "r3" || l == "rack3" {
		return "R3"
	}
	return "R1"
}

func seedUsers(c *database.Client, cfg *config.Config) {
	if err := repoauth.EnsureAdminSeed(c.DB(), cfg); err != nil {
		panic(err)
	}
	// create sample users
	u1, _ := repoauth.CreateAccount(c.DB(), "alice", "alice123", "Alice", "seed user")
	_ = repoauth.SetAccountRoles(c.DB(), u1.ID, []string{"menu:read"})
	u2, _ := repoauth.CreateAccount(c.DB(), "bob", "bob123", "Bob", "seed user")
	_ = repoauth.SetAccountRoles(c.DB(), u2.ID, []string{"server_list:read"})
	u3, _ := repoauth.CreateAccount(c.DB(), "carol", "carol123", "Carol", "seed user")
	_ = repoauth.SetAccountRoles(c.DB(), u3.ID, []string{"ws-terminal", "ws-alerts"})
	fmt.Printf("seeded users: admin, alice, bob, carol\n")
}

func seedConnection(c *database.Client, n int) {
	rnd := rand.New(rand.NewSource(time.Now().UnixNano()))
	conns := make([]connRepo.ConnectionInfoModel, 0, n)
	ports := make([]connRepo.PortInfoModel, 0, n)
	cables := make([]connRepo.CableInfoModel, 0, n)
	for i := 0; i < n; i++ {
		conns = append(conns, connRepo.ConnectionInfoModel{
			LocalDevice:   fmt.Sprintf("devA-%03d", i),
			LocalPort:     fmt.Sprintf("pA-%02d", i%48),
			LocalRack:     []string{"R1", "R2", "R3"}[rnd.Intn(3)],
			RemoteDevice:  fmt.Sprintf("devB-%03d", i),
			RemotePort:    fmt.Sprintf("pB-%02d", i%48),
			RemoteRack:    []string{"R1", "R2", "R3"}[rnd.Intn(3)],
			MeasureLength: float64(1 + i%10),
			MatchLength:   float64(1 + i%10),
			X1:            float64(i % 10), Y1: float64(i % 10), Z1: 0,
			X2: float64(i % 10), Y2: float64(i % 10), Z2: 1,
			Distance:       1.0,
			Length1:        1.0,
			Length2:        1.0,
			CableID:        fmt.Sprintf("CABLE-%04d", i),
			ConnectionType: []string{"fiber", "ethernet"}[rnd.Intn(2)],
			Status:         "ok",
			CreatedAt:      time.Now(),
		})
		ports = append(ports, connRepo.PortInfoModel{
			DeviceName: fmt.Sprintf("dev-%03d", i),
			PortName:   fmt.Sprintf("eth-%02d", i%48),
			PortType:   []string{"ethernet", "ib"}[rnd.Intn(2)],
			Status:     "up",
			PeerDevice: fmt.Sprintf("peer-%03d", i),
			PeerPort:   fmt.Sprintf("p-%02d", i%48),
			CreatedAt:  time.Now(),
		})
		cables = append(cables, connRepo.CableInfoModel{
			CableID:      fmt.Sprintf("CABLE-%04d", i),
			CableType:    []string{"OM4", "OM3"}[rnd.Intn(2)],
			Length:       float64(10 + rnd.Intn(90)),
			Status:       "ok",
			LocalDevice:  fmt.Sprintf("ld-%03d", i),
			LocalPort:    fmt.Sprintf("lp-%02d", i%48),
			RemoteDevice: fmt.Sprintf("rd-%03d", i),
			RemotePort:   fmt.Sprintf("rp-%02d", i%48),
			CreatedAt:    time.Now(),
		})
	}
	_ = c.DB().Create(&conns).Error
	_ = c.DB().Create(&ports).Error
	_ = c.DB().Create(&cables).Error
	fmt.Printf("seeded connection_info: %d\n", len(conns))
	for i := 0; i < len(conns) && i < 5; i++ {
		m := conns[i]
		fmt.Printf("- %s:%s -> %s:%s cable=%s\n", m.LocalDevice, m.LocalPort, m.RemoteDevice, m.RemotePort, m.CableID)
	}
	fmt.Printf("seeded port_info: %d\n", len(ports))
	for i := 0; i < len(ports) && i < 5; i++ {
		p := ports[i]
		fmt.Printf("- %s %s %s peer=%s/%s\n", p.DeviceName, p.PortName, p.PortType, p.PeerDevice, p.PeerPort)
	}
	fmt.Printf("seeded cable_info: %d\n", len(cables))
	for i := 0; i < len(cables) && i < 5; i++ {
		cbl := cables[i]
		fmt.Printf("- %s %s len=%.1f\n", cbl.CableID, cbl.CableType, cbl.Length)
	}
}

func seedEnvCheck(c *database.Client, n int) {
	servers := make([]envRepo.ServerModel, 0, n)
	types := []string{"gpu", "cpu", "storage"}
	for i := 0; i < n; i++ {
		servers = append(servers, envRepo.ServerModel{
			Name:        fmt.Sprintf("env-%03d", i),
			IPAddress:   fmt.Sprintf("10.2.0.%d", i+10),
			ServerType:  types[rand.Intn(len(types))],
			Location:    []string{"R1", "R2", "R3"}[rand.Intn(3)],
			Status:      "ok",
			CPUModel:    []string{"Xeon", "EPYC"}[rand.Intn(2)],
			CPUCores:    16,
			TotalMemory: 128,
			DiskCount:   8,
			GPUCount:    4,
			GPUModel:    []string{"A100", "H100"}[rand.Intn(2)],
			GPUMemory:   "80GB",
			GPUDriver:   "535",
			OSName:      "Ubuntu",
			OSVersion:   "22.04",
			Kernel:      "5.15",
			LastCheckAt: time.Now(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			SSHPort:     22,
			SSHUsername: "root",
			SSHPassword: "root",
		})
	}
	_ = c.DB().Create(&servers).Error
	fmt.Printf("seeded servers: %d\n", len(servers))
	for i := 0; i < len(servers) && i < 5; i++ {
		s := servers[i]
		fmt.Printf("- %s %s %s\n", s.Name, s.IPAddress, s.ServerType)
	}

	records := make([]envRepo.EnvCheckRecordModel, 0, n)
	for i := 0; i < n; i++ {
		records = append(records, envRepo.EnvCheckRecordModel{
			ServerID:      servers[i%len(servers)].ID,
			CheckType:     "base",
			CheckStatus:   "passed",
			OverallResult: "ok",
			CheckDetails:  datatypes.JSONMap{"detail": "ok"},
			ErrorMessage:  "",
			CheckDuration: 10,
			StartedAt:     time.Now(),
			CompletedAt:   ptrTime(time.Now()),
			CreatedAt:     time.Now(),
			UpdatedAt:     time.Now(),
		})
	}
	_ = c.DB().Create(&records).Error
	fmt.Printf("seeded env_check_records: %d\n", len(records))

	cfgs := make([]envRepo.CheckConfigModel, 0, n)
	for i := 0; i < n; i++ {
		cfgs = append(cfgs, envRepo.CheckConfigModel{
			ConfigName:  fmt.Sprintf("cfg-%03d", i),
			ServerType:  types[rand.Intn(len(types))],
			Description: "seed",
			CheckItems:  datatypes.JSONMap{},
			IsActive:    true,
			CreatedBy:   "seed",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		})
	}
	_ = c.DB().Create(&cfgs).Error
	fmt.Printf("seeded check_configs: %d\n", len(cfgs))

	results := make([]envRepo.GPUCheckResultModel, 0, n)
	for i := 0; i < n; i++ {
		now := time.Now()
		results = append(results, envRepo.GPUCheckResultModel{
			ServerID:      servers[i%len(servers)].ID,
			CheckType:     "gpu",
			CaseName:      "bandwidth",
			CaseResult:    "ok",
			ResultMessage: datatypes.JSONMap{"msg": "ok"},
			ValueDetail:   datatypes.JSONMap{"bw": 100},
			StartTime:     ptrTime(now.Add(-time.Minute)),
			FinishTime:    ptrTime(now),
			Duration:      "60s",
			CreatedAt:     now,
			ResultCode:    "0",
		})
	}
	_ = c.DB().Create(&results).Error
	fmt.Printf("seeded gpu_check_results: %d\n", len(results))

	logs := make([]envRepo.UploadLogModel, 0, n)
	for i := 0; i < n; i++ {
		logs = append(logs, envRepo.UploadLogModel{
			FileName:  fmt.Sprintf("file-%03d.csv", i),
			FileType:  "csv",
			Status:    "ok",
			Summary:   datatypes.JSONMap{"rows": n},
			CreatedAt: time.Now(),
		})
	}
	_ = c.DB().Create(&logs).Error
	fmt.Printf("seeded env_check_upload_logs: %d\n", len(logs))

	tasks := make([]envRepo.CheckTaskModel, 0, n)
	for i := 0; i < n; i++ {
		tasks = append(tasks, envRepo.CheckTaskModel{
			TaskName:        fmt.Sprintf("task-%03d", i),
			TaskType:        "env",
			TargetType:      "gpu",
			TargetServers:   datatypes.JSON("[]"),
			TargetSwitches:  datatypes.JSON("[]"),
			CheckConfigID:   cfgs[i%len(cfgs)].ID,
			TaskStatus:      "done",
			Progress:        100,
			TotalTargets:    10,
			CompletedTarget: 10,
			PassedTargets:   10,
			FailedTargets:   0,
			ErrorTargets:    0,
			ScheduledAt:     nil,
			StartedAt:       ptrTime(time.Now().Add(-time.Minute)),
			CompletedAt:     ptrTime(time.Now()),
			CreatedBy:       "seed",
			CreatedAt:       time.Now(),
			CheckConfig:     cfgs[i%len(cfgs)],
		})
	}
	_ = c.DB().Create(&tasks).Error
	fmt.Printf("seeded check_tasks: %d\n", len(tasks))
}

func ptrTime(t time.Time) *time.Time { return &t }
