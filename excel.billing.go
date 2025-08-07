package main

import (
	"fmt"

	"github.com/xuri/excelize/v2"
)

type BillingItem struct {
	SoldTo                string  `excel:"Sold-to"`
	SoldToName            string  `excel:"Sold-to Name"`
	SalesOrg              string  `excel:"Sales Org."`
	BillingNo             string  `excel:"Billing No."`
	BillingDate           string  `excel:"Billing Date"`
	Material              string  `excel:"Material"`
	MaterialDescription   string  `excel:"Material Description"`
	Unit                  string  `excel:"Unit"`
	BillingQty            int     `excel:"Billing Qty"`
	Currency              string  `excel:"Currency"`
	UnitPrice             float64 `excel:"Unit Price"`
	NetAmount             float64 `excel:"Net Amount"`
	TaxAmount             float64 `excel:"Tax Amount"`
	TotalAmount           float64 `excel:"Total Amount"`
	LocCurrency           string  `excel:"(Loc.)Currency"`
	LocUnitPrice          float64 `excel:"(Loc.)Unit Price"`
	LocNetAmount          float64 `excel:"(Loc.)Net Amount"`
	LocTaxAmount          float64 `excel:"(Loc.)Tax Amount"`
	TaxCode               string  `excel:"Tax Code"`
	VATRegistrationNumber string  `excel:"VAT Registration Number"`
	PcsLeft               int     `excel:"Pcs left"`
	Bonus                 int     `excel:"Bonus"`
}

func UpdateAllCustomersTasksToExcel(filename string, tasks []CustomerTask) error {
	// For each customer, open the source billing excel, and overwrite the PcsLeft column with the processed billing items
	for _, customer := range tasks {
		UpdateBillingItemsToExcel(filename, customer.ProcessedBillingItems)
	}
	return nil
}

func UpdateBillingItemsToExcel(filename string, items []BillingItem) error {
	return nil // Placeholder for the actual implementation
}

func GetBillingItemsFromBillingFile(filename string) (*[]BillingItem, error) {
	f, err := excelize.OpenFile(filename)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := f.Close(); err != nil {
			fmt.Println(err)
		}
	}()
	// Init vars
	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, fmt.Errorf("no sheets found in file")
	}
	// Assuming the first sheet is the one we want
	rows, err := f.GetRows(sheets[0])
	if err != nil {
		return nil, err
	}
	if len(rows) < 2 {
		return nil, fmt.Errorf("not enough rows in sheet")
	}
	headers := rows[0]
	var items []BillingItem

	for _, row := range rows[1:] {
		item := BillingItem{}
		for colIdx, cell := range row {
			if colIdx >= len(headers) {
				continue
			}
			header := headers[colIdx]
			switch header {
			case "Sold-to":
				item.SoldTo = cell
			case "Sold-to Name":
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
				fmt.Sscanf(cell, "%d", &item.BillingQty)
			case "Currency":
				item.Currency = cell
			case "Unit Price":
				fmt.Sscanf(cell, "%f", &item.UnitPrice)
			case "Net Amount":
				fmt.Sscanf(cell, "%f", &item.NetAmount)
			case "Tax Amount":
				fmt.Sscanf(cell, "%f", &item.TaxAmount)
			case "Total Amount":
				fmt.Sscanf(cell, "%f", &item.TotalAmount)
			case "(Loc.)Currency":
				item.LocCurrency = cell
			case "(Loc.)Unit Price":
				fmt.Sscanf(cell, "%f", &item.LocUnitPrice)
			case "(Loc.)Net Amount":
				fmt.Sscanf(cell, "%f", &item.LocNetAmount)
			case "(Loc.)Tax Amount":
				fmt.Sscanf(cell, "%f", &item.LocTaxAmount)
			case "Tax Code":
				item.TaxCode = cell
			case "VAT Registration Number":
				item.VATRegistrationNumber = cell
			case "Pcs left":
				if cell != "" {
					fmt.Sscanf(cell, "%d", &item.PcsLeft)
				} else {
					item.PcsLeft = item.BillingQty
				}
			case "Bonus":
				fmt.Sscanf(cell, "%d", &item.Bonus)
			}
		}
		items = append(items, item)
	}
	return &items, nil
}
