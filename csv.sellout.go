package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func GetSelloutItemsFromCSV(filename string) (*[]SelloutItem, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open CSV file: %v", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.Comma = ',' // or ';' depending on your CSV format

	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV: %v", err)
	}

	if len(records) < 2 {
		return nil, fmt.Errorf("CSV file must have at least header and one data row")
	}

	headers := records[0]
	var items []SelloutItem

	for i, row := range records[1:] {
		if len(row) != len(headers) {
			fmt.Printf("Warning: Row %d has different number of columns than headers, skipping\n", i+2)
			continue
		}

		item := SelloutItem{}

		for colIdx, cell := range row {
			header := strings.TrimSpace(headers[colIdx])
			cell = strings.TrimSpace(cell)

			switch header {
			case "Sold-To":
				item.SoldTo = cell
			case "Sold-To Name":
				item.SoldToName = cell
			case "Sales Org.":
				item.SalesOrg = cell
			case "Billing No.":
				item.BillingNo = cell
			case "Billing Date":
				item.BillingDate = cell
			case "Material":
				item.Material = cell
			case "Material Description":
				item.MaterialDescription = cell
			case "Unit":
				item.Unit = cell
			case "Billing Qty":
				if cell != "" {
					if val, err := strconv.Atoi(cell); err == nil {
						item.BillingQty = val
					}
				}
			case "Currency":
				item.Currency = cell
			case "Unit Price":
				if cell != "" {
					if val, err := strconv.ParseFloat(cell, 64); err == nil {
						item.UnitPrice = val
					}
				}
			case "Net Amount":
				if cell != "" {
					if val, err := strconv.ParseFloat(cell, 64); err == nil {
						item.NetAmount = val
					}
				}
			case "Tax Amount":
				if cell != "" {
					if val, err := strconv.ParseFloat(cell, 64); err == nil {
						item.TaxAmount = val
					}
				}
			case "Total Amount":
				if cell != "" {
					if val, err := strconv.ParseFloat(cell, 64); err == nil {
						item.TotalAmount = val
					}
				}
			case "(Loc.)Currency":
				item.LocCurrency = cell
			case "(Loc.)Unit Price":
				if cell != "" {
					if val, err := strconv.ParseFloat(cell, 64); err == nil {
						item.LocUnitPrice = val
					}
				}
			case "(Loc.)Net Amount":
				if cell != "" {
					if val, err := strconv.ParseFloat(cell, 64); err == nil {
						item.LocNetAmount = val
					}
				}
			case "(Loc.)Tax Amount":
				if cell != "" {
					if val, err := strconv.ParseFloat(cell, 64); err == nil {
						item.LocTaxAmount = val
					}
				}
			case "Tax Code":
				item.TaxCode = cell
			case "VAT Registration Number":
				item.VATRegistrationNumber = cell
			case "Sell-out Qty":
				if cell != "" {
					if val, err := strconv.Atoi(cell); err == nil {
						item.SelloutQty = val
					}
				}
			case "Support/PC":
				if cell != "" {
					if val, err := strconv.Atoi(cell); err == nil {
						item.SupportPerPiece = val
					}
				}
			case "Total support":
				if cell != "" {
					if val, err := strconv.Atoi(cell); err == nil {
						item.TotalSupport = val
					}
				}
			case "EX.rate":
				if cell != "" {
					if val, err := strconv.ParseFloat(cell, 64); err == nil {
						item.ExchangeRate = val
					}
				}
			}
		}
		items = append(items, item)
	}

	return &items, nil
}
