package security

import (
	"bytes"
	"testing"
	"time"
)

func TestPasswordHashAndPolicy(t *testing.T) {
	if err := ValidatePasswordPolicy("abc"); err == nil {
		t.Error("contraseña corta debe fallar")
	}
	if err := ValidatePasswordPolicy("abcdefgh"); err == nil {
		t.Error("contraseña sin mayúscula ni dígito debe fallar")
	}
	if err := ValidatePasswordPolicy("Taller2026"); err != nil {
		t.Errorf("contraseña válida falló: %v", err)
	}

	hash, err := HashPassword("Taller2026!")
	if err != nil {
		t.Fatal(err)
	}
	if !CheckPassword(hash, "Taller2026!") || CheckPassword(hash, "Incorrecta1") {
		t.Error("verificación bcrypt falló")
	}
}

func TestJWTRoundTrip(t *testing.T) {
	secret := []byte("super-secret-key-test")
	tok, err := IssueToken(secret, Claims{UserID: 7, Email: "mec@taller.com", Name: "Diego", Role: "mecanico", MFA: true}, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	claims, err := ParseToken(secret, tok)
	if err != nil {
		t.Fatalf("parse falló: %v", err)
	}
	if claims.UserID != 7 || claims.Role != "mecanico" || !claims.MFA {
		t.Errorf("claims inesperados: %+v", claims)
	}
	if _, err := ParseToken([]byte("otro-secreto"), tok); err == nil {
		t.Error("token con secreto incorrecto debe fallar")
	}
}

func TestTOTPAndFileCipher(t *testing.T) {
	sec := NewTOTPSecret()
	code, err := TOTPCode(sec, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if !VerifyTOTP(sec, code) {
		t.Error("código TOTP recién generado debe validarse")
	}

	fc, err := NewFileCipher("clave-prueba-aes-256")
	if err != nil {
		t.Fatal(err)
	}
	plain := []byte("Foto diagnostico motor cilindro 2")
	enc, err := fc.Encrypt(plain)
	if err != nil {
		t.Fatal(err)
	}
	dec, err := fc.Decrypt(enc)
	if err != nil || !bytes.Equal(plain, dec) {
		t.Errorf("descifrado AES-256-GCM falló: %v", err)
	}
	enc[len(enc)-1] ^= 0xff
	if _, err := fc.Decrypt(enc); err == nil {
		t.Error("archivo alterado debe fallar autenticación GCM")
	}
}
