package wikitm

import (
	"strings"
	"testing"
)

func TestScriptDefinesWIKITM(t *testing.T) {
	if !strings.Contains(Script, "window.WIKITM") {
		t.Error("Script does not define window.WIKITM")
	}
}

func TestFrameScriptNamesFrame(t *testing.T) {
	got := FrameScript("wikitm-html-0123")
	if !strings.Contains(got, `wikitmFrame:"wikitm-html-0123"`) {
		t.Errorf("FrameScript = %q", got)
	}
	// a stray </script> would cut it off
	if strings.Count(got, "</script>") != 1 {
		t.Errorf("FrameScript has a stray end tag: %q", got)
	}
}
