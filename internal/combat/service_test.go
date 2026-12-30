package combat

import (
	"context"
	"testing"

	pb "github.com/kagom-project/addons-sdk/gen/addonv1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func validRequest() *pb.ExecuteActionRequest {
	return &pb.ExecuteActionRequest{RequestId: "r1", ActionId: "combat.attack", ActorId: "actor-001", ParametersJson: []byte(`{"targetId":"actor-002"}`), GameDefinitionVersion: "poc-1", Actors: []*pb.ActorSnapshot{{ActorId: "actor-001", Version: 1, Stats: []*pb.StatValue{{StatId: "en", Value: 30}}}, {ActorId: "actor-002", Version: 1, Stats: []*pb.StatValue{{StatId: "hp", Value: 100}}}}}
}
func TestAttackActionAndEffect(t *testing.T) {
	s := &Service{Version: "1.0.0", Damage: 40}
	description, err := s.Describe(context.Background(), &pb.DescribeRequest{ProtocolVersion: "1"})
	if err != nil || description.AddonId != "combat" {
		t.Fatal(description, err)
	}
	if _, err := s.Describe(context.Background(), &pb.DescribeRequest{ProtocolVersion: "2"}); status.Code(err) != codes.FailedPrecondition {
		t.Fatal(err)
	}
	result, err := s.ExecuteAction(context.Background(), validRequest())
	if err != nil {
		t.Fatal(err)
	}
	plan := result.GetPlan()
	if plan == nil || plan.Outcome != "hit" || len(plan.Mutations) != 2 || plan.Mutations[0].GetAdjustStat().Delta != -10 || plan.Mutations[1].GetAdjustStat().Delta != -40 {
		t.Fatal(result)
	}
	r := validRequest()
	r.Actors[0].Stats[0].Value = 9
	result, err = s.ExecuteAction(context.Background(), r)
	if err != nil || result.GetRejected().GetReasonCode() != "INSUFFICIENT_EN" {
		t.Fatal(result, err)
	}
	r = validRequest()
	r.Actors[1].Stats[0].Value = 0
	result, err = s.ExecuteAction(context.Background(), r)
	if err != nil || result.GetRejected().GetReasonCode() != "TARGET_DEFEATED" {
		t.Fatal(result, err)
	}
	r = validRequest()
	r.Actors[1].Stats[0].Value = 5
	result, err = s.ExecuteAction(context.Background(), r)
	if err != nil || result.GetPlan().Mutations[1].GetAdjustStat().Delta != -5 {
		t.Fatal(result, err)
	}
}
func TestMalformedInput(t *testing.T) {
	cases := map[string]func(*pb.ExecuteActionRequest){
		"unknown action":     func(r *pb.ExecuteActionRequest) { r.ActionId = "admin" },
		"unknown definition": func(r *pb.ExecuteActionRequest) { r.GameDefinitionVersion = "other" },
		"unknown parameter":  func(r *pb.ExecuteActionRequest) { r.ParametersJson = []byte(`{"targetId":"actor-002","damage":999}`) },
		"trailing json":      func(r *pb.ExecuteActionRequest) { r.ParametersJson = append(r.ParametersJson, []byte(` {}`)...) },
		"missing target":     func(r *pb.ExecuteActionRequest) { r.ParametersJson = []byte(`{}`) },
		"nil snapshot":       func(r *pb.ExecuteActionRequest) { r.Actors[0] = nil },
		"duplicate actor":    func(r *pb.ExecuteActionRequest) { r.Actors[1] = r.Actors[0] },
		"duplicate stat":     func(r *pb.ExecuteActionRequest) { r.Actors[0].Stats = append(r.Actors[0].Stats, r.Actors[0].Stats[0]) },
		"nil stat":           func(r *pb.ExecuteActionRequest) { r.Actors[0].Stats[0] = nil },
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			r := validRequest()
			change(r)
			_, err := (&Service{Damage: 40}).ExecuteAction(context.Background(), r)
			if status.Code(err) != codes.InvalidArgument {
				t.Fatal(err)
			}
		})
	}
}
