package webhook

import "testing"

func TestSignAndVerify(t *testing.T) {
	body := []byte(`{"type":"payment.transfer"}`)
	signature := Sign("whsec_test", 1_700_000_000, body)
	if !Verify("whsec_test", 1_700_000_000, body, signature) {
		t.Fatal("signature did not verify")
	}
	if Verify("wrong", 1_700_000_000, body, signature) {
		t.Fatal("wrong secret verified")
	}
	if Verify("whsec_test", 1_700_000_001, body, signature) {
		t.Fatal("a different timestamp verified")
	}
	if Verify("whsec_test", 1_700_000_000, []byte(`{}`), signature) {
		t.Fatal("a different body verified")
	}
}
