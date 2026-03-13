package server

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"aidoc-backend/internal/domain/envcheck"
	envrepo "aidoc-backend/internal/repo/envcheck"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

func TestFormatTime(t *testing.T) {
	ts := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	if got := formatTime(time.Time{}); got != "" {
		t.Fatalf("格式化零值时间应该返回空字符串，实际=%q", got)
	}
	if got := formatTime(ts); got != "2024-01-02T03:04:05Z" {
		t.Fatalf("格式化结果不符合预期，实际=%q", got)
	}
}

func TestFormatTimePtr(t *testing.T) {
	ts := time.Date(2024, 5, 6, 7, 8, 9, 0, time.UTC)
	if got := formatTimePtr(nil); got != "" {
		t.Fatalf("nil 指针应返回空字符串，实际=%q", got)
	}
	zero := time.Time{}
	if got := formatTimePtr(&zero); got != "" {
		t.Fatalf("零值指针应返回空字符串，实际=%q", got)
	}
	if got := formatTimePtr(&ts); got != "2024-05-06T07:08:09Z" {
		t.Fatalf("指针格式化结果不符合预期，实际=%q", got)
	}
}

func TestFallbackString(t *testing.T) {
	cases := []struct {
		name   string
		values []string
		want   string
	}{
		{name: "首个有效值", values: []string{"first", "second"}, want: "first"},
		{name: "忽略空白后取下一个", values: []string{"   ", " value "}, want: " value "},
		{name: "全为空时返回默认", values: []string{"", "   "}, want: "system"},
	}
	for _, tt := range cases {
		if got := fallbackString(tt.values...); got != tt.want {
			t.Fatalf("%s: 期望=%q 实际=%q", tt.name, tt.want, got)
		}
	}
}

func TestDecodeIntSlice(t *testing.T) {
	cases := []struct {
		name string
		data datatypes.JSON
		want []int
	}{
		{name: "空数据返回 nil", data: datatypes.JSON(nil), want: nil},
		{name: "正常解析", data: datatypes.JSON(`[1,2,3]`), want: []int{1, 2, 3}},
		{name: "非法数据返回 nil", data: datatypes.JSON(`["a"]`), want: nil},
	}
	for _, tt := range cases {
		if got := decodeIntSlice(tt.data); !reflect.DeepEqual(got, tt.want) {
			t.Fatalf("%s: 期望=%v 实际=%v", tt.name, tt.want, got)
		}
	}
}

func TestMustJSON(t *testing.T) {
	if got := string(mustJSON(nil)); got != "[]" {
		t.Fatalf("nil 输入应返回空数组 JSON，实际=%q", got)
	}
	if got := string(mustJSON([]int{1, 2})); got != "[1,2]" {
		t.Fatalf("序列化切片失败，实际=%q", got)
	}
	if got := string(mustJSON(make(chan int))); got != "[]" {
		t.Fatalf("不可序列化对象应返回空数组 JSON，实际=%q", got)
	}
}

func TestConvertConnections(t *testing.T) {
	src := map[string][]map[string]string{
		"servers": {
			{"ip": "10.0.0.1", "role": "db"},
			{"ip": "10.0.0.2"},
		},
		"switches": {
			{"ip": "10.0.0.3"},
		},
	}
	result := convertConnections(src)
	if len(result) != 3 {
		t.Fatalf("转换结果数量不符，期望=3 实际=%d", len(result))
	}
	expected := []map[string]any{
		{"table": "servers", "ip": "10.0.0.1", "role": "db"},
		{"table": "servers", "ip": "10.0.0.2"},
		{"table": "switches", "ip": "10.0.0.3"},
	}
	for _, item := range expected {
		found := false
		for _, got := range result {
			if reflect.DeepEqual(got, item) {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("缺少记录: %v", item)
		}
	}
	if res := convertConnections(map[string][]map[string]string{}); res != nil {
		t.Fatalf("空输入应返回 nil")
	}
}

func TestConvertStringMaps(t *testing.T) {
	src := []map[string]string{
		{"a": "1"},
		{"b": "2"},
	}
	result := convertStringMaps(src)
	if len(result) != 2 {
		t.Fatalf("转换后的长度不符，期望=2 实际=%d", len(result))
	}
	src[0]["a"] = "changed"
	if val := result[0]["a"]; val != "1" {
		t.Fatalf("结果应为深复制，实际=%v", val)
	}
	if res := convertStringMaps(nil); res != nil {
		t.Fatalf("nil 输入应返回 nil")
	}
}

func TestRowHelpers(t *testing.T) {
	row := map[string]any{
		"string":        "  value ",
		"float64":       3.5,
		"floatAsInt":    2.0,
		"int":           4,
		"int64":         int64(5),
		"stringNumber":  "6.5",
		"untyped":       true,
		"nonNumericStr": "abc",
	}
	if got := rowString(row, "string"); got != "value" {
		t.Fatalf("rowString 去空格失败，实际=%q", got)
	}
	if got := rowString(row, "floatAsInt"); got != "2" {
		t.Fatalf("rowString 处理整数浮点失败，实际=%q", got)
	}
	if got := rowString(row, "untyped"); got != "true" {
		t.Fatalf("rowString 默认格式化失败，实际=%q", got)
	}
	if got := rowString(nil, "missing"); got != "" {
		t.Fatalf("nil 行应返回空字符串，实际=%q", got)
	}

	if got := rowFloat(row, "float64"); got != 3.5 {
		t.Fatalf("rowFloat 解析 float64 失败，实际=%v", got)
	}
	if got := rowFloat(row, "int"); got != 4 {
		t.Fatalf("rowFloat 解析 int 失败，实际=%v", got)
	}
	if got := rowFloat(row, "int64"); got != 5 {
		t.Fatalf("rowFloat 解析 int64 失败，实际=%v", got)
	}
	if got := rowFloat(row, "stringNumber"); got != 6.5 {
		t.Fatalf("rowFloat 解析字符串数字失败，实际=%v", got)
	}
	if got := rowFloat(row, "nonNumericStr"); got != 0 {
		t.Fatalf("rowFloat 非数字字符串应返回 0，实际=%v", got)
	}
	if got := rowFloat(nil, "anything"); got != 0 {
		t.Fatalf("nil 行应返回 0，实际=%v", got)
	}
	if got := rowInt(row, "float64"); got != 3 {
		t.Fatalf("rowInt 截断行为不一致，实际=%v", got)
	}
}

func TestMetric(t *testing.T) {
	if got := metric(0, 0); got != (envcheck.ProgressMetric{}) {
		t.Fatalf("总数为 0 时应返回零值，实际=%v", got)
	}
	if got := metric(3, 4); got.Percentage != 75.0 || got.Completed != 3 || got.Total != 4 {
		t.Fatalf("百分比计算异常，实际=%v", got)
	}
	if got := metric(2, 3); got.Percentage != 66.7 {
		t.Fatalf("四舍五入精度不符，实际=%v", got.Percentage)
	}
}

func TestCloneAnyMap(t *testing.T) {
	src := map[string]any{
		"a": 1,
		"b": map[string]int{"x": 1},
	}
	cloned := cloneAnyMap(src)
	if !reflect.DeepEqual(src, cloned) {
		t.Fatalf("克隆结果与源数据不一致")
	}
	src["a"] = 10
	if cloned["a"] == 10 {
		t.Fatalf("克隆应与源 map 解耦")
	}
}

func TestDefaultGPUCheckConfig(t *testing.T) {
	cfg := defaultGPUCheckConfig()
	if cfg == nil || len(cfg) == 0 {
		t.Fatalf("默认 GPU 配置不应为空")
	}
	cfg["gpu-count"] = 999
	// 确认不会污染全局默认值
	original := defaultConfigs["gpu-server"].CheckItems.(map[string]any)
	if val, ok := original["gpu-count"]; !ok || val.(map[string]any)["value"] == 999 {
		t.Fatalf("修改返回值不应影响默认配置")
	}
}

func TestSafeString(t *testing.T) {
	if got := safeString("  abc "); got != "abc" {
		t.Fatalf("safeString 去除首尾空格失败，实际=%q", got)
	}
}

func TestErrorString(t *testing.T) {
	if got := errorString(nil); got != "" {
		t.Fatalf("nil error 应返回空字符串，实际=%q", got)
	}
	err := fmt.Errorf("boom")
	if got := errorString(err); got != "boom" {
		t.Fatalf("转换错误信息失败，实际=%q", got)
	}
}

type fakeRepo struct {
	envrepo.Repository
	devices           map[string]envrepo.DeviceInfoModel
	servers           map[int]envrepo.ServerModel
	records           map[int]envrepo.EnvCheckRecordModel
	historyRecords    []envrepo.EnvCheckRecordModel
	historyTotal      int64
	lastHistoryFilter envrepo.HistoryFilters
	recordsByServer   map[int][]envrepo.EnvCheckRecordModel
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{
		devices:         make(map[string]envrepo.DeviceInfoModel),
		servers:         make(map[int]envrepo.ServerModel),
		records:         make(map[int]envrepo.EnvCheckRecordModel),
		recordsByServer: make(map[int][]envrepo.EnvCheckRecordModel),
	}
}

func deviceKey(host, ip string) string {
	return fmt.Sprintf("%s|%s", strings.TrimSpace(host), strings.TrimSpace(ip))
}

func (r *fakeRepo) FindDeviceInfo(ctx context.Context, host, ip string) (*envrepo.DeviceInfoModel, error) {
	key := deviceKey(host, ip)
	if dev, ok := r.devices[key]; ok {
		copy := dev
		return &copy, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func (r *fakeRepo) CreateDeviceInfo(ctx context.Context, model *envrepo.DeviceInfoModel) error {
	if model == nil {
		return fmt.Errorf("model is nil")
	}
	r.devices[deviceKey(model.Hostname, model.BMCIP)] = *model
	return nil
}

func (r *fakeRepo) ListServersByIDs(ctx context.Context, ids []int) ([]envrepo.ServerModel, error) {
	servers := make([]envrepo.ServerModel, 0, len(ids))
	for _, id := range ids {
		if srv, ok := r.servers[id]; ok {
			servers = append(servers, srv)
		}
	}
	return servers, nil
}

func (r *fakeRepo) LatestRecord(ctx context.Context, serverID int) (*envrepo.EnvCheckRecordModel, error) {
	if rec, ok := r.records[serverID]; ok {
		copy := rec
		if srv, ok := r.servers[serverID]; ok {
			copy.Server = srv
		}
		return &copy, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func TestApplyParseResultExcel(t *testing.T) {
	repo := newFakeRepo()
	svc := &Service{repo: repo, creator: "tester"}
	ctx := context.Background()

	_, err := svc.ApplyParseResult(ctx, envcheck.ApplyParseRequest{
		FileType:    "excel",
		ParseResult: envcheck.ParseResult{ExcelData: nil},
	})
	if err == nil {
		t.Fatalf("空数据应返回错误")
	}

	row := map[string]any{
		"主机名_设备标签名": "srv-1",
		"带外IP":      "10.0.0.1",
	}
	summary, err := svc.ApplyParseResult(ctx, envcheck.ApplyParseRequest{
		FileType: "excel",
		ParseResult: envcheck.ParseResult{
			ExcelData: []map[string]any{row},
		},
	})
	if err != nil {
		t.Fatalf("首次写入失败: %v", err)
	}
	if summary.TotalRecords != 1 || summary.AddedRecords != 1 || summary.SkippedRecords != 0 {
		t.Fatalf("写入统计不符合预期: %+v", summary)
	}
	if _, err := repo.FindDeviceInfo(ctx, "srv-1", "10.0.0.1"); err != nil {
		t.Fatalf("设备信息未写入: %v", err)
	}

	// 再次写入相同数据应跳过
	summary, err = svc.ApplyParseResult(ctx, envcheck.ApplyParseRequest{
		FileType: "excel",
		ParseResult: envcheck.ParseResult{
			ExcelData: []map[string]any{row},
		},
	})
	if err != nil {
		t.Fatalf("重复写入不应报错: %v", err)
	}
	if summary.SkippedRecords != 1 || summary.AddedRecords != 0 {
		t.Fatalf("重复写入未被跳过: %+v", summary)
	}
}

func TestBatchSummary(t *testing.T) {
	repo := newFakeRepo()
	svc := &Service{repo: repo}
	ctx := context.Background()

	repo.servers[1] = envrepo.ServerModel{ID: 1, Name: "srv1", IPAddress: "10.0.0.1"}
	repo.servers[2] = envrepo.ServerModel{ID: 2, Name: "srv2", IPAddress: "10.0.0.2"}
	repo.servers[3] = envrepo.ServerModel{ID: 3, Name: "srv3", IPAddress: "10.0.0.3"}

	now := time.Date(2024, 6, 1, 1, 2, 3, 0, time.UTC)
	repo.records[1] = envrepo.EnvCheckRecordModel{
		ServerID:      1,
		OverallResult: "pass",
		StartedAt:     now,
	}
	repo.records[2] = envrepo.EnvCheckRecordModel{
		ServerID:      2,
		OverallResult: "fail",
		StartedAt:     now.Add(time.Hour),
	}

	summary, err := svc.BatchSummary(ctx, []int{1, 2, 3})
	if err != nil {
		t.Fatalf("汇总失败: %v", err)
	}
	if summary.TotalServers != 3 || summary.Passed != 1 || summary.Failed != 1 || summary.Error != 0 {
		t.Fatalf("汇总统计不符合预期: %+v", summary)
	}
	status := make(map[int]string, len(summary.Summaries))
	lastCheck := make(map[int]string, len(summary.Summaries))
	for _, item := range summary.Summaries {
		status[item.ServerID] = item.Status
		lastCheck[item.ServerID] = item.LastCheck
	}
	if status[1] != "pass" || status[2] != "fail" || status[3] != "no_data" {
		t.Fatalf("服务器状态不符合预期: %+v", status)
	}
	if lastCheck[1] != formatTime(now) || lastCheck[2] != formatTime(now.Add(time.Hour)) {
		t.Fatalf("最后检查时间不正确: %+v", lastCheck)
	}
}

func (r *fakeRepo) ListHistory(ctx context.Context, filters envrepo.HistoryFilters) ([]envrepo.EnvCheckRecordModel, int64, error) {
	r.lastHistoryFilter = filters
	return r.historyRecords, r.historyTotal, nil
}

func (r *fakeRepo) ListRecordsByServer(ctx context.Context, serverID int, limit int) ([]envrepo.EnvCheckRecordModel, error) {
	recs := r.recordsByServer[serverID]
	if limit > 0 && len(recs) > limit {
		return recs[:limit], nil
	}
	return recs, nil
}

func TestHistoryDefaultsAndMapping(t *testing.T) {
	repo := newFakeRepo()
	svc := &Service{repo: repo}
	ctx := context.Background()

	start := time.Date(2024, 2, 3, 4, 5, 6, 0, time.UTC)
	end := start.Add(time.Hour)
	repo.historyRecords = []envrepo.EnvCheckRecordModel{
		{
			ID:            1,
			ServerID:      10,
			Server:        envrepo.ServerModel{ID: 10, Name: "srv-10", IPAddress: "10.0.0.10"},
			CheckType:     "gpu",
			CheckStatus:   "ok",
			OverallResult: "pass",
			CheckDuration: 3600,
			StartedAt:     start,
			CompletedAt:   &end,
			ErrorMessage:  "",
		},
	}
	repo.historyTotal = int64(len(repo.historyRecords))

	items, total, err := svc.History(ctx, envrepo.HistoryFilters{})
	if err != nil {
		t.Fatalf("History 调用失败: %v", err)
	}
	if repo.lastHistoryFilter.Page != 1 || repo.lastHistoryFilter.PageSize != 10 {
		t.Fatalf("分页默认值未被应用: %+v", repo.lastHistoryFilter)
	}
	if total != int64(len(repo.historyRecords)) || len(items) != 1 {
		t.Fatalf("返回数量不匹配，total=%d items=%d", total, len(items))
	}
	item := items[0]
	if item.ServerName != "srv-10" || item.ServerIP != "10.0.0.10" {
		t.Fatalf("服务器映射错误: %+v", item)
	}
	if item.StartedAt != formatTime(start) || item.CompletedAt != formatTimePtr(&end) {
		t.Fatalf("时间格式化错误: %+v", item)
	}
}

func TestCheckResultsLimit(t *testing.T) {
	repo := newFakeRepo()
	svc := &Service{repo: repo}
	ctx := context.Background()

	start := time.Date(2024, 7, 1, 1, 1, 1, 0, time.UTC)
	finish := start.Add(time.Minute)
	repo.recordsByServer[5] = []envrepo.EnvCheckRecordModel{
		{
			ID:            1,
			ServerID:      5,
			Server:        envrepo.ServerModel{Name: "srv-5", IPAddress: "192.168.1.5"},
			CheckType:     "gpu",
			CheckStatus:   "ok",
			OverallResult: "pass",
			CheckDuration: 60,
			StartedAt:     start,
			CompletedAt:   &finish,
			CheckDetails:  datatypes.JSONMap{"msg": "ok"},
		},
		{
			ID:            2,
			ServerID:      5,
			Server:        envrepo.ServerModel{Name: "srv-5", IPAddress: "192.168.1.5"},
			CheckType:     "cpu",
			CheckStatus:   "err",
			OverallResult: "fail",
			CheckDuration: 30,
			StartedAt:     start.Add(time.Hour),
			CompletedAt:   nil,
		},
	}

	results, err := svc.CheckResults(ctx, 5, 1)
	if err != nil {
		t.Fatalf("CheckResults 返回错误: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("limit 未生效，返回数量=%d", len(results))
	}
	first := results[0]
	if first.ServerName != "srv-5" || first.ServerIP != "192.168.1.5" {
		t.Fatalf("服务器信息映射错误: %+v", first)
	}
	if first.StartTime != formatTime(start) || first.FinishTime != formatTimePtr(&finish) {
		t.Fatalf("时间格式化错误: %+v", first)
	}
	if first.CaseName != "gpu" || first.CaseResult != "pass" || first.ResultCode != "ok" {
		t.Fatalf("结果字段映射错误: %+v", first)
	}
	if msg := first.ResultMessage["msg"]; msg != "ok" {
		t.Fatalf("结果详情映射错误: %+v", first.ResultMessage)
	}
}
