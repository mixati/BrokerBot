package main

import (
	"flag"
	"log"

	tgClient "tg_bot/clients/telegram"
	event_consumer "tg_bot/consumer/event-consumer"
	"tg_bot/events/telegram"
	"tg_bot/storage/files"
)

const (
	defaultTelegramAPI = "api.telegram.org"
	defaultStoragePath = "storage-files"
	batchSize          = 100
)

func main() {
	eventsProcessor := telegram.New(
		tgClient.New(defaultTelegramAPI, mustToken()),
		files.New(defaultStoragePath),
	)

	log.Print("service started")

	consumer := event_consumer.New(eventsProcessor, eventsProcessor, batchSize)
	if err := consumer.Start(); err != nil {
		log.Fatal()
	}
}

// func host() string {
// 	host := flag.String(
// 		"tg-api-host",
// 		defaultTelegramAPI,
// 		"host for telegram client",
// 	)

// 	flag.Parse()

// 	return *host
// }

func mustToken() string {
	token := flag.String(
		"tg-bot-token",
		"",
		"token for access to telegram bot",
	)

	flag.Parse()

	if *token == "" {
		log.Fatal("token is not specified")
	}

	return *token
}
