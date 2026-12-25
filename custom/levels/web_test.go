package levels

import (
	"context"
	"testing"

	"github.com/botlabs-gg/yagpdb/v2/common"
	"github.com/botlabs-gg/yagpdb/v2/lib/discordgo"
	"github.com/botlabs-gg/yagpdb/v2/lib/dstate"
)

func TestCanGrantRewards(t *testing.T) {
	const low, own, high = 10, 20, 30
	g := &dstate.GuildSet{
		GuildState: dstate.GuildState{ID: 1, OwnerID: 99},
		Roles:      []discordgo.Role{{ID: low, Position: 1}, {ID: own, Position: 5}, {ID: high, Position: 9}},
	}
	editor := &discordgo.Member{User: &discordgo.User{ID: 2}, Roles: []int64{own}}
	ctx := context.WithValue(context.Background(), common.ContextKeyUserMember, editor)
	saved := []Reward{{Level: 50, Role: high}}

	cases := []struct {
		name    string
		rewards []Reward
		want    bool
	}{
		{"role below the editor", []Reward{{Level: 1, Role: low}}, true},
		{"empty row", []Reward{{}}, true},
		{"role above the editor", []Reward{{Level: 1, Role: low}, {Level: 2, Role: high}}, false},
		{"saved reward unchanged", []Reward{{Level: 50, Role: high}, {Level: 1, Role: low}}, true},
		{"saved role moved to an easier level", []Reward{{Level: 1, Role: high}}, false},
	}
	for _, c := range cases {
		if got := canGrantRewards(ctx, g, saved, c.rewards); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
