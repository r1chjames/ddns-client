package main

import (
	"fmt"
	"os"
	"time"

	"gitlab.com/r1chjames/ddns-client/rest"
)

func main() {
	updateUrl := getEnv("UPDATE_URL", "")
	ipFetchUrl := getEnv("IP_FETCH_URL", "http://ifconfig.co")
	interval := getEnv("INTERVAL", "5m")
	recordSetName := getEnv("RECORD_SET_NAME", "")
	apiKey := getEnv("API_KEY", "")
	duration, _ := time.ParseDuration(interval)
	fmt.Println("Update URL: ", updateUrl)

	execute(updateUrl, ipFetchUrl, duration, recordSetName, apiKey)
}

func execute(updateUrl string, ipFetchUrl string, interval time.Duration, recordSetName string, apiKey string) {
	doEvery(interval, func() {
		currentIp := rest.GetIpAddress(ipFetchUrl)
		fmt.Println("Current IP:", currentIp)
		rest.SendPostMessage(updateUrl, apiKey, rest.UpdateMessage{RecordSetIp: currentIp, RecordSetName: recordSetName})
	})
}

func doEvery(d time.Duration, f func()) {
	for range time.Tick(d) {
		f()
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if len(value) == 0 {
		return fallback
	}
	return value
}
