package main

import (
	"flag"
	"log"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"game-platform-poc/addons/combat/internal/combat"
	pb "game-platform-poc/protocol/gen/addonv1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

var version = "1.0.0"
var damage = "40"

func main() {
	socket := flag.String("socket", "", "UDS path supplied by Core")
	flag.Parse()
	n, err := strconv.ParseInt(damage, 10, 64)
	if err != nil || n < 1 || n > 100 {
		log.Fatal("invalid damage")
	}
	if *socket == "" {
		log.Fatal("--socket required")
	}
	listener, err := net.Listen("unix", *socket)
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()
	defer os.Remove(*socket)
	if err := os.Chmod(*socket, 0600); err != nil {
		log.Fatal(err)
	}
	server := grpc.NewServer(grpc.MaxRecvMsgSize(64*1024), grpc.MaxSendMsgSize(64*1024))
	pb.RegisterAddonRuntimeServer(server, &combat.Service{Version: version, Damage: n})
	healthServer := health.NewServer()
	healthServer.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	healthServer.SetServingStatus(pb.AddonRuntime_ServiceDesc.ServiceName, healthpb.HealthCheckResponse_SERVING)
	healthpb.RegisterHealthServer(server, healthServer)
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGTERM, os.Interrupt)
	go func() { <-signals; server.Stop() }()
	if err := server.Serve(listener); err != nil {
		log.Fatal(err)
	}
}
