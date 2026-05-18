package telegram

import (
	"bot-read-adviser/lib/e"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strconv"
)

type Client struct {
	host     string
	basePath string
	client   http.Client
}

func New(host, token string) Client {
	return Client{
		host:     host,
		basePath: newBasePath(token),
		client:   http.Client{},
	}
}

func (c *Client) SendMessage(chatId int, text string) error {
	q := url.Values{}
	q.Add("chat_id", strconv.Itoa(chatId))
	q.Add("text", text)

	_, err := c.doRequest("sendMessage", q)
	if err != nil {
		return e.Wrap("can't send msg", err)
	}
	return nil
}

func (c *Client) Updates(offset, limit int) ([]Update, error) {
	q := url.Values{}
	q.Add("offset", strconv.Itoa(offset))
	q.Add("limit", strconv.Itoa(limit))

	var res UpdateResponse

	data, err := c.doRequest("getUpdates", q)
	if err != nil {
		return nil, e.Wrap("failed to make request", err)
	}

	err = json.Unmarshal(data, &res)
	if err != nil {
		return nil, e.Wrap("failed to parse request data", err)
	}

	if !res.Ok {
		return nil, fmt.Errorf("Bad data of telegram")
	}

	return res.Result, nil
}

func newBasePath(token string) string {
	return "bot" + token
}

func (c *Client) doRequest(method string, query url.Values) ([]byte, error) {
	u := url.URL{
		Scheme: "https",
		Host:   c.host,
		Path:   path.Join(c.basePath, method),
	}
	strErr := "can't do request"

	req, err := http.NewRequest(http.MethodGet, u.String(), nil)

	if err != nil {
		return nil, e.Wrap(strErr, err)
	}
	req.URL.RawQuery = query.Encode()

	resp, err := c.client.Do(req)

	if err != nil {
		return nil, e.Wrap(strErr, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		errStr := fmt.Sprintf("error in response, status: %d", resp.StatusCode)
		return nil, fmt.Errorf("%s", errStr)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, e.Wrap(strErr, err)
	}

	return body, nil
}
