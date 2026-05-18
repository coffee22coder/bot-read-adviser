package telegram_consumer

import (
	"bot-read-adviser/events"
	"log"
	"sync"
	"time"
)

type TelegramConsumer struct {
	fetcher   events.Fetcher
	processor events.Processor
	batchSize int
}

func New(f events.Fetcher, p events.Processor, size int) TelegramConsumer {
	return TelegramConsumer{
		fetcher:   f,
		processor: p,
		batchSize: size,
	}
}

func (tc *TelegramConsumer) Start() error {
	log.Print("Bot started")
	for {

		events, err := tc.fetcher.Fetch(tc.batchSize)
		if err != nil {
			log.Printf("[ERR] consumer: %s", err.Error())
			continue
		}

		if len(events) == 0 {
			time.Sleep(1 * time.Second)
			continue
		}

		tc.handleEvents(events)

	}
}

func (tc *TelegramConsumer) handleEvents(events []events.Event) {
	wg := sync.WaitGroup{}
	for _, event := range events {
		e := event
		log.Printf("new event: %s", event.Text)
		wg.Add(1)
		go func() {
			wg.Done()
			if err := tc.processor.Process(e); err != nil {
				log.Printf("failed process event: %s", err.Error())
			}
		}()
	}
	wg.Wait()
}
