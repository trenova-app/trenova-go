package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	trenova "github.com/trenova-app/trenova-go"
)

func main() {
	if trenova.CustomerStatusActive != "Active" {
		fail("incorrect customer status")
	}
	api, err := trenova.New(trenova.Config{BaseURL: os.Args[1], APIKey: "fixture"})
	if err != nil {
		fail("creating client", err)
	}
	ctx := context.Background()
	var count int64
	for p, pageErr := range api.Customers.ListPages(ctx, trenova.ListCustomersQuery{Limit: trenova.Ptr(int64(1)), Count: trenova.Ptr(false)}) {
		if pageErr != nil || p.Offset != count {
			fail("unexpected page", pageErr)
		}
		count++
	}
	if count != 2 {
		fail("wrong page count")
	}
	result, err := api.Search.SearchRecords(
		ctx,
		trenova.SearchRecordsQuery{Resource: []string{"shipment", "customer"}},
	)
	if err != nil || result.Order != "recent" {
		fail("search failed", err)
	}
	_, err = api.Customers.Get(ctx, "a/b")
	check(err, 404)
	_, err = api.Shipments.Create(
		ctx,
		trenova.ShipmentDraft{
			CustomerID:       "cus_01M9YAQMZN2E8ZSNFBGC0V295N",
			ServiceTypeID:    "svt_01M9YAQMZN2E8ZSNFBGC0V295P",
			BillToCustomerID: trenova.Ptr((*string)(nil)),
			Reference:        trenova.Ptr("demo"),
			Moves:            []trenova.ShipmentMoveInput{},
		},
	)
	check(err, 422)
}

func check(err error, status int) {
	var problem *trenova.Error
	if !errors.As(err, &problem) || problem.Status != status {
		fail("unexpected API response", err)
	}
}

func fail(message string, err ...error) {
	fmt.Fprintln(os.Stderr, message, err)
	os.Exit(1)
}
