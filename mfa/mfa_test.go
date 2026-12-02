package mfa

import (
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
)

func TestMFA_GenerateAndVerify(t *testing.T) {
	manager := NewManager("TestIssuer")

	// 1. Generate Secret
	secret, err := manager.GenerateSecret("user@gostack.dev")
	if err != nil {
		t.Fatalf("failed to generate secret: %v", err)
	}

	if secret.Secret == "" {
		t.Error("expected secret to be non-empty")
	}

	// 2. Generate Base64 QR Image
	qr, err := secret.QRImageBase64(200, 200)
	if err != nil {
		t.Fatalf("failed to generate QR code data URL: %v", err)
	}

	if qr == "" {
		t.Error("expected base64 QR URL to be non-empty")
	}

	// 3. Verify Valid Code
	code, err := totp.GenerateCode(secret.Secret, time.Now())
	if err != nil {
		t.Fatalf("failed to generate standard verification code: %v", err)
	}

	if !manager.Verify(code, secret.Secret) {
		t.Error("expected valid passcode verification to pass")
	}

	// 4. Verify Invalid Code
	if manager.Verify("123456", secret.Secret) {
		t.Error("expected invalid passcode verification to fail")
	}
}

func TestMFA_VerifyWithSkew(t *testing.T) {
	manager := NewManager("TestIssuer")
	secret, err := manager.GenerateSecret("skew@gostack.dev")
	if err != nil {
		t.Fatalf("failed to generate secret: %v", err)
	}

	// Code from 30 seconds ago (1 step behind) should fail with skew=0 and pass with skew=1
	prevCode, err := totp.GenerateCode(secret.Secret, time.Now().UTC().Add(-30*time.Second))
	if err != nil {
		t.Fatalf("failed to generate previous-step code: %v", err)
	}

	if manager.VerifyWithSkew(prevCode, secret.Secret, 0) {
		t.Error("expected previous-step passcode to fail when skew=0")
	}
	if !manager.VerifyWithSkew(prevCode, secret.Secret, 1) {
		t.Error("expected previous-step passcode to pass when skew=1")
	}
	if manager.VerifyWithSkew("000000", secret.Secret, 1) {
		t.Error("expected invalid passcode to fail even with skew=1")
	}
}
