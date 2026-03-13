package gpustressassets

import "embed"

//go:embed gpu_burn/gpu_burn gpu_burn/compare.cu P2P/p2p_direct_test.py P2P/p2pBandwidthLatencyTest FLD/fld_direct_test.py
var FS embed.FS

func Read(name string) ([]byte, error) { return FS.ReadFile(name) }
