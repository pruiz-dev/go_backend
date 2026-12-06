package main

import (
	"fmt"
	"strconv"
)

type Subscription struct {
	serviceName string
	category    string
	weeklyCost  float64
	monthlyCost float64
	yearlyCost  float64
	isActive    bool
}

func makeSubscriptions() []*Subscription {
	var subscriptions []*Subscription
	var answer string

	for {
		fmt.Printf("\nAdd another subscription? (y/n): ")
		fmt.Scan(&answer)
		if "y" != answer {
			break
		}
		subscription := inputSubscriptionData()
		if subscription != nil {
			subscriptions = append(subscriptions, subscription)
		} else {
			fmt.Println("\nSubscription was not added")
		}
	}

	return subscriptions
}

func inputSubscriptionData() *Subscription {
	var serviceName string
	var isActiveStr string
	var category string
	var isActive bool
	var periodType string
	var billingPeriod float64

	fmt.Printf(
		"\nEnter service name (not empty string)...\n",
	)
	fmt.Scanln(&serviceName)

	fmt.Printf(
		"Enter subscription category (not empty string)...\n",
	)
	fmt.Scan(&category)

	fmt.Printf(
		"Is this subscription active? (y/n): ",
	)
	fmt.Scan(&isActiveStr)
	if "y" == isActiveStr {
		isActive = true
	}

	fmt.Printf(
		"\nEnter period type (string) [weekly, monthly, yearly]:\n",
	)
	fmt.Scanln(&periodType)

	billingPeriod = inputPrice("Enter price per billing period (float64)...")

	subscription := newSubscription(serviceName, category, isActive, periodType, billingPeriod)
	if subscription == nil {
		return nil
	}

	return subscription
}

func inputPrice(prompt string) float64 {
	var inputStr string
	for {
		fmt.Printf("\n%s\n", prompt)
		fmt.Scan(&inputStr)
		if billingPeriod, err := strconv.ParseFloat(inputStr, 64); err == nil {
			return billingPeriod
		}
		fmt.Printf(
			"\nIncorrect format (must be a number). " +
				"Please try again\n",
		)
	}
}

func newSubscription(serviceName, category string, isActive bool, periodType string, periodCost float64) *Subscription {
	if ok := validateSubscription(serviceName, category, periodType, periodCost); !ok {
		return nil
	}
	sub := Subscription{
		serviceName: serviceName,
		category:    category,
		isActive:    isActive,
	}
	if ok := calcSubscriptionPrice(&sub, periodType, periodCost); !ok {
		return nil
	}
	return &sub
}

func validateSubscription(serviceName, category string, periodType string, periodCost float64) bool {
	if serviceName == "" {
		fmt.Printf(
			"\nError in validateSubscription: service name is empty\n\n",
		)
		return false
	}
	if category == "" {
		fmt.Printf(
			"\nError in validateSubscription: category is empty\n\n",
		)
		return false
	}
	if periodCost < 0 {
		fmt.Printf(
			"\nError in validateSubscription: cost must be >= 0\n\n",
		)
		return false
	}
	switch periodType {
	case "weekly", "monthly", "yearly":
		return true
	default:
		fmt.Printf(
			"\nError in validateSubscription: undefined period type (not in [weekly, monthly, yearly])\n\n",
		)
		return false
	}
}

func calcSubscriptionPrice(subPtr *Subscription, periodType string, periodCost float64) bool {
	if subPtr == nil {
		fmt.Printf(
			"\nError in calcSubscriptionCost: passed pointer is nil\n\n",
		)
		return false
	}

	if !subPtr.isActive {
		resetSubscription(subPtr)
		return true
	}

	switch periodType {
	case "weekly":
		subPtr.weeklyCost = periodCost
		subPtr.yearlyCost = periodCost * 52
		subPtr.monthlyCost = subPtr.yearlyCost / 12
		return true
	case "monthly":
		subPtr.monthlyCost = periodCost
		subPtr.yearlyCost = periodCost * 12
		subPtr.weeklyCost = subPtr.yearlyCost / 52
		return true
	case "yearly":
		subPtr.yearlyCost = periodCost
		subPtr.monthlyCost = periodCost / 12
		subPtr.weeklyCost = periodCost / 52
		return true
	default:
		fmt.Printf(
			"\nError in calcSubscriptionCost: undefined period type (not in [weekly, monthly, yearly])\n\n",
		)
		return false
	}
}

func resetSubscription(subPtr *Subscription) {
	if subPtr == nil {
		fmt.Printf(
			"\nError in resetSubscription: passed pointer is nil\n\n",
		)
		return
	}
	subPtr.isActive = false
	subPtr.weeklyCost = 0
	subPtr.monthlyCost = 0
	subPtr.yearlyCost = 0
}
