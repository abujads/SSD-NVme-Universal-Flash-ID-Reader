package main

import (
	"net/url"
	"strings"
	"testing"
)

func TestTrainingWhatsAppURL(t *testing.T) {
	u, err := url.Parse(trainingWhatsAppURL())
	if err != nil {
		t.Fatal(err)
	}
	if u.Scheme != "https" || u.Host != "wa.me" || u.Path != "/919824144698" || u.User != nil || u.Fragment != "" {
		t.Fatal(u)
	}
	q := u.Query()
	if len(q) != 1 || len(q["text"]) != 1 || q.Get("text") != trainingMessage {
		t.Fatal(q)
	}
	if strings.Contains(strings.ToLower(trainingMessage), "onlineiti") {
		t.Fatal("unexpected brand")
	}
}
func TestTrainingHint(t *testing.T) {
	for _, f := range []string{"SMI", "Phison", "Maxio", "Realtek", "Yeestor"} {
		if !strings.Contains(trainingHint(f), "SSD / NVMe") {
			t.Fatal(f)
		}
	}
	if !strings.Contains(trainingHint(""), "HDD") {
		t.Fatal("general training hint")
	}
}
