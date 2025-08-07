package main

import (
	"fmt"
	"regexp"

	"github.com/xuri/excelize/v2"
)

type SelloutItem struct {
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
	SelloutQty            int     `excel:"Sell-out qty"`
	SupportPerPiece       int     `excel:"Support/PC"`
	TotalSupport          int     `excel:"Total support"`
	ExchangeRate          float64 `excel:"EX.rate"`
}

func ProcessSelloutItems(selloutItems []SelloutItem, billingItems []BillingItem) (*[]BillingItem, error) {
	// Process the sellout items as needed
	for selloutItemIndex, selloutItem := range selloutItems {
		// For each sellout item, find the corresponding billing item
		selloutItemLeft := selloutItem.SelloutQty
		fmt.Printf("Processing Sellout Item: Material=%s, SelloutQty=%d, items left=%d\n", selloutItem.Material, selloutItem.SelloutQty, selloutItemLeft)
		for i, billingItem := range billingItems {
			if billingItem.Material == selloutItem.Material {
				fmt.Printf("  Found exact matching Billing Item: Material=%s, BillingQty=%d, PcsLeft=%d\n", billingItem.Material, billingItem.BillingQty, billingItem.PcsLeft)
				// Calculate the PcsLeft based on the billing quantity and sellout quantity
				// Check if were not going into the negative
				if selloutItemLeft > billingItem.PcsLeft {
					// There is not enough billing quantity to cover the sellout
					// Take as much as we can
					fmt.Printf("  Not enough billing quantity for Material=%s, need %d pcs, taking %d pcs\n", billingItem.Material, selloutItemLeft, billingItem.PcsLeft)
					selloutItemLeft -= billingItem.PcsLeft
					billingItem.PcsLeft = 0
				} else {
					// There is definitely more in the billing item than we need
					fmt.Printf("  Sufficient billing quantity for Material=%s, need %d pcs, taking %d pcs\n", billingItem.Material, selloutItemLeft, selloutItemLeft)
					billingItem.PcsLeft -= selloutItemLeft
					selloutItemLeft = 0
				}
				// Reinsert into slice
				billingItems[i] = billingItem
				break
			}
		}
		fmt.Printf("  Remaining sellout pcs left after first pass: %d\n", selloutItemLeft)
		if selloutItemLeft > 0 {
			// Handle case where no matching billing item is found, or not enough billing quantity
			// We will try to find a suitable replacement, by material
			fmt.Printf("  Not enough billing quantity for Material=%s, SelloutQty=%d, items left=%d\n", selloutItem.Material, selloutItem.SelloutQty, selloutItemLeft)
			// All materials have code XX-ABBBCDDEFFF, we can substitue for XX-ABBB***EFFF
			regex := fmt.Sprintf("^%s(...).*%s$", selloutItem.Material[:7], selloutItem.Material[10:])
			re := regexp.MustCompile(regex)
			for billingItemIndex, billingItem := range billingItems {
				matches := re.FindAllStringSubmatch(billingItem.Material, -1)
				if len(matches) > 0 && billingItem.PcsLeft > 0 {
					// We found a match, we can use this billing item as a substitute
					fmt.Printf("  Found substitute Billing Item: Material=%s, BillingQty=%d\n", billingItem.Material, billingItem.BillingQty)
					if selloutItemLeft > billingItem.PcsLeft {
						// There is not enough billing quantity to cover the sellout
						fmt.Printf("  Not enough substitute billing quantity for Material=%s, need %d pcs, taking %d pcs\n", billingItem.Material, selloutItemLeft, billingItem.PcsLeft)
						selloutItemLeft -= billingItem.PcsLeft
						billingItem.PcsLeft = 0
						// Reinsert into slice
						billingItems[billingItemIndex] = billingItem
					} else {
						// There is definitely more in the billing item than we need
						fmt.Printf("  Sufficient substitute billing quantity for Material=%s, need %d pcs, taking %d pcs\n", billingItem.Material, selloutItemLeft, selloutItemLeft)
						billingItem.PcsLeft -= selloutItemLeft
						selloutItemLeft = 0
						// Reinsert into slice
						billingItems[billingItemIndex] = billingItem
						break
					}
				}
			}
		}
		// Reinsert into slice
		selloutItems[selloutItemIndex] = selloutItem

		fmt.Printf(" Processed Sellout Item: Material=%s, SelloutQty=%d, SelloutLeft=%d\n",
			selloutItem.Material, selloutItem.SelloutQty, selloutItemLeft)
		if selloutItemLeft > 0 {
			return nil, fmt.Errorf("not enough billing quantity for Material=%s, SelloutQty=%d, items left=%d",
				selloutItem.Material, selloutItem.SelloutQty, selloutItemLeft)
		}
	}
	// Print the results
	// Print table of all Sellout Items
	fmt.Println("Sellout Items")
	fmt.Printf("%-20s %-15s %-15s\n", "Material", "SelloutQty", "BillingQty")
	for _, item := range selloutItems {
		fmt.Printf("%-20s %-15d %-15d\n", item.Material, item.SelloutQty, item.BillingQty)
	}

	// Print table of all Billing Items
	fmt.Println("\nBilling Items")
	fmt.Printf("%-20s %-15s %-15s\n", "Material", "BillingQty", "PcsLeft")
	for _, billingItem := range billingItems {
		fmt.Printf("%-20s %-15d %-15d\n", billingItem.Material, billingItem.BillingQty, billingItem.PcsLeft)
	}
	return &billingItems, nil
}

func GetSelloutItemsFromSelloutFile(filename string) (*[]SelloutItem, error) {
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
	var items []SelloutItem

	for _, row := range rows[1:] {
		item := SelloutItem{}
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
			case "Sell-out qty":
				fmt.Sscanf(cell, "%d", &item.SelloutQty)
			case "Support/PC":
				fmt.Sscanf(cell, "%d", &item.SupportPerPiece)
			case "Total support":
				fmt.Sscanf(cell, "%d", &item.TotalSupport)
			case "EX.rate":
				fmt.Sscanf(cell, "%f", &item.ExchangeRate)
			}
		}
		items = append(items, item)
	}
	return &items, nil
}
