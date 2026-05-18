package main

import (
	client "bot-read-adviser/clients/telegram"
	telegram_consumer "bot-read-adviser/consumer/telegram-consumer"
	eventProcessor "bot-read-adviser/events/telegram"
	"bot-read-adviser/storage/files"
	"flag"
	"log"
)

const (
	tgBotHost   = "api.telegram.org"
	storagePath = "./files"
	batchSize   = 100
)

func main() {

	token := mustToken()

	tgClient := client.New(tgBotHost, token)

	storage := files.New(storagePath)

	tgEventProcessor := eventProcessor.New(&tgClient, &storage)

	tgConsumer := telegram_consumer.New(&tgEventProcessor, &tgEventProcessor, batchSize)

	if err := tgConsumer.Start(); err != nil {
		log.Fatal(err)
	}
}

func mustToken() string {
	token := flag.String(
		"token-bot",
		"",
		"token for access to telegram bot")

	flag.Parse()

	if *token == "" {
		log.Fatal("the token is not specified")
	}

	return *token
}
