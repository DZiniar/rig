package policy

import (
	"testing"

	"rig/internal/core"
)

func TestCheckReadOnly(t *testing.T) {
	e := Engine{Mode: ReadOnly}

	if d := e.Check("aws.sts.get-caller-identity", core.RiskRead); !d.Allowed {
		t.Fatalf("read call should be allowed, got %+v", d)
	}
	if d := e.Check("aws.s3.delete-bucket", core.RiskDestructive); d.Permitted() {
		t.Fatalf("destructive call must be blocked in read-only, got %+v", d)
	}
	if d := e.Check("file.write", core.RiskWrite); d.Permitted() {
		t.Fatalf("write call must be blocked in read-only, got %+v", d)
	}
}

func TestCheckAsk(t *testing.T) {
	e := Engine{Mode: Ask}

	if d := e.Check("file.write", core.RiskWrite); !d.RequiresApproval {
		t.Fatalf("write call should require approval, got %+v", d)
	}
	if d := e.Check("file.read", core.RiskRead); !d.Allowed {
		t.Fatalf("read call should be allowed without asking, got %+v", d)
	}
}

func TestDenyAndAllowWin(t *testing.T) {
	e := Engine{Mode: Allow, Deny: []string{"aws.iam.*"}}
	if d := e.Check("aws.iam.delete-user", core.RiskDestructive); d.Permitted() {
		t.Fatalf("deny rule must win over allow mode, got %+v", d)
	}

	e = Engine{Mode: ReadOnly, Allow: []string{"aws.s3.put-object"}}
	if d := e.Check("aws.s3.put-object", core.RiskWrite); !d.Allowed {
		t.Fatalf("allow rule must open a write call, got %+v", d)
	}
}

func TestParseMode(t *testing.T) {
	for _, in := range []string{"read-only", "ASK", " allow "} {
		if _, err := ParseMode(in); err != nil {
			t.Fatalf("ParseMode(%q): %v", in, err)
		}
	}
	if _, err := ParseMode("yolo"); err == nil {
		t.Fatal("unknown mode must be rejected")
	}
}
