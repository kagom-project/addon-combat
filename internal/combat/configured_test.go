package combat

import (
	"context"
	"strings"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const configuredRules = `{"profile":"combat.rules.v1","energyStat":"stamina","healthStat":"life","energyFloor":"5","healthFloor":"10","cost":"15","damage":"40"}`

func TestConfiguredRulesAndFloors(t *testing.T) {
	r := validRequest()
	r.GameDefinitionVersion = "demo-1"
	r.RulesJson = []byte(configuredRules)
	r.Actors[0].Stats[0].StatId = "stamina"
	r.Actors[1].Stats[0].StatId = "life"
	r.Actors[1].Stats[0].Value = 20
	s := &Service{Damage: 999} // configured rules override the legacy link-time value.
	res, err := s.ExecuteAction(context.Background(), r)
	if err != nil || res.GetPlan().Mutations[0].GetAdjustStat().Delta != -15 || res.GetPlan().Mutations[1].GetAdjustStat().Delta != -10 {
		t.Fatal(res, err)
	}
	r.Actors[0].Stats[0].Value = 19
	res, err = s.ExecuteAction(context.Background(), r)
	if err != nil || res.GetRejected().GetReasonCode() != "INSUFFICIENT_EN" {
		t.Fatal(res, err)
	}
	for _, raw := range []string{
		strings.Replace(configuredRules, `"cost":"15"`, `"cost":15`, 1),
		strings.Replace(configuredRules, `"energyFloor":"5",`, "", 1),
		strings.Replace(configuredRules, `"cost":"15"`, `"cost":"-1"`, 1),
		strings.Replace(configuredRules, `"cost":"15"`, `"cost":"15","cost":"20"`, 1),
		strings.Replace(configuredRules, `"healthFloor":"10"`, `"healthFloor":null`, 1),
	} {
		r.RulesJson = []byte(raw)
		if _, err = s.ExecuteAction(context.Background(), r); status.Code(err) != codes.InvalidArgument {
			t.Fatal(raw, err)
		}
	}
}
