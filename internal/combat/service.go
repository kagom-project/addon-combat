package combat

import (
	"bytes"
	"context"
	"encoding/json"
	"io"

	pb "game-platform-poc/protocol/gen/addonv1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const ProtocolVersion = "1"

type Service struct {
	pb.UnimplementedAddonRuntimeServer
	Version string
	Damage  int64
}

func (s *Service) Describe(ctx context.Context, r *pb.DescribeRequest) (*pb.DescribeResponse, error) {
	if r.GetProtocolVersion() != ProtocolVersion {
		return nil, status.Error(codes.FailedPrecondition, "protocol mismatch")
	}
	return &pb.DescribeResponse{AddonId: "combat", AddonVersion: s.Version, ProtocolVersion: ProtocolVersion, ActionIds: []string{"combat.attack"}}, nil
}

type attackParameters struct {
	TargetID string `json:"targetId"`
}
type effectInvocation struct {
	actor, target string
	cost, damage  int64
}

// ExecuteAction dispatches an action, which selects an effect inside this process.
func (s *Service) ExecuteAction(ctx context.Context, r *pb.ExecuteActionRequest) (*pb.ExecuteActionResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, status.FromContextError(err).Err()
	}
	if r.GetRequestId() == "" || r.GetActionId() != "combat.attack" || r.GetGameDefinitionVersion() != "poc-1" {
		return nil, status.Error(codes.InvalidArgument, "unsupported action or definition")
	}
	invocation, rejection, err := s.attack(r)
	if err != nil {
		return nil, err
	}
	if rejection != "" {
		return &pb.ExecuteActionResponse{Result: &pb.ExecuteActionResponse_Rejected{Rejected: &pb.ActionRejection{ReasonCode: rejection}}}, nil
	}
	return &pb.ExecuteActionResponse{Result: &pb.ExecuteActionResponse_Plan{Plan: applyDamage(invocation)}}, nil
}

func (s *Service) attack(r *pb.ExecuteActionRequest) (effectInvocation, string, error) {
	var p attackParameters
	dec := json.NewDecoder(bytes.NewReader(r.ParametersJson))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		return effectInvocation{}, "", status.Error(codes.InvalidArgument, "invalid parameters")
	}
	if dec.Decode(new(any)) != io.EOF || p.TargetID == "" || p.TargetID == r.ActorId {
		return effectInvocation{}, "", status.Error(codes.InvalidArgument, "invalid target")
	}
	stats := map[string]map[string]int64{}
	for _, a := range r.Actors {
		if a == nil || a.ActorId == "" || stats[a.ActorId] != nil {
			return effectInvocation{}, "", status.Error(codes.InvalidArgument, "invalid snapshot")
		}
		stats[a.ActorId] = map[string]int64{}
		for _, v := range a.Stats {
			if v == nil {
				return effectInvocation{}, "", status.Error(codes.InvalidArgument, "invalid stat")
			}
			if _, ok := stats[a.ActorId][v.StatId]; ok {
				return effectInvocation{}, "", status.Error(codes.InvalidArgument, "duplicate stat")
			}
			stats[a.ActorId][v.StatId] = v.Value
		}
	}
	en, hasEN := stats[r.ActorId]["en"]
	hp, hasHP := stats[p.TargetID]["hp"]
	if !hasEN || !hasHP {
		return effectInvocation{}, "", status.Error(codes.InvalidArgument, "missing snapshot")
	}
	if en < 10 {
		return effectInvocation{}, "INSUFFICIENT_EN", nil
	}
	if hp <= 0 {
		return effectInvocation{}, "TARGET_DEFEATED", nil
	}
	damage := s.Damage
	if damage > hp {
		damage = hp
	}
	return effectInvocation{r.ActorId, p.TargetID, 10, damage}, "", nil
}

func applyDamage(e effectInvocation) *pb.EffectPlan {
	adjust := func(actor, stat string, delta int64) *pb.Mutation {
		return &pb.Mutation{Operation: &pb.Mutation_AdjustStat{AdjustStat: &pb.AdjustStat{ActorId: actor, StatId: stat, Delta: delta}}}
	}
	payload, _ := json.Marshal(map[string]string{"actorId": e.actor, "targetId": e.target})
	return &pb.EffectPlan{Mutations: []*pb.Mutation{adjust(e.actor, "en", -e.cost), adjust(e.target, "hp", -e.damage)}, Events: []*pb.EventIntent{{Type: "combat.attack", PayloadJson: payload}}, Outcome: "hit"}
}
