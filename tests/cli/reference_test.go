package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/clinoline/cli"
	"github.com/craftbyte-dev/clinoline/svy"
)

func TestFormatReferenceCoversEveryDirective(t *testing.T) {
	r := run(t, "", "help", "format")
	if r.code != cli.OK || !strings.HasPrefix(r.stdout, "A survey file is read a line at a time.") {
		t.Fatalf("help format gave %+v", r)
	}
	described := map[string]bool{}
	for _, line := range strings.Split(r.stdout, "\n") {
		if strings.HasPrefix(line, "  ") && !strings.HasPrefix(line, "      ") {
			described[strings.Fields(line)[0]] = true
		}
	}
	keywords := svy.Keywords()
	if len(keywords) < 20 {
		t.Fatalf("only %d keywords: %v", len(keywords), keywords)
	}
	for _, k := range keywords {
		if !described[k] {
			t.Errorf("the format reference does not describe %q", k)
		}
	}
	for k := range described {
		found := false
		for _, kw := range keywords {
			found = found || kw == k
		}
		if !found {
			t.Errorf("the format reference describes %q, which the reader does not know", k)
		}
	}
}

func TestKeywordsAreSorted(t *testing.T) {
	k := svy.Keywords()
	for i := 1; i < len(k); i++ {
		if k[i-1] >= k[i] {
			t.Errorf("%q before %q", k[i-1], k[i])
		}
	}
	r := run(t, "", "help")
	if !strings.Contains(r.stdout, `"clinoline help format"`) {
		t.Errorf("help does not point at the format reference\n%s", r.stdout)
	}
}
