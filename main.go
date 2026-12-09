package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"party-learn/ent"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	ctx := context.Background()

	client, err := ent.Open("sqlite3", "file:party-learn.db?_foreign_keys=1")
	if err != nil {
		log.Fatalf("failed opening connection: %v", err)
	}
	defer func() {
		_ = client.Close()
	}()

	if err := client.Schema.Create(ctx); err != nil {
		log.Fatalf("failed creating schema resources: %v", err)
	}

	now := time.Now()

	ptrStr := func(s *string) string {
		if s == nil {
			return ""
		}
		return *s
	}

	fmt.Println("=== Siebel-Inspired Party Model on Ent ===")
	fmt.Println()

	// ------------------------------------------------------------
	// 1. PARTIES (Silverston Party Model)
	// ------------------------------------------------------------
	fmt.Println("--- 1. PARTIES ---")

	acme, err := client.Party.Create().
		SetName("Acme Corporation").
		SetType("organization").
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed creating party Acme: %v", err)
	}
	fmt.Printf("Party: %s (id=%d, type=%s)\n", acme.Name, acme.ID, acme.Type)

	john, err := client.Party.Create().
		SetName("John Doe").
		SetType("person").
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed creating party John: %v", err)
	}
	fmt.Printf("Party: %s (id=%d, type=%s)\n", john.Name, john.ID, john.Type)

	// ------------------------------------------------------------
	// 2. ORGANIZATION & POSITION
	// ------------------------------------------------------------
	fmt.Println("\n--- 2. ORGANIZATION & POSITION ---")

	acmeOrg, err := client.PartyOrg.Create().
		SetLegalName("Acme Corporation Ltd").
		SetTaxID("US-12345678").
		SetIndustry("Manufacturing").
		SetParty(acme).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed creating org extension: %v", err)
	}
	fmt.Printf("PartyOrg: %s (tax_id=%s)\n", acmeOrg.LegalName, ptrStr(acmeOrg.TaxID))

	// Division
	salesDiv, err := client.OrganizationUnit.Create().
		SetName("Sales Division").
		SetCode("DIV-SALES").
		SetUnitType("division").
		SetParty(acme).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed creating org unit: %v", err)
	}
	fmt.Printf("OrgUnit: %s (code=%s)\n", salesDiv.Name, ptrStr(salesDiv.Code))

	// Department under division
	salesDept, err := client.OrganizationUnit.Create().
		SetName("North America Sales").
		SetCode("DEPT-NA-SALES").
		SetUnitType("department").
		SetParty(acme).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed creating dept: %v", err)
	}
	fmt.Printf("OrgUnit: %s (code=%s)\n", salesDept.Name, ptrStr(salesDept.Code))

	// Position
	salesMgrPos, err := client.Position.Create().
		SetName("Regional Sales Manager").
		SetTitle("RM").
		SetCode("POS-RM-001").
		SetLevel(3).
		AddOrgUnit(salesDept).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed creating position: %v", err)
	}
	fmt.Printf("Position: %s (code=%s, level=%d)\n", salesMgrPos.Name, ptrStr(salesMgrPos.Code), salesMgrPos.Level)

	// Position assignment
	johnPerson, err := client.PartyPerson.Create().
		SetFirstName("John").
		SetLastName("Doe").
		SetEmail("john.doe@example.com").
		SetParty(john).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed creating person extension: %v", err)
	}
	fmt.Printf("PartyPerson: %s %s (email=%s)\n",
		johnPerson.FirstName, johnPerson.LastName, ptrStr(johnPerson.Email))

	assign, err := client.PositionAssignment.Create().
		SetStartDate(now).
		SetPrimary(true).
		AddPosition(salesMgrPos).
		AddParty(john).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed creating position assignment: %v", err)
	}
	fmt.Printf("PositionAssignment: primary=%v\n", assign.Primary)

	// ------------------------------------------------------------
	// 3. PRODUCTS & PRICING
	// ------------------------------------------------------------
	fmt.Println("\n--- 3. PRODUCTS & PRICING ---")

	hwCat, err := client.ProductCategory.Create().
		SetName("Hardware").
		SetCode("CAT-HW").
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed creating category: %v", err)
	}
	fmt.Printf("ProductCategory: %s (code=%s)\n", hwCat.Name, ptrStr(hwCat.Code))

	laptop, err := client.Product.Create().
		SetName("UltraBook X1").
		SetCode("PROD-UBX1").
		SetProductType("good").
		SetListPrice(1299.99).
		SetCurrency("USD").
		SetCreatedAt(now).
		SetUpdatedAt(now).
		AddCategory(hwCat).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed creating product: %v", err)
	}
	fmt.Printf("Product: %s (code=%s, price=%.2f)\n", laptop.Name, ptrStr(laptop.Code), laptop.ListPrice)

	stdPriceList, err := client.PriceList.Create().
		SetName("Standard Price List 2026").
		SetCode("PL-2026-STD").
		SetCurrency("USD").
		SetStartDate(now).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed creating price list: %v", err)
	}
	fmt.Printf("PriceList: %s (code=%s)\n", stdPriceList.Name, ptrStr(stdPriceList.Code))

	priceItem, err := client.PriceListItem.Create().
		SetPrice(1199.00).
		SetCurrency("USD").
		SetStartDate(now).
		AddPriceList(stdPriceList).
		AddProduct(laptop).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed creating price list item: %v", err)
	}
	fmt.Printf("PriceListItem: price=%.2f\n", priceItem.Price)

	// ------------------------------------------------------------
	// 4. ASSETS
	// ------------------------------------------------------------
	fmt.Println("\n--- 4. ASSETS ---")

	laptopAsset, err := client.Asset.Create().
		SetSerialNumber("SN-UBX1-00123").
		SetDescription("John's laptop").
		SetStatus("active").
		AddProduct(laptop).
		AddOwner(john).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed creating asset: %v", err)
	}
	fmt.Printf("Asset: %s (serial=%s, status=%s)\n",
		laptopAsset.Description, ptrStr(laptopAsset.SerialNumber), laptopAsset.Status)

	// ------------------------------------------------------------
	// 5. ACTIVITIES
	// ------------------------------------------------------------
	fmt.Println("\n--- 5. ACTIVITIES ---")

	callActivity, err := client.Activity.Create().
		SetSubject("Follow-up call with Acme").
		SetActivityType("call").
		SetPriority("high").
		SetStatus("open").
		SetDescription("Discuss Q1 renewal").
		SetDueDate(now.Add(24 * time.Hour)).
		AddOwner(john).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed creating activity: %v", err)
	}
	fmt.Printf("Activity: %s (type=%s, priority=%s)\n",
		callActivity.Subject, callActivity.ActivityType, callActivity.Priority)

	// ------------------------------------------------------------
	// 6. SERVICE REQUEST
	// ------------------------------------------------------------
	fmt.Println("\n--- 6. SERVICE REQUEST ---")

	sr, err := client.ServiceRequest.Create().
		SetSrNumber("SR-2026-001").
		SetSubject("Laptop screen flickering").
		SetSrType("problem").
		SetSeverity("2").
		SetStatus("open").
		SetDescription("Screen flickers on boot").
		AddCustomer(acme).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed creating service request: %v", err)
	}
	fmt.Printf("ServiceRequest: %s (type=%s, severity=%s)\n",
		sr.SrNumber, sr.SrType, sr.Severity)

	// ------------------------------------------------------------
	// 7. QUOTE & ORDER
	// ------------------------------------------------------------
	fmt.Println("\n--- 7. QUOTE & ORDER ---")

	quote, err := client.Quote.Create().
		SetQuoteNumber("Q-2026-001").
		SetName("Q1 Renewal Quote").
		SetStatus("draft").
		SetTotalAmount(1199.00).
		SetCurrency("USD").
		SetCreatedAt(now).
		SetUpdatedAt(now).
		AddAccount(acme).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed creating quote: %v", err)
	}
	fmt.Printf("Quote: %s (number=%s, total=%.2f)\n",
		quote.Name, quote.QuoteNumber, quote.TotalAmount)

	quoteItem, err := client.QuoteItem.Create().
		SetQuantity(1).
		SetUnitPrice(1199.00).
		SetLineTotal(1199.00).
		SetCurrency("USD").
		AddQuote(quote).
		AddProduct(laptop).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed creating quote item: %v", err)
	}
	fmt.Printf("QuoteItem: qty=%d, unit=%.2f, total=%.2f\n",
		quoteItem.Quantity, quoteItem.UnitPrice, quoteItem.LineTotal)

	// Link quote to item from both sides
	_, err = quote.Update().AddItems(quoteItem).Save(ctx)
	if err != nil {
		log.Fatalf("failed linking quote to item: %v", err)
	}

	order, err := client.Order.Create().
		SetOrderNumber("ORD-2026-001").
		SetName("Q1 Renewal Order").
		SetStatus("open").
		SetTotalAmount(1199.00).
		SetCurrency("USD").
		SetOrderDate(now).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		AddAccount(acme).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed creating order: %v", err)
	}
	fmt.Printf("Order: %s (number=%s, total=%.2f)\n",
		order.Name, order.OrderNumber, order.TotalAmount)

	orderItem, err := client.OrderItem.Create().
		SetQuantity(1).
		SetUnitPrice(1199.00).
		SetLineTotal(1199.00).
		SetCurrency("USD").
		SetFulfillmentStatus("pending").
		AddOrder(order).
		AddProduct(laptop).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed creating order item: %v", err)
	}
	fmt.Printf("OrderItem: qty=%d, fulfillment=%s\n",
		orderItem.Quantity, orderItem.FulfillmentStatus)

	// ------------------------------------------------------------
	// 8. ROLES
	// ------------------------------------------------------------
	fmt.Println("\n--- 8. ROLES ---")

	custRole, err := client.Role.Create().
		SetRoleType("customer").
		SetContext("region_north").
		SetIsPrimary(true).
		AddParty(acme).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed creating role: %v", err)
	}
	fmt.Printf("Role: %s (context=%s, primary=%v)\n",
		custRole.RoleType, custRole.Context, custRole.IsPrimary)

	fmt.Println("\n=== Demo complete ===")
}
