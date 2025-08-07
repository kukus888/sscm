package main

import (
	"fmt"
	"path/filepath"
	"strings"
)

// Enhanced parser that handles both Excel and CSV files
func GetBillingItemsFromFile(filename string) (*[]BillingItem, error) {
	ext := strings.ToLower(filepath.Ext(filename))

	switch ext {
	case ".xlsx", ".xls":
		// Try Excel first
		items, err := GetBillingItemsFromBillingFile(filename)
		if err != nil {
			if strings.Contains(err.Error(), "zip") || strings.Contains(err.Error(), "encrypt") {
				return nil, fmt.Errorf("Excel file appears to be encrypted or corrupted. Please save as CSV format or decrypt the file first. Error: %v", err)
			}
			return nil, err
		}
		return items, nil
	case ".csv":
		// Handle CSV files
		return GetBillingItemsFromCSV(filename)
	default:
		return nil, fmt.Errorf("unsupported file format: %s. Please use .xlsx, .xls, or .csv files", ext)
	}
}

func GetSelloutItemsFromFile(filename string) (*[]SelloutItem, error) {
	ext := strings.ToLower(filepath.Ext(filename))

	switch ext {
	case ".xlsx", ".xls":
		// Try Excel first
		items, err := GetSelloutItemsFromSelloutFile(filename)
		if err != nil {
			if strings.Contains(err.Error(), "zip") || strings.Contains(err.Error(), "encrypt") {
				return nil, fmt.Errorf("Excel file appears to be encrypted or corrupted. Please save as CSV format or decrypt the file first. Error: %v", err)
			}
			return nil, err
		}
		return items, nil
	case ".csv":
		// Handle CSV files
		return GetSelloutItemsFromCSV(filename)
	default:
		return nil, fmt.Errorf("unsupported file format: %s. Please use .xlsx, .xls, or .csv files", ext)
	}
}
