package opayo

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/beevik/etree"
)

const (
	LiveURL    = "https://live.opayo.eu.elavon.com/access/access.htm"
	SandboxURL = "https://sandbox.opayo.eu.elavon.com/access/access.htm"
)

type Mode string

const (
	ModeLive    Mode = "live"
	ModeSandbox Mode = "sandbox"
)

type Client struct {
	mode       Mode
	httpClient *http.Client
}

func NewClient() *Client {
	return &Client{
		mode: ModeSandbox,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *Client) SetLiveMode() *Client {
	c.mode = ModeLive
	return c
}

func (c *Client) SetSandboxMode() *Client {
	c.mode = ModeSandbox
	return c
}

func (c *Client) GetAPIURL() string {
	if c.mode == ModeLive {
		return LiveURL
	}
	return SandboxURL
}

func CreateXML(elements map[string]string) string {
	doc := etree.NewDocument()
	
	// Add elements in a consistent order for signature generation
	keys := []string{"command", "vendor", "user", "password", "startdate", "enddate", "batchid", "authprocessor", "startrow", "endrow", "signature"}
	
	for _, key := range keys {
		if value, exists := elements[key]; exists {
			elem := doc.CreateElement(key)
			elem.SetText(value)
		}
	}
	
	xml, _ := doc.WriteToString()
	// Remove XML declaration
	xml = strings.TrimPrefix(xml, `<?xml version="1.0" encoding="UTF-8"?>`)
	return strings.TrimSpace(xml)
}

func GetSignature(elements map[string]string, password string) string {
	// Create a copy and add password
	elemsCopy := make(map[string]string)
	for k, v := range elements {
		if k != "signature" {
			elemsCopy[k] = v
		}
	}
	elemsCopy["password"] = password
	
	xml := CreateXML(elemsCopy)
	hash := md5.Sum([]byte(xml))
	return hex.EncodeToString(hash[:])
}

func (c *Client) SendRequest(elements map[string]string) ([]byte, error) {
	xml := CreateXML(elements)
	payload := fmt.Sprintf("<vspaccess>%s</vspaccess>", xml)
	
	data := url.Values{}
	data.Set("XML", payload)
	
	resp, err := c.httpClient.PostForm(c.GetAPIURL(), data)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}
	
	return body, nil
}

func FormatDate(t time.Time) string {
	return t.Format("02/01/2006 15:04:05")
}

func ParseDate(dateStr string) (time.Time, error) {
	// Opayo returns dates in format: dd/mm/yyyy HH:MM:SS.microseconds
	// Try with microseconds first
	t, err := time.ParseInLocation("02/01/2006 15:04:05.999999", dateStr, time.UTC)
	if err != nil {
		// Try without microseconds
		t, err = time.ParseInLocation("02/01/2006 15:04:05", dateStr, time.UTC)
		if err != nil {
			return time.Time{}, fmt.Errorf("failed to parse date %s: %w", dateStr, err)
		}
	}
	
	loc, _ := time.LoadLocation("Europe/London")
	return t.In(loc), nil
}

func GetDefaultStartDate() string {
	t := time.Now().AddDate(0, 0, -3)
	t = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
	return FormatDate(t)
}

func GetDefaultEndDate() string {
	t := time.Now().AddDate(0, 0, -3)
	t = time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 0, t.Location())
	return FormatDate(t)
}
