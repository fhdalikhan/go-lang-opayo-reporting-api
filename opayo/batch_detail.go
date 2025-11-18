package opayo

import (
	"fmt"
	"strconv"

	"github.com/beevik/etree"
)

type GetBatchDetail struct {
	client        *Client
	config        *Config
	batchID       int
	authProcessor string
	startRow      int
	endRow        int
}

func NewGetBatchDetail(config *Config) (*GetBatchDetail, error) {
	if config.Vendor == "" {
		return nil, fmt.Errorf("vendor is required")
	}
	if config.User == "" {
		return nil, fmt.Errorf("user is required")
	}
	if config.Password == "" {
		return nil, fmt.Errorf("password is required")
	}

	return &GetBatchDetail{
		client: NewClient(),
		config: config,
	}, nil
}

func (g *GetBatchDetail) SetLiveMode() *GetBatchDetail {
	g.client.SetLiveMode()
	return g
}

func (g *GetBatchDetail) SetSandboxMode() *GetBatchDetail {
	g.client.SetSandboxMode()
	return g
}

func (g *GetBatchDetail) SetBatchID(batchID int) *GetBatchDetail {
	g.batchID = batchID
	return g
}

func (g *GetBatchDetail) SetAuthProcessor(authProcessor string) *GetBatchDetail {
	g.authProcessor = authProcessor
	return g
}

func (g *GetBatchDetail) SetStartRow(startRow int) *GetBatchDetail {
	g.startRow = startRow
	return g
}

func (g *GetBatchDetail) SetEndRow(endRow int) *GetBatchDetail {
	g.endRow = endRow
	return g
}

func (g *GetBatchDetail) Send() (*etree.Document, error) {
	elements := g.buildElements()
	
	signature := GetSignature(elements, g.config.Password)
	elements["signature"] = signature
	
	body, err := g.client.SendRequest(elements)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	
	doc := etree.NewDocument()
	if err := doc.ReadFromBytes(body); err != nil {
		return nil, fmt.Errorf("failed to parse XML response: %w", err)
	}
	
	return doc, nil
}

func (g *GetBatchDetail) buildElements() map[string]string {
	elements := map[string]string{
		"command":       "getBatchDetail",
		"vendor":        g.config.Vendor,
		"user":          g.config.User,
		"batchid":       strconv.Itoa(g.batchID),
		"authprocessor": g.authProcessor,
		"startrow":      strconv.Itoa(g.startRow),
		"endrow":        strconv.Itoa(g.endRow),
	}
	
	return elements
}

func (g *GetBatchDetail) GetElements() map[string]string {
	return g.buildElements()
}
