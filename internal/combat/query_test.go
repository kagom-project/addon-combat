package combat

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/kagom-project/addons-sdk/combatconfig"
	pb "github.com/kagom-project/addons-sdk/gen/addonv1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type queryClient func(context.Context, *pb.QueryRequest) (*pb.QueryResponse, error)

func (f queryClient) Query(ctx context.Context, r *pb.QueryRequest, _ ...grpc.CallOption) (*pb.QueryResponse, error) {
	return f(ctx, r)
}

func TestQueryResultBranchesAndTechnicalErrors(t *testing.T) {
	for _, mode := range []string{"found", "not-found", "missing-oneof", "technical-error", "supplied-snapshot", "missing-context"} {
		t.Run(mode, func(t *testing.T) {
			calls := 0
			s := &Service{Version: "1.0.0", Damage: 40, Queries: queryClient(func(_ context.Context, r *pb.QueryRequest) (*pb.QueryResponse, error) {
				calls++
				if r.ContextHandle != "opaque" || r.QueryId != "core.actor.get" {
					t.Fatal("wrong query envelope")
				}
				if mode == "technical-error" {
					return nil, status.Error(codes.Unavailable, "query failed")
				}
				if mode == "missing-oneof" {
					return &pb.QueryResponse{}, nil
				}
				var p struct {
					ActorBinding string   `json:"actorBinding"`
					StatSlots    []string `json:"statSlots"`
				}
				if combatconfig.Decode(r.ParametersJson, &p) != nil {
					t.Fatal("invalid query parameters")
				}
				id, stat, value := "actor-A", "game.en", int64(30)
				if p.ActorBinding == "target" {
					id, stat, value = "actor-B", "game.hp", 100
				}
				if mode == "not-found" {
					return &pb.QueryResponse{Result: &pb.QueryResponse_NotFound{NotFound: &pb.ActorNotFound{ActorId: id}}}, nil
				}
				return &pb.QueryResponse{Result: &pb.QueryResponse_Found{Found: &pb.ActorSnapshot{ActorId: id, Version: 1, Stats: []*pb.StatValue{{StatId: stat, Value: value}}}}}, nil
			})}
			rules, _ := json.Marshal(combatconfig.Rules{Profile: "combat.rules.v1", EnergyStat: "game.en", HealthStat: "game.hp", Cost: 10, Damage: 40})
			r := &pb.ExecuteActionRequest{RequestId: "one", ActionId: "combat.attack", ActorId: "actor-A", ParametersJson: []byte(`{"targetActorId":"actor-B"}`), GameDefinitionVersion: "revision-1", RulesJson: rules, ContextHandle: "opaque", ActorBindings: []*pb.ResolvedActorBinding{{Name: "source", ActorId: "actor-A"}, {Name: "target", ActorId: "actor-B"}}, StatBindings: []*pb.ResolvedStatBinding{{Name: "costStat", StatId: "game.en"}, {Name: "damageStat", StatId: "game.hp"}}}
			if mode == "supplied-snapshot" {
				r.Actors = []*pb.ActorSnapshot{{ActorId: "actor-A"}}
			}
			if mode == "missing-context" {
				r.ContextHandle = ""
			}
			result, err := s.ExecuteAction(context.Background(), r)
			switch mode {
			case "found":
				if err != nil || result.GetPlan().GetOutcome() != "hit" || calls != 2 || len(result.GetPlan().Mutations) != 2 {
					t.Fatal(result, err, calls)
				}
			case "not-found":
				if err != nil || result.GetRejected().GetReasonCode() != "TARGET_UNAVAILABLE" {
					t.Fatal(result, err)
				}
			case "technical-error":
				if status.Code(err) != codes.Unavailable {
					t.Fatal(err)
				}
			default:
				if err == nil {
					t.Fatal("malformed request/result accepted", result)
				}
			}
		})
	}
}
