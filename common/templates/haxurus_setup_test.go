package templates

// Haxurus fork: test setup kept in its own file so upstream changes never conflict.
// common starts a service tracker that writes to Redis every 5 seconds: on a slow
// machine these tests outlast the first tick and crashed on a nil pool.

import (
	"github.com/botlabs-gg/yagpdb/v2/common"
	"github.com/botlabs-gg/yagpdb/v2/common/config"
)

func init() {
	config.Load()
	_ = common.InitTestRedis()
}
