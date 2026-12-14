package recipes

import "testing"

func TestConfirmed(t *testing.T) {
	for answer, want := range map[string]bool{"y\n": true, "yes\n": true, " Y ": true, "n\n": false, "": false, "nay\n": false, "yess": false, "maybe": false} {
		if confirmed(answer) != want {
			t.Errorf("confirmed(%q) should be %v", answer, want)
		}
	}
}
