package levels

import (
	"context"
	_ "embed"
	"net/http"
	"slices"

	"github.com/botlabs-gg/yagpdb/v2/common"
	"github.com/botlabs-gg/yagpdb/v2/common/cplogs"
	"github.com/botlabs-gg/yagpdb/v2/lib/dstate"
	"github.com/botlabs-gg/yagpdb/v2/web"
	"goji.io"
	"goji.io/pat"
)

var (
	//go:embed assets/levels.html
	settingsHTML string
	//go:embed assets/levels_leaderboard.html
	leaderboardHTML string
)

var panelLogKeyUpdatedSettings = cplogs.RegisterActionFormat(&cplogs.ActionFormat{
	Key: "custom_levels_settings_updated", FormatString: "Updated level system settings",
})

const publicLeaderboardSize = 100

var _ web.Plugin = (*Plugin)(nil)

// Form is the settings form: the whole configuration.
type Form struct {
	Config `valid:"traverse"`
}

func (p *Plugin) InitWeb() {
	web.AddHTMLTemplate("custom/levels/assets/levels.html", settingsHTML)
	web.AddHTMLTemplate("custom/levels/assets/levels_leaderboard.html", leaderboardHTML)
	web.AddSidebarItem(web.SidebarCategoryFun, &web.SidebarItem{
		Name: "Livelli",
		URL:  "levels",
		Icon: "fas fa-trophy",
	})

	mux := goji.SubMux()
	web.CPMux.Handle(pat.New("/levels"), mux)
	web.CPMux.Handle(pat.New("/levels/*"), mux)
	mux.Use(web.RequireBotMemberMW) // for the role pickers

	getHandler := web.RenderHandler(handleGetSettings, "cp_custom_levels")
	mux.Handle(pat.Get(""), getHandler)
	mux.Handle(pat.Get("/"), getHandler)
	postHandler := web.ControllerPostHandler(handlePostSettings, getHandler, Form{})
	mux.Handle(pat.Post(""), postHandler)
	mux.Handle(pat.Post("/"), postHandler)

	web.ServerPublicMux.Handle(pat.Get("/levels"), web.RenderHandler(handlePublicLeaderboard, "cp_custom_levels_leaderboard"))
}

func handleGetSettings(w http.ResponseWriter, r *http.Request) interface{} {
	activeGuild, tmpl := web.GetBaseCPContextData(r.Context())

	conf, err := LoadConfig(activeGuild.ID)
	web.CheckErr(tmpl, err, "Failed loading the settings", web.CtxLogger(r.Context()).Error)
	tmpl["Levels"] = conf

	return tmpl
}

func handlePostSettings(w http.ResponseWriter, r *http.Request) (web.TemplateData, error) {
	ctx := r.Context()
	activeGuild, tmpl := web.GetBaseCPContextData(ctx)
	conf := ctx.Value(common.ContextKeyParsedForm).(*Form).Config

	saved, err := LoadConfig(activeGuild.ID)
	if err != nil {
		return tmpl, err
	}
	if !canGrantRewards(ctx, activeGuild, saved.Rewards, conf.Rewards) {
		return tmpl, web.NewPublicError("Puoi scegliere come premio solo ruoli sotto il tuo ruolo più alto")
	}

	if err := SaveConfig(activeGuild.ID, &conf); err != nil {
		return tmpl, err
	}
	go cplogs.RetryAddEntry(web.NewLogEntryFromContext(ctx, panelLogKeyUpdatedSettings))
	return tmpl, nil
}

// canGrantRewards applies the control panel rule for roles the bot hands out: editors
// can only pick roles below their own. Rewards already saved are left alone. The
// grantable:"true" tag does the same but does not reach structs inside a slice.
func canGrantRewards(ctx context.Context, g *dstate.GuildSet, saved, rewards []Reward) bool {
	for _, r := range rewards {
		if r.Role != 0 && !slices.Contains(saved, r) && !web.EditorIsAboveRole(ctx, g, r.Role) {
			return false
		}
	}
	return true
}

// LeaderboardRow is one line of the public leaderboard.
type LeaderboardRow struct {
	Position     int
	Level        int
	VoiceMinutes int64
	*UserStats
}

func handlePublicLeaderboard(w http.ResponseWriter, r *http.Request) interface{} {
	activeGuild, tmpl := web.GetBaseCPContextData(r.Context())

	// LoadConfig always returns a config (the defaults on error), which the
	// template needs.
	conf, err := LoadConfig(activeGuild.ID)
	tmpl["Levels"] = conf
	if web.CheckErr(tmpl, err, "Failed loading the settings", web.CtxLogger(r.Context()).Error) {
		return tmpl
	}
	if !conf.Enabled || !conf.PublicLeaderboard {
		return tmpl
	}

	users, err := TopUsers(r.Context(), activeGuild.ID, 0, publicLeaderboardSize)
	if web.CheckErr(tmpl, err, "Failed loading the leaderboard", web.CtxLogger(r.Context()).Error) {
		return tmpl
	}
	rows := make([]LeaderboardRow, 0, len(users))
	for i, u := range users {
		rows = append(rows, LeaderboardRow{Position: i + 1, Level: conf.LevelForXP(u.XP), VoiceMinutes: u.VoiceSeconds / 60, UserStats: u})
	}
	tmpl["LeaderboardRows"] = rows
	return tmpl
}
