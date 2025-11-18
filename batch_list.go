package opayo

import (
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/beevik/etree"
)

const (
	MaxRowsPerRequest = 50
)

type GetBatchList struct {
	client            *Client
	config            *Config
	batchDetailClient *GetBatchDetail
}

func NewGetBatchList(config *Config) (*GetBatchList, error) {
	if config.Vendor == "" {
		return nil, fmt.Errorf("vendor is required")
	}
	if config.User == "" {
		return nil, fmt.Errorf("user is required")
	}
	if config.Password == "" {
		return nil, fmt.Errorf("password is required")
	}

	if config.StartDate == "" {
		config.StartDate = GetDefaultStartDate()
	}
	if config.EndDate == "" {
		config.EndDate = GetDefaultEndDate()
	}

	batchDetailClient, err := NewGetBatchDetail(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create batch detail client: %w", err)
	}

	return &GetBatchList{
		client:            NewClient(),
		config:            config,
		batchDetailClient: batchDetailClient,
	}, nil
}

func (g *GetBatchList) SetLiveMode() *GetBatchList {
	g.client.SetLiveMode()
	g.batchDetailClient.SetLiveMode()
	return g
}

func (g *GetBatchList) SetSandboxMode() *GetBatchList {
	g.client.SetSandboxMode()
	g.batchDetailClient.SetSandboxMode()
	return g
}

func (g *GetBatchList) SetStartDate(startDate string) *GetBatchList {
	g.config.StartDate = startDate
	return g
}

func (g *GetBatchList) SetEndDate(endDate string) *GetBatchList {
	g.config.EndDate = endDate
	return g
}

func (g *GetBatchList) Send() (map[string]Transaction, error) {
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
	
	payments := make(map[string]Transaction)
	
	root := doc.SelectElement("vspaccess")
	if root == nil {
		return nil, fmt.Errorf("invalid response: missing vspaccess element")
	}
	
	batches := root.SelectElement("batches")
	if batches == nil {
		return payments, nil
	}
	
	for _, batch := range batches.SelectElements("batch") {
		batchPayments, err := g.processBatch(batch)
		if err != nil {
			log.Printf("Error processing batch: %v", err)
			continue
		}
		
		for k, v := range batchPayments {
			payments[k] = v
		}
	}
	
	return payments, nil
}

func (g *GetBatchList) processBatch(batch *etree.Element) (map[string]Transaction, error) {
	payments := make(map[string]Transaction)
	
	batchIDStr := batch.SelectElement("batchid")
	if batchIDStr == nil {
		return nil, fmt.Errorf("missing batchid")
	}
	batchID, err := strconv.Atoi(batchIDStr.Text())
	if err != nil {
		return nil, fmt.Errorf("invalid batchid: %w", err)
	}
	
	authProcessorElem := batch.SelectElement("authprocessorname")
	if authProcessorElem == nil {
		return nil, fmt.Errorf("missing authprocessorname")
	}
	authProcessorName := authProcessorElem.Text()
	
	completedElem := batch.SelectElement("completed")
	if completedElem == nil {
		return nil, fmt.Errorf("missing completed")
	}
	settlementDate, err := ParseDate(completedElem.Text())
	if err != nil {
		return nil, fmt.Errorf("failed to parse settlement date: %w", err)
	}
	
	log.Printf("Processing batch: %d", batchID)
	
	transactionGroups := batch.SelectElement("transactiongroups")
	if transactionGroups == nil {
		return payments, nil
	}
	
	totalTransactions := 0
	for _, tg := range transactionGroups.SelectElements("transactiongroup") {
		paymentNumElem := tg.SelectElement("paymentnumber")
		if paymentNumElem != nil {
			num, err := strconv.Atoi(paymentNumElem.Text())
			if err == nil {
				totalTransactions += num
			}
		}
	}
	
	log.Printf("Total transactions in batch %d: %d", batchID, totalTransactions)
	
	// we will create chunks if total transactions > max rows per request
	if totalTransactions > MaxRowsPerRequest {

		for startRow := 1; startRow <= totalTransactions; startRow += MaxRowsPerRequest {
			endRow := startRow + MaxRowsPerRequest - 1
			if endRow > totalTransactions {
				endRow = totalTransactions
			}
			
			log.Printf("Fetching rows %d to %d", startRow, endRow)
			
			rows, err := g.getTransactionsFromResponse(batchID, authProcessorName, startRow, endRow, settlementDate)
			if err != nil {
				log.Printf("Error fetching transactions: %v", err)
				continue
			}
			
			for k, v := range rows {
				payments[k] = v
			}
		}
	} else {
		// if total transactions are < max rows per request then
		rows, err := g.getTransactionsFromResponse(batchID, authProcessorName, 0, MaxRowsPerRequest, settlementDate)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch transactions: %w", err)
		}
		
		for k, v := range rows {
			payments[k] = v
		}
	}
	
	return payments, nil
}

func (g *GetBatchList) getTransactionsFromResponse(batchID int, authProcessor string, startRow, endRow int, settlementDate time.Time) (map[string]Transaction, error) {
	g.batchDetailClient.SetBatchID(batchID)
	g.batchDetailClient.SetAuthProcessor(authProcessor)
	g.batchDetailClient.SetStartRow(startRow)
	g.batchDetailClient.SetEndRow(endRow)
	
	response, err := g.batchDetailClient.Send()
	if err != nil {
		return nil, fmt.Errorf("failed to get batch details: %w", err)
	}
	
	payments := make(map[string]Transaction)
	
	root := response.SelectElement("vspaccess")
	if root == nil {
		return payments, nil
	}
	
	transactions := root.SelectElement("transactions")
	if transactions == nil {
		return payments, nil
	}
	
	for _, txn := range transactions.SelectElements("transaction") {
		// excluding refunded transactions
		refundedElem := txn.SelectElement("refunded")
		if refundedElem != nil && refundedElem.Text() != "NO" {
			continue
		}
		
		vendorTxCodeElem := txn.SelectElement("vendortxcode")
		if vendorTxCodeElem == nil {
			continue
		}
		vendorTxCode := vendorTxCodeElem.Text()
		
		startedElem := txn.SelectElement("started")
		var startedTime time.Time
		if startedElem != nil {
			parsed, err := ParseDate(startedElem.Text())
			if err == nil {
				startedTime = parsed
			}
		}
		
		vpsTxIDElem := txn.SelectElement("vpstxid")
		vpsTxID := ""
		if vpsTxIDElem != nil {
			vpsTxID = vpsTxIDElem.Text()
		}
		
		transaction := Transaction{
			VendorTxCode: vendorTxCode,
			Started:      startedTime,
			Completed:    settlementDate,
			VPSTxID:      vpsTxID,
			BatchID:      batchID,
		}
		
		payments[vendorTxCode] = transaction
	}
	
	return payments, nil
}

func (g *GetBatchList) buildElements() map[string]string {
	elements := map[string]string{
		"command":   "getBatchList",
		"vendor":    g.config.Vendor,
		"user":      g.config.User,
		"startdate": g.config.StartDate,
		"enddate":   g.config.EndDate,
	}
	
	return elements
}
