package main

import (
	"fmt"
	"strconv"
)

type Subscription struct {
	serviceName string
	weeklyCost  float64
	monthlyCost float64
	yearlyCost  float64
	isActive    bool
}

func inputSubscriptionData() *Subscription {
	var serviceName string
	var isActiveStr string
	var isActive bool
	var periodType string
	var billingPeriod float64

	fmt.Printf(
		"\nEnter service name (string):\n",
	)
	fmt.Scanln(&serviceName)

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

	billingPeriod = inputPrice()

	subscription := newSubscription(serviceName, isActive, periodType, billingPeriod)
	if subscription == nil {
		return nil
	}

	return subscription
}

func inputPrice() float64 {
	var inputStr string
	for {
		fmt.Printf("\nEnter price per billing period (float64):\n")
		fmt.Scan(&inputStr)
		if billingPeriod, err := strconv.ParseFloat(inputStr, 64); err == nil {
			return billingPeriod
		}
		fmt.Printf(
			"\nIncorrect price format (must be a number). " +
				"Please try again\n",
		)
	}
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

func newSubscription(serviceName string, isActive bool, periodType string, periodCost float64) *Subscription {
	if ok := validateSubscription(serviceName, periodType, periodCost); !ok {
		return nil
	}
	sub := Subscription{
		serviceName: serviceName,
		isActive:    isActive,
	}
	if ok := calcSubscriptionCost(&sub, periodType, periodCost); !ok {
		return nil
	}
	return &sub
}

func validateSubscription(serviceName string, periodType string, periodCost float64) bool {
	if serviceName == "" {
		fmt.Printf(
			"\nError in validateSubscription: service name is empty\n\n",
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

func calcSubscriptionCost(subPtr *Subscription, periodType string, periodCost float64) bool {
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

func printSubscriptionInfo(sub Subscription) {
	const rowHeaderFmt = "%-12s  %-22s  %-13s  %-14s  %-13s\n"
	const rowValuesFmt = "%-12s  %-22t  %-13.2f  %-14.2f  %-13.2f\n\n"
	fmt.Printf(rowHeaderFmt, "Service name", "Subscription is active", "Cost per week", "Cost per month", "Cost per year")
	fmt.Printf(rowHeaderFmt, "------------", "----------------------", "-------------", "--------------", "-------------")
	fmt.Printf(rowValuesFmt, sub.serviceName, sub.isActive, sub.weeklyCost, sub.monthlyCost, sub.yearlyCost)
}

func processSubscriptions(subsPtr []*Subscription) {
	var subsCount int
	var totalMonthly float64
	var totalYearly float64

	for i := range subsPtr {
		printSubscriptionInfo(*subsPtr[i])
		subsCount++
		totalMonthly += subsPtr[i].monthlyCost
		totalYearly += subsPtr[i].yearlyCost
	}

	const rowHeaderFmt = "%-25s  %-38s  %-37s\n"
	const rowValuesFmt = "%-25d  %-38.2f  %-37.2f\n\n"

	fmt.Printf(rowHeaderFmt, "Total subscriptions count", "Total monthly cost (all subscriptions)", "Total yearly cost (all subscriptions)")
	fmt.Printf(rowHeaderFmt, "-------------------------", "--------------------------------------", "-------------------------------------")
	fmt.Printf(rowValuesFmt, subsCount, totalMonthly, totalYearly)
}
