package solver

import "testing"

func TestEvaluate(t *testing.T) {
	allow := Policy{Statement: []Statement{{Effect: "Allow", Action: []string{"s3:Get*"}, Resource: []string{"*"}}}}
	deny := Policy{Statement: []Statement{{Effect: "Deny", Action: []string{"s3:GetObject"}, Resource: []string{"*"}}}}
	if !Evaluate([]Policy{allow}, "s3:GetObject", "arn:aws:s3:::b/k").Allowed {
		t.Fatal("wildcard allow failed")
	}
	if Evaluate([]Policy{allow}, "s3:PutObject", "arn:aws:s3:::b/k").Allowed {
		t.Fatal("implicit deny failed")
	}
	if Evaluate([]Policy{allow, deny}, "s3:GetObject", "arn:aws:s3:::b/k").Allowed {
		t.Fatal("explicit deny must win")
	}
}
