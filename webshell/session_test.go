package webshell_test

import (
	"testing"

	"github.com/jesko-road/qwebshell/webshell"
)

func TestSession(t *testing.T) {
	sess, err := webshell.NewSession("0cfcd4393df6f48271a95d6a7e5022cb", "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1aWQiOjkxMzY5LCJhcHBUeXBlIjoyLCJhdXRoVHlwZSI6ImludGVybmFsIiwiYXV0aFVpZCI6OTEzNjksImF1dGhOYW1lIjoiOTEzNjkiLCJpYXQiOjE3Nzg3NjM5MTMyNTksImV4cCI6MTc3OTM2ODcxMzI1OX0.hTczgRG1UyL1hlDvFoMgmjFzX54gDYxkjyb3EKtVx38", &webshell.Options{})
	if err != nil {
		t.Fatal(err)
	}
	out, err := sess.Run("hostname")
	if err != nil {
		t.Fatal(err)
	}
	t.Log(out.RawOutput)
	t.Log(out.CleanOutput)
	t.Log(out.Command)
}
