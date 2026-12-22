package actions_test

import (
	"testing"

	"github.com/MobRulesGames/haunts/game/actions"
	"github.com/MobRulesGames/haunts/game/status"
	"github.com/aarzilli/golua/lua"
)

func TestBasicAttackPush(t *testing.T) {
	tests := []struct {
		name string
		def  actions.BasicAttackDef
		want string
	}{
		{
			name: "heal",
			def:  actions.BasicAttackDef{Kind: status.Kind_HP, Target_allies: true, Conditions: []string{"First Aid"}},
			want: "HP|First Aid|true|false",
		},
		{
			name: "debuff",
			def:  actions.BasicAttackDef{Kind: status.Terror, Target_enemies: true, Conditions: []string{"Panic", "Dread"}},
			want: "Terror|Panic,Dread|false|true",
		},
		{
			name: "plain",
			def:  actions.BasicAttackDef{Kind: status.Brutal, Target_enemies: true},
			want: "Brutal||false|true",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			L := lua.NewState()
			defer L.Close()
			L.OpenLibs()
			a := actions.BasicAttack{BasicAttackDef: &tt.def}
			a.Push(L)
			L.SetGlobal("act")
			err := L.DoString(`got = act.Kind .. "|" .. table.concat(act.Conditions, ",") .. "|" .. tostring(act.Allies) .. "|" .. tostring(act.Enemies)`)
			if err != nil {
				t.Fatal(err)
			}
			L.GetGlobal("got")
			if got := L.ToString(-1); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
