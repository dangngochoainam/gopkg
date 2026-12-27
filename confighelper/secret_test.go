package confighelper

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

const sentinel = "SENTINEL"

type secretHolder struct {
	Password Secret
}

func TestSecretNeverPrintsItsValue(t *testing.T) {
	s := Secret(sentinel)
	holder := secretHolder{Password: s}

	for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%x", "%d"} {
		if out := fmt.Sprintf(verb, s); out != "***" {
			t.Errorf("%s = %q, want ***", verb, out)
		}
		for _, v := range []any{holder, &holder} {
			if out := fmt.Sprintf(verb, v); !strings.Contains(out, "***") || strings.Contains(out, sentinel) {
				t.Errorf("%s of %T = %q", verb, v, out)
			}
		}
	}

	b, err := json.Marshal(holder)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != `{"Password":"***"}` {
		t.Errorf("json = %s", b)
	}

	var buf bytes.Buffer
	core := zapcore.NewCore(zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig()), zapcore.AddSync(&buf), zapcore.DebugLevel)
	zap.New(core).Sugar().Infow("config", "holder", &holder, "secret", s)
	if out := buf.String(); strings.Contains(out, sentinel) || strings.Count(out, "***") != 2 {
		t.Errorf("zap = %s", out)
	}
}

func TestSecretReveal(t *testing.T) {
	if got := Secret(sentinel).Reveal(); got != sentinel {
		t.Errorf("Reveal() = %q", got)
	}
}
