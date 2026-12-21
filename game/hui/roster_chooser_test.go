package hui

import (
	"testing"

	"github.com/MobRulesGames/haunts/base"
	"github.com/MobRulesGames/haunts/gin"
	"github.com/MobRulesGames/haunts/gui"
)

func TestRosterChooserCompletesOnce(t *testing.T) {
	base.SetDatadir(t.TempDir()) // for the log
	completed := 0
	rc := RosterChooser{
		selector:    func(int, map[int]bool, bool) bool { return true },
		on_complete: func(map[int]bool) { completed++ },
	}
	rc.render.done = gui.Region{Dims: gui.Dims{Dx: 10, Dy: 10}}

	click := func(amt float64) gin.OsEvent {
		return gin.OsEvent{KeyId: gin.MouseLButton, Press_amt: amt, X: 5, Y: 5}
	}
	// A double click, both of them arrive before the widget can be removed.
	groups := gin.Make().Think(1, false, []gin.OsEvent{click(1), click(0), click(1), click(0)})
	for _, group := range groups {
		rc.Respond(nil, gui.EventGroup{EventGroup: group})
	}
	if completed != 1 {
		t.Errorf("completed %d times, want 1", completed)
	}
}
