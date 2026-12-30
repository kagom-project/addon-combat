package combat

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/kagom-project/addons-sdk/combatconfig"
	"github.com/kagom-project/addons-sdk/registration"
	"google.golang.org/protobuf/proto"
	"io"

	pb "github.com/kagom-project/addons-sdk/gen/addonv1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const ProtocolVersion = "1"

type Service struct {
	pb.UnimplementedAddonRuntimeServer
	Version string
	Damage  int64
	Queries pb.CoreQueryClient
}

func (s *Service) Describe(ctx context.Context, r *pb.DescribeRequest) (*pb.DescribeResponse, error) {
	if r.GetProtocolVersion() == registration.RuntimeVersion && s.Queries != nil {
		return &pb.DescribeResponse{AddonId: "combat", AddonVersion: s.Version, ProtocolVersion: registration.RuntimeVersion, ActionIds: []string{"combat.attack"}, RequestedCapabilities: []string{"stats.read", "stats.adjust"}, Actions: []*pb.ActionDefinition{registration.CombatAction()}}, nil
	}
	if r.GetProtocolVersion() != ProtocolVersion {
		return nil, status.Error(codes.FailedPrecondition, "protocol mismatch")
	}
	return &pb.DescribeResponse{AddonId: "combat", AddonVersion: s.Version, ProtocolVersion: ProtocolVersion, ActionIds: []string{"combat.attack"}}, nil
}

type attackParameters struct {
	TargetID string `json:"targetId"`
}
type effectInvocation struct {
	actor, target          string
	energyStat, healthStat string
	cost, damage           int64
}

// ExecuteAction dispatches an action, which selects an effect inside this process.
func (s *Service) ExecuteAction(ctx context.Context, r *pb.ExecuteActionRequest) (*pb.ExecuteActionResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, status.FromContextError(err).Err()
	}
	if r.GetRequestId() == "" || r.GetActionId() != "combat.attack" || r.GetGameDefinitionVersion() == "" {
		return nil, status.Error(codes.InvalidArgument, "unsupported action or definition")
	}
	if r.ContextHandle != "" {
		var missing bool
		var err error
		r, missing, err = s.queryActors(ctx, r)
		if err != nil {
			return nil, err
		}
		if missing {
			return &pb.ExecuteActionResponse{Result: &pb.ExecuteActionResponse_Rejected{Rejected: &pb.ActionRejection{ReasonCode: "TARGET_UNAVAILABLE"}}}, nil
		}
	} else if s.Queries != nil {
		return nil, status.Error(codes.FailedPrecondition, "execution context required")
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

// queryActors uses only the Core-issued handle and registered binding names.
// No local DB or caller-supplied snapshots are accepted on the typed path.
func (s *Service) queryActors(ctx context.Context, r *pb.ExecuteActionRequest) (*pb.ExecuteActionRequest, bool, error) {
	if s.Queries == nil || len(r.Actors) != 0 {
		return nil, false, status.Error(codes.InvalidArgument, "invalid execution context")
	}
	var input struct {
		TargetActorID string `json:"targetActorId"`
	}
	if combatconfig.Decode(r.ParametersJson, &input) != nil || input.TargetActorID == "" || input.TargetActorID == r.ActorId {
		return nil, false, status.Error(codes.InvalidArgument, "invalid action input")
	}
	var rules combatconfig.Rules
	if combatconfig.Decode(r.RulesJson, &rules) != nil || rules.Validate() != nil {
		return nil, false, status.Error(codes.InvalidArgument, "invalid rules")
	}
	actors, stats := map[string]string{}, map[string]string{}
	for _, b := range r.ActorBindings {
		if b == nil || b.Name == "" || actors[b.Name] != "" {
			return nil, false, status.Error(codes.InvalidArgument, "invalid bindings")
		}
		actors[b.Name] = b.ActorId
	}
	for _, b := range r.StatBindings {
		if b == nil || b.Name == "" || stats[b.Name] != "" {
			return nil, false, status.Error(codes.InvalidArgument, "invalid bindings")
		}
		stats[b.Name] = b.StatId
	}
	if len(actors) != 2 || len(stats) != 2 || actors["source"] != r.ActorId || actors["target"] != input.TargetActorID || stats["costStat"] != rules.EnergyStat || stats["damageStat"] != rules.HealthStat {
		return nil, false, status.Error(codes.InvalidArgument, "invalid bindings")
	}
	request := proto.Clone(r).(*pb.ExecuteActionRequest)
	request.ParametersJson, _ = json.Marshal(attackParameters{TargetID: input.TargetActorID})
	for _, pair := range [][2]string{{"source", "costStat"}, {"target", "damageStat"}} {
		parameters, _ := json.Marshal(map[string]any{"actorBinding": pair[0], "statSlots": []string{pair[1]}})
		result, err := s.Queries.Query(ctx, &pb.QueryRequest{ContextHandle: r.ContextHandle, QueryId: "core.actor.get", ParametersJson: parameters})
		if err != nil {
			return nil, false, err
		}
		if result == nil {
			return nil, false, status.Error(codes.Internal, "missing query result")
		}
		switch value := result.Result.(type) {
		case *pb.QueryResponse_NotFound:
			if value.NotFound == nil || value.NotFound.ActorId != actors[pair[0]] {
				return nil, false, status.Error(codes.Internal, "invalid query result")
			}
			return nil, true, nil
		case *pb.QueryResponse_Found:
			a := value.Found
			if a == nil || a.ActorId != actors[pair[0]] || a.Version == 0 || len(a.Stats) != 1 || a.Stats[0] == nil || a.Stats[0].StatId != stats[pair[1]] {
				return nil, false, status.Error(codes.Internal, "invalid query result")
			}
			request.Actors = append(request.Actors, proto.Clone(a).(*pb.ActorSnapshot))
		default:
			return nil, false, status.Error(codes.Internal, "missing query result branch")
		}
	}
	return request, false, nil
}

func (s *Service) attack(r *pb.ExecuteActionRequest) (effectInvocation, string, error) {
	rules := combatconfig.Rules{Profile: "combat.rules.v1", EnergyStat: "en", HealthStat: "hp", Cost: 10, Damage: combatconfig.Integer(s.Damage)}
	legacy := len(r.RulesJson) == 0 || bytes.Equal(bytes.TrimSpace(r.RulesJson), []byte(`{}`))
	if legacy {
		if r.GameDefinitionVersion != "poc-1" {
			return effectInvocation{}, "", status.Error(codes.InvalidArgument, "unsupported definition")
		}
	} else {
		rules = combatconfig.Rules{}
		if len(r.RulesJson) > 65536 || combatconfig.Decode(r.RulesJson, &rules) != nil || combatconfig.Require(r.RulesJson, "profile", "energyStat", "healthStat", "energyFloor", "healthFloor", "cost", "damage") != nil {
			return effectInvocation{}, "", status.Error(codes.InvalidArgument, "invalid rules")
		}
	}
	if rules.Validate() != nil {
		return effectInvocation{}, "", status.Error(codes.InvalidArgument, "invalid rules")
	}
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
	en, hasEN := stats[r.ActorId][rules.EnergyStat]
	hp, hasHP := stats[p.TargetID][rules.HealthStat]
	if !hasEN || !hasHP {
		return effectInvocation{}, "", status.Error(codes.InvalidArgument, "missing snapshot")
	}
	if en < int64(rules.EnergyFloor) || hp < int64(rules.HealthFloor) {
		return effectInvocation{}, "", status.Error(codes.InvalidArgument, "snapshot below floor")
	}
	if en-int64(rules.EnergyFloor) < int64(rules.Cost) {
		return effectInvocation{}, "INSUFFICIENT_EN", nil
	}
	if hp <= int64(rules.HealthFloor) {
		return effectInvocation{}, "TARGET_DEFEATED", nil
	}
	damage := int64(rules.Damage)
	if damage > hp-int64(rules.HealthFloor) {
		damage = hp - int64(rules.HealthFloor)
	}
	return effectInvocation{r.ActorId, p.TargetID, rules.EnergyStat, rules.HealthStat, int64(rules.Cost), damage}, "", nil
}

func applyDamage(e effectInvocation) *pb.EffectPlan {
	adjust := func(actor, stat string, delta int64) *pb.Mutation {
		return &pb.Mutation{Operation: &pb.Mutation_AdjustStat{AdjustStat: &pb.AdjustStat{ActorId: actor, StatId: stat, Delta: delta}}}
	}
	payload, _ := json.Marshal(map[string]string{"actorId": e.actor, "targetId": e.target})
	return &pb.EffectPlan{Mutations: []*pb.Mutation{adjust(e.actor, e.energyStat, -e.cost), adjust(e.target, e.healthStat, -e.damage)}, Events: []*pb.EventIntent{{Type: "combat.attack", PayloadJson: payload}}, Outcome: "hit"}
}
