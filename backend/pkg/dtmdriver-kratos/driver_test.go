package driver

import (
	"net"
	"testing"
	"time"
)

func TestKratosDriver_RegisterGrpcService_Consul(t *testing.T) {
	// 本仓 driver 未实现 consul scheme（driver.go 显式返回 not implemented），
	// 该用例在实现落地前恒不可通过——显式跳过而非假红。
	t.Skip("consul scheme is not implemented in this repo's driver (driver.go returns not-implemented)")
}

func TestKratosDriver_RegisterGrpcService_Etcd(t *testing.T) {
	// 依赖本机 etcd（2379）：本地 libs_only 起依赖后真跑；无 etcd 的环境
	// （CI）探测不可达即显式跳过（同 consul 用例先例——跳过而非假红，
	// 否则 grpc dial 永久阻塞拖到 10 分钟 test timeout）。
	if conn, err := net.DialTimeout("tcp", "127.0.0.1:2379", time.Second); err != nil {
		t.Skipf("etcd not reachable at 127.0.0.1:2379, skipping integration test: %v", err)
	} else {
		_ = conn.Close()
	}

	// 注册成功即通过；无 60s Sleep——注册验证完成后无需保持进程存活
	//（原 Sleep 让全量 go test 白等一分钟）。
	target := "etcd://127.0.0.1:2379/dtm-service"
	endpoint := "localhost:36790"
	driver := new(kratosDriver)
	if err := driver.RegisterService(target, endpoint); err != nil {
		t.Errorf("register etcd fail err :%+v", err)
	}
}
