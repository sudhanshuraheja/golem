package logger

import (
	"bytes"
	"strings"
	"testing"

	"github.com/fatih/color"
)

func TestLevelsAndText(t *testing.T) {
	var out bytes.Buffer
	log := NewCLILogger(4, 6)
	log.out = &out
	log.Debug("a").Msgf("hidden")
	log.Info("a").Msgf("%s is %d%%", "disk", 90)
	log.Error("b").Msgf("broke")
	got := out.String()
	if strings.Contains(got, "hidden") || !strings.Contains(got, "disk is 90%") || !strings.Contains(got, "broke") {
		t.Fatalf("unexpected output: %q", got)
	}
}

func TestColour(t *testing.T) {
	defer func(was bool) { color.NoColor = was }(color.NoColor)
	color.NoColor = false
	if got := Cyan("100% done"); !strings.HasPrefix(got, "\x1b[36m100% done\x1b[") {
		t.Fatalf("got %q", got)
	}
	color.NoColor = true
	if got := RedBold("%d%%", 5); got != "5%" {
		t.Fatalf("got %q", got)
	}
}
