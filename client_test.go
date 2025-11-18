package opayo

import (
	"testing"
	"time"
)

func TestFormatDate(t *testing.T) {
	testTime := time.Date(2025, 9, 11, 14, 30, 45, 0, time.UTC)
	expected := "11/09/2025 14:30:45"
	result := FormatDate(testTime)
	
	if result != expected {
		t.Errorf("FormatDate() = %s; want %s", result, expected)
	}
}

func TestParseDate(t *testing.T) {
	dateStr := "11/09/2025 14:30:45"
	result, err := ParseDate(dateStr)
	
	if err != nil {
		t.Errorf("ParseDate() error = %v", err)
	}
	
	if result.Day() != 11 || result.Month() != time.September || result.Year() != 2025 {
		t.Errorf("ParseDate() = %v; want day=11, month=September, year=2025", result)
	}
}

func TestGetSignature(t *testing.T) {
	elements := map[string]string{
		"command": "getBatchList",
		"vendor":  "testvendor",
		"user":    "testuser",
	}
	password := "testpass"
	
	signature := GetSignature(elements, password)
	
	if signature == "" {
		t.Error("GetSignature() returned empty string")
	}
	
	if len(signature) != 32 {
		t.Errorf("GetSignature() length = %d; want 32 (MD5 hash)", len(signature))
	}
}

func TestNewClient(t *testing.T) {
	client := NewClient()
	
	if client == nil {
		t.Error("NewClient() returned nil")
	}
	
	if client.mode != ModeSandbox {
		t.Errorf("NewClient() default mode = %s; want %s", client.mode, ModeSandbox)
	}
}

func TestClientModes(t *testing.T) {
	client := NewClient()
	
	client.SetLiveMode()
	if client.GetAPIURL() != LiveURL {
		t.Errorf("SetLiveMode() URL = %s; want %s", client.GetAPIURL(), LiveURL)
	}
	
	client.SetSandboxMode()
	if client.GetAPIURL() != SandboxURL {
		t.Errorf("SetSandboxMode() URL = %s; want %s", client.GetAPIURL(), SandboxURL)
	}
}
