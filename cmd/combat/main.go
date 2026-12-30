package main

import (
	"encoding/json"
	"flag"
	"github.com/kagom-project/addons-sdk/combatconfig"
	"github.com/kagom-project/addons-sdk/runtimeauth"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/kagom-project/addon-combat/internal/combat"
	pb "github.com/kagom-project/addons-sdk/gen/addonv1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

var version = "1.0.0"
var damage = "40"

func main() {
	socket := flag.String("socket", "", "UDS path supplied by Core")
	bootstrapFD := flag.Int("bootstrap-fd", 0, "inherited runtime bootstrap pipe")
	command := flag.String("command", "serve", "serve, describe, schema, validate-config")
	config := flag.String("config", "", "combat.rules.v1 JSON for validate-config")
	flag.Parse()
	if *command != "serve" {
		if *socket != "" || *bootstrapFD != 0 {
			log.Fatal("offline command cannot start service")
		}
		switch *command {
		case "schema":
			schema := combatconfig.SettingsSchema()
			if err := schema.Validate(); err != nil {
				log.Fatal(err)
			}
			if err := json.NewEncoder(os.Stdout).Encode(schema); err != nil {
				log.Fatal(err)
			}
		case "describe":
			if err := json.NewEncoder(os.Stdout).Encode(map[string]any{"addonId": "combat", "version": version, "profile": "combat.rules.v1", "actions": []string{"combat.attack"}, "required": []string{"profile", "energyStat", "healthStat", "energyFloor", "healthFloor", "cost", "damage"}}); err != nil {
				log.Fatal(err)
			}
		case "validate-config":
			f, err := os.Open(*config)
			if err != nil {
				log.Fatal(err)
			}
			defer f.Close()
			raw, err := io.ReadAll(io.LimitReader(f, 65537))
			var rules combatconfig.Rules
			if err != nil || len(raw) > 65536 || combatconfig.Decode(raw, &rules) != nil || combatconfig.Require(raw, "profile", "energyStat", "healthStat", "energyFloor", "healthFloor", "cost", "damage") != nil || rules.Validate() != nil {
				log.Fatal("invalid combat rules")
			}
			if err = json.NewEncoder(os.Stdout).Encode(map[string]bool{"valid": true}); err != nil {
				log.Fatal(err)
			}
		default:
			log.Fatal("unknown command")
		}
		return
	}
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
	options := []grpc.ServerOption{grpc.MaxRecvMsgSize(64 * 1024), grpc.MaxSendMsgSize(64 * 1024)}
	service := &combat.Service{Version: version, Damage: n}
	if *bootstrapFD != 0 {
		if *bootstrapFD != 3 {
			log.Fatal("invalid bootstrap pipe")
		}
		pipe := os.NewFile(uintptr(*bootstrapFD), "runtime-bootstrap")
		bootstrap, err := runtimeauth.Read(pipe)
		_ = pipe.Close()
		if err != nil {
			log.Fatal("invalid runtime bootstrap")
		}
		conn, err := grpc.NewClient("unix://"+bootstrap.CoreSocket, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithUnaryInterceptor(runtimeauth.Client(bootstrap.AddonToCore)), grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(64*1024), grpc.MaxCallSendMsgSize(64*1024)))
		if err != nil {
			log.Fatal("query connection failed")
		}
		defer conn.Close()
		service.Queries = pb.NewCoreQueryClient(conn)
		options = append(options, grpc.UnaryInterceptor(runtimeauth.Server(bootstrap.CoreToAddon)))
	}
	server := grpc.NewServer(options...)
	pb.RegisterAddonRuntimeServer(server, service)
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
