package main

import (
	"fmt"
	"slices"
)

func processSubscriptions(subsPtr []*Subscription) {
	printSubscriptions(subsPtr)
	printSubsTotal(subsPtr)
	printMostExpensiveActiveSubscription(subsPtr)
	printAvgActiveMonthlyPrice(subsPtr)
	printSubscriptionsMoreExpensiveThan(subsPtr)
	printMonthlyPricesByCategory(subsPtr)

}

func getActiveSubs(subsPtr []*Subscription) []*Subscription {
	if len(subsPtr) == 0 {
		return nil
	}
	activeSubscriptions := make([]*Subscription, 0, len(subsPtr))
	for _, sub := range subsPtr {
		if sub != nil && sub.isActive {
			activeSubscriptions = append(activeSubscriptions, sub)
		}
	}
	if len(activeSubscriptions) < 1 {
		return nil
	}
	return activeSubscriptions
}

func getMinMonthlySubs(subsPtr []*Subscription, minMonthly float64) []*Subscription {
	if len(subsPtr) == 0 {
		return nil
	}
	minMonthlySubscriptions := make([]*Subscription, 0, len(subsPtr))
	activeSubs := getActiveSubs(subsPtr)
	for _, sub := range activeSubs {
		if sub != nil && sub.monthlyCost >= minMonthly {
			minMonthlySubscriptions = append(minMonthlySubscriptions, sub)
		}
	}
	if len(minMonthlySubscriptions) == 0 {
		return nil
	}
	return minMonthlySubscriptions
}

func getMaxMonthlySub(subsPtr []*Subscription) *Subscription {
	if len(subsPtr) == 0 {
		return nil
	}
	var maxSub *Subscription
	activeSubs := getActiveSubs(subsPtr)
	for _, sub := range activeSubs {
		if sub != nil && (maxSub == nil || sub.monthlyCost > maxSub.monthlyCost) {
			maxSub = sub
		}
	}
	return maxSub
}

func getAvgActiveMonthlyPrice(subsPtr []*Subscription) float64 {
	var sum float64
	count := 0

	if len(subsPtr) == 0 {
		return 0
	}
	for _, sub := range subsPtr {
		if sub != nil && sub.isActive {
			sum += sub.monthlyCost
			count++
		}
	}
	if count == 0 {
		return 0
	}
	return sum / float64(count)
}

func groupMonthlyPricesByCategory(subsPtr []*Subscription) map[string]float64 {
	if len(subsPtr) == 0 {
		return nil
	}
	activeSubs := getActiveSubs(subsPtr)
	if len(activeSubs) == 0 {
		return nil
	}
	monthlyPricesByCategory := make(map[string]float64)
	for _, sub := range activeSubs {
		monthlyPricesByCategory[sub.category] += sub.monthlyCost
	}

	return monthlyPricesByCategory
}

func printSubscriptionsMoreExpensiveThan(subsPtr []*Subscription) {
	if len(subsPtr) == 0 {
		fmt.Printf("\nThere is no active subscriptions.\n")
		return
	}
	minPrice := inputPrice("Enter minimum monthly cost threshold (float64)...")
	subs := getMinMonthlySubs(subsPtr, minPrice)
	if len(subs) == 0 {
		fmt.Printf("\nNo subscriptions found above threshold.\n")
		return
	}
	fmt.Printf(
		"\nSubscriptions that more expensive than %.2f (monthly price) are:\n",
		minPrice,
	)
	printSubscriptions(subs)

}

func printAvgActiveMonthlyPrice(subsPtr []*Subscription) {
	avgPrice := getAvgActiveMonthlyPrice(subsPtr)
	fmt.Printf(
		"\nActive subscriptions avg price is: %.2f\n\n",
		avgPrice,
	)
}

func printMostExpensiveActiveSubscription(subsPtr []*Subscription) {
	if maxSub := getMaxMonthlySub(subsPtr); maxSub != nil {
		fmt.Printf(
			"\nThe most expensive active subscription is: "+
				"%s (name); %.2f (monthly price)\n",
			maxSub.serviceName, maxSub.monthlyCost,
		)
	} else {
		fmt.Printf("\nThere is no active subscriptions.\n")
	}
}

func printSubscriptions(subsPtr []*Subscription) {
	for _, subPtr := range subsPtr {
		printSubscriptionInfo(subPtr)
	}
}

func printSubscriptionInfo(subPtr *Subscription) {
	if subPtr == nil {
		return
	}
	const rowHeaderFmt = "%-12s  %-14s  %-22s  %-13s  %-14s  %-13s\n"
	const rowValuesFmt = "%-12s  %-14s  %-22t  %-13.2f  %-14.2f  %-13.2f\n\n"
	fmt.Printf(rowHeaderFmt, "Service name", "   Category   ", "Subscription is active", "Cost per week", "Cost per month", "Cost per year")
	fmt.Printf(rowHeaderFmt, "------------", "--------------", "----------------------", "-------------", "--------------", "-------------")
	fmt.Printf(rowValuesFmt, subPtr.serviceName, subPtr.category, subPtr.isActive, subPtr.weeklyCost, subPtr.monthlyCost, subPtr.yearlyCost)
}

func printSubsTotal(subsPtr []*Subscription) {
	var subsCount int
	var totalMonthly float64
	var totalYearly float64

	for _, sub := range subsPtr {
		if sub == nil {
			continue
		}
		subsCount++
		totalMonthly += sub.monthlyCost
		totalYearly += sub.yearlyCost
	}

	const rowHeaderFmt = "%-25s  %-38s  %-37s\n"
	const rowValuesFmt = "%-25d  %-38.2f  %-37.2f\n\n"

	fmt.Printf(rowHeaderFmt, "Total subscriptions count", "Total monthly cost (all subscriptions)", "Total yearly cost (all subscriptions)")
	fmt.Printf(rowHeaderFmt, "-------------------------", "--------------------------------------", "-------------------------------------")
	fmt.Printf(rowValuesFmt, subsCount, totalMonthly, totalYearly)
}

func printMonthlyPricesByCategory(subsPtr []*Subscription) {
	monthlyPricesByCategory := groupMonthlyPricesByCategory(subsPtr)

	if len(monthlyPricesByCategory) == 0 {
		fmt.Printf("\nThere is no active subscriptions.\n")
		return
	}

	keys := make([]string, 0, len(monthlyPricesByCategory))
	for k := range monthlyPricesByCategory {
		keys = append(keys, k)
	}

	slices.Sort(keys)

	const rowHeaderFmt = "%-21s  %-55s\n"
	const rowValuesFmt = "%-21s  %-55.2f\n\n"
	fmt.Printf(rowHeaderFmt, "Subscription category", "Total monthly cost (all subscriptions) by this category")
	fmt.Printf(rowHeaderFmt, "---------------------", "-------------------------------------------------------")

	for _, key := range keys {
		fmt.Printf(rowValuesFmt, key, monthlyPricesByCategory[key])
	}

}
