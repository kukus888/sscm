package main

import (
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

//go:embed web
var webResources embed.FS

//go:embed web/static
var staticResources embed.FS

func webServer() {
	r := gin.Default()
	// Load HTML templates from embedded filesystem
	LoadHTMLFromEmbedFS(r, webResources, "*")
	staticFS, err := fs.Sub(staticResources, "web/static") // Strip the web/static from the front
	if err != nil {
		panic("Failed to create sub filesystem: " + err.Error())
	}
	r.StaticFS("/static", http.FS(staticFS))
	// Define application state
	var billingItems *[]BillingItem
	var selloutItems *[]SelloutItem
	var customers *map[string]Customer
	var outputXLSXpath string
	// Define routes
	r.GET("/index", func(c *gin.Context) {
		c.Redirect(http.StatusFound, "/")
	})
	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "web/index.html", gin.H{})
	})
	// Ingest and upload files
	r.GET("/ingest", func(c *gin.Context) {
		c.HTML(http.StatusOK, "web/ingest.html", gin.H{})
	})
	r.POST("/upload", func(ctx *gin.Context) {
		billingFile, err := ctx.FormFile("billingFile")
		if err != nil {
			CustomErrorHandler(ctx, "Failed to upload billing file", err)
			return
		}
		selloutFile, err := ctx.FormFile("selloutFile")
		if err != nil {
			CustomErrorHandler(ctx, "Failed to upload sellout file", err)
			return
		}
		// Save the files to a temporary location
		outputXLSXpath = "tmp/" + billingFile.Filename
		if err := ctx.SaveUploadedFile(billingFile, outputXLSXpath); err != nil {
			CustomErrorHandler(ctx, "Failed to save billing file", err)
			return
		}
		if err := ctx.SaveUploadedFile(selloutFile, "tmp/"+selloutFile.Filename); err != nil {
			CustomErrorHandler(ctx, "Failed to save sellout file", err)
			return
		}
		// Process the uploaded file
		billingItems, err = GetBillingItemsFromBillingFile("tmp/" + billingFile.Filename)
		if err != nil {
			CustomErrorHandler(ctx, "Failed to process billing file", err)
			return
		}
		fmt.Printf("Processed %d billing items\n", len(*billingItems))
		selloutItems, err = GetSelloutItemsFromSelloutFile("tmp/" + selloutFile.Filename)
		if err != nil {
			CustomErrorHandler(ctx, "Failed to process sellout file", err)
			return
		}
		fmt.Printf("Processed %d sellout items\n", len(*selloutItems))
		// Redirect to prompt page
		ctx.Header("HX-Redirect", "/prompt")
		ctx.Status(http.StatusNoContent)
	})
	r.GET("/prompt", func(ctx *gin.Context) {
		// Parse customer list from billing items
		if billingItems == nil || selloutItems == nil {
			CustomErrorHandler(ctx, "No billing or sellout items available", fmt.Errorf("billingItems or selloutItems is nil"))
			return
		}
		customersProc := make(map[string]Customer)
		for _, item := range *billingItems {
			if customer, ok := customersProc[item.SoldTo]; ok {
				customer.RecordCount++
				customersProc[item.SoldTo] = customer
			} else {
				customersProc[item.SoldTo] = Customer{
					Name:        item.SoldToName,
					ID:          item.SoldTo,
					RecordCount: 1,
				}
			}
		}
		customers = &customersProc
		// Render the prompt page with billing and sellout items
		ctx.HTML(http.StatusOK, "web/prompt.html", gin.H{
			"billingItems": &billingItems,
			"selloutItems": &selloutItems,
			"customers":    customers,
		})
	})
	var tasks map[string]CustomerTask
	// Process selected customers
	r.POST("/process", func(ctx *gin.Context) {
		selectedCustomers := ctx.PostFormArray("customers") // An array od customer IDs
		if len(selectedCustomers) == 0 {
			CustomErrorHandler(ctx, "No customers selected", fmt.Errorf("selectedCustomers is empty"))
			return
		}
		fmt.Printf("Selected customers: %v\n", selectedCustomers)
		// Filter billing items based on selected customers
		var customerTasks = make(map[string]CustomerTask)
		for _, customerID := range selectedCustomers {
			customer := (*customers)[customerID]
			// Filter billing items based on customer ID
			var filteredBillingItems []BillingItem
			for _, item := range *billingItems {
				if item.SoldTo == customer.ID {
					filteredBillingItems = append(filteredBillingItems, item)
				}
			}
			// Filter sellout items based on customer ID
			var filteredSelloutItems []SelloutItem
			for _, item := range *selloutItems {
				if item.SoldTo == customer.ID {
					filteredSelloutItems = append(filteredSelloutItems, item)
				}
			}
			// Create a new CustomerTask for the selected customer
			customerTasks[customerID] = CustomerTask{
				Customer:     customer,
				BillingItems: filteredBillingItems,
				SelloutItems: filteredSelloutItems,
			}
		}
		tasks = customerTasks
		// Redirect to output page
		ctx.Header("HX-Redirect", "/output")
		ctx.Status(http.StatusNoContent)
	})
	r.GET("/output", func(c *gin.Context) {
		if billingItems == nil || selloutItems == nil {
			CustomErrorHandler(c, "No billing or sellout items available", fmt.Errorf("billingItems or selloutItems is nil"))
			return
		}
		timeStart := time.Now()
		for _, task := range tasks {
			fmt.Printf("Processing customer: %s\n", task.Customer.Name)
			processedBillingItems, err := ProcessSelloutItems(task.SelloutItems, task.BillingItems)
			if err != nil {
				CustomErrorHandler(c, fmt.Sprintf("Failed to process sellout items for customer %s", task.Customer.Name), err)
				return
			}
			task.ProcessedBillingItems = *processedBillingItems
			tasks[task.Customer.ID] = task // Update the task with processed items
			fmt.Printf("Processed customer: %s\n", task.Customer.Name)
		}
		// Render the output page with billing and sellout items
		elapsed := time.Since(timeStart)
		c.HTML(http.StatusOK, "web/output.html", gin.H{
			"elapsedSecs": fmt.Sprintf("%.2f", elapsed.Seconds()),
			"tasks":       tasks,
		})
	})
	r.GET("/downloadAll", func(ctx *gin.Context) {
		customerId := ctx.Param("id")
		if customerId == "" {
			CustomErrorHandler(ctx, "Customer ID is required", fmt.Errorf("customerId is empty"))
			return
		}
		_, exists := tasks[customerId]
		if !exists {
			CustomErrorHandler(ctx, "Customer task not found", fmt.Errorf("task for customer %s not found", customerId))
			return
		}
		// Copy the output file to a new file so we dont overwrite the original file
		//outputXLSXpath := fmt.Sprintf("output_%s.xlsx", customerId)
		//UpdateAllCustomersTasksToExcel(outputXLSXpath, tasks)
		ctx.FileAttachment("output.xlsx", "output.xlsx")
	})
	r.Run(":8080") // listen and serve on
}

type Customer struct {
	Name        string
	ID          string
	RecordCount int
}

type CustomerTask struct {
	Customer              Customer
	BillingItems          []BillingItem
	SelloutItems          []SelloutItem
	ProcessedBillingItems []BillingItem
}

// CustomErrorHandler handles errors by rendering a custom error page. Aborts the request to prevent further processing.
func CustomErrorHandler(c *gin.Context, errorMessage string, err error) {
	c.HTML(http.StatusInternalServerError, "web/error.html", gin.H{
		"errorMessage": errorMessage,
		"errorDetail":  err.Error(),
	})
	c.Abort()
}

// LoadHTMLFromEmbedFS loads HTML templates from an embedded filesystem and sets them in the Gin engine.
func LoadHTMLFromEmbedFS(engine *gin.Engine, embedFS embed.FS, pattern string) {
	root := template.New("")
	tmpl := template.Must(root, LoadAndAddToRoot(engine.FuncMap, root, embedFS, pattern))
	engine.SetHTMLTemplate(tmpl)
}

func LoadAndAddToRoot(funcMap template.FuncMap, rootTemplate *template.Template, embedFS embed.FS, pattern string) error {
	pattern = strings.ReplaceAll(pattern, ".", "\\.")
	pattern = strings.ReplaceAll(pattern, "*", ".*")

	err := fs.WalkDir(embedFS, ".", func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		if matched, _ := regexp.MatchString(pattern, path); !d.IsDir() && matched {
			data, readErr := embedFS.ReadFile(path)
			if readErr != nil {
				return readErr
			}
			t := rootTemplate.New(path).Funcs(funcMap)
			if _, parseErr := t.Parse(string(data)); parseErr != nil {
				return parseErr
			}
		}
		return nil
	})
	return err
}
