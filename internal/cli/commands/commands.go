package commands

import (
	"fmt"

	"url-shortener/internal/cli/client"
)

type CLIer interface {
	Add(original string)
	Update(shortURL, newURL string)
	Delete(shortURL string)
	Check(shortURL string)
}

type CLI struct {
	API *client.APIClient
}

func NewCLI(apiURL string) CLIer {
	return &CLI{
		API: client.NewAPIClient(apiURL).(*client.APIClient),
	}
}

func (c *CLI) Add(original string) {
	resp, err := c.API.Post("/v1/urls", map[string]string{"original": original})
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println(string(resp))
}

func (c *CLI) Update(shortURL, newURL string) {
	resp, err := c.API.Put("/v1/urls/"+shortURL, map[string]string{
		"short":    shortURL,
		"original": newURL,
	})
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println(string(resp))
}

func (c *CLI) Delete(shortURL string) {
	resp, err := c.API.Delete("/v1/urls/"+shortURL, nil)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println(string(resp))
}

func (c *CLI) Check(shortURL string) {
	resp, err := c.API.Get("/" + shortURL)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println(string(resp))
}
