package telegram

import (
	"bot-read-adviser/storage"
	"errors"
	"log"
	"net/url"
	"strings"
)

const (
	RndCmd   = "/rnd"
	HelpCmd  = "/help"
	StartCmd = "/start"
)

func (p *TelegramProcessor) doCMD(text string, chatID int, userName string) error {
	text = strings.TrimSpace(text)

	log.Printf("new command '%s' from '%s'", text, userName)

	if isURL(text) {
		return p.savePage(chatID, text, userName)
	}

	switch text {
	case RndCmd:
		return p.sendRandom(chatID, userName)
	case HelpCmd:
		return p.sendHelp(chatID)
	case StartCmd:
		return p.sendHi(chatID)
	default:
		return p.client.SendMessage(chatID, msgUnknownCommand)
	}

}

func (p *TelegramProcessor) savePage(chatID int, pageUrl string, userName string) error {
	page := &storage.Page{
		URL:      pageUrl,
		UserName: userName,
	}

	isExist, err := p.storage.IsExist(page)
	if err != nil {
		return err
	}

	if isExist {
		return p.client.SendMessage(chatID, msgAlreadyExists)
	}

	err = p.storage.Save(page)
	if err != nil {
		return err
	}

	if err := p.client.SendMessage(chatID, msgSaved); err != nil {
		return err
	}

	return nil
}

func (p *TelegramProcessor) sendRandom(chatID int, userName string) error {
	page, err := p.storage.PickRandom(userName)

	if errors.Is(err, storage.ErrNoSavedPages) {
		return err
	}

	if err != nil {
		return p.client.SendMessage(chatID, msgNoSavedPages)
	}

	if err := p.client.SendMessage(chatID, page.URL); err != nil {
		return err
	}

	return p.storage.Remove(page)
}

func (p *TelegramProcessor) sendHelp(chatID int) error {
	if err := p.client.SendMessage(chatID, msgHelp); err != nil {
		return err
	}
	return nil
}

func (p *TelegramProcessor) sendHi(chatID int) error {
	if err := p.client.SendMessage(chatID, msgHello); err != nil {
		return err
	}
	return nil
}

func isURL(text string) bool {
	u, err := url.Parse(text)

	return err == nil && u.Host != ""
}
