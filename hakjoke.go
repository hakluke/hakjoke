package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultBaseURL = "https://icanhazdadjoke.com"
	requestTimeout = 10 * time.Second
	searchPageSize = 30
)

type Joke struct {
	ID     string
	Joke   string
	Status int
}

type searchResponse struct {
	CurrentPage int    `json:"current_page"`
	Limit       int    `json:"limit"`
	NextPage    int    `json:"next_page"`
	Results     []Joke `json:"results"`
	SearchTerm  string `json:"search_term"`
	Status      int    `json:"status"`
	TotalJokes  int    `json:"total_jokes"`
	TotalPages  int    `json:"total_pages"`
}

func main() {
	searchTerm := flag.String("search", "", "search for jokes matching a term")
	flag.Parse()

	client := &http.Client{Timeout: requestTimeout}

	if flagWasSet("search") {
		jokes, err := searchJokes(client, defaultBaseURL, *searchTerm)
		if err != nil {
			log.Println(err)
			os.Exit(1)
		}
		for _, joke := range jokes {
			fmt.Println(joke)
		}
		return
	}

	joke, err := fetchJoke(client, defaultBaseURL)
	if err != nil {
		log.Println(err)
		os.Exit(1)
	}
	fmt.Println(joke)
}

func flagWasSet(name string) bool {
	found := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == name {
			found = true
		}
	})
	return found
}

func fetchJoke(client *http.Client, baseURL string) (string, error) {
	body, err := getJSON(client, baseURL)
	if err != nil {
		return "", err
	}

	var j Joke
	if err := json.Unmarshal(body, &j); err != nil {
		return "", fmt.Errorf("Error decoding body: %v", err)
	}
	if strings.TrimSpace(j.Joke) == "" {
		return "", fmt.Errorf("API returned an empty joke")
	}
	return j.Joke, nil
}

func searchJokes(client *http.Client, baseURL, term string) ([]string, error) {
	if strings.TrimSpace(term) == "" {
		return nil, fmt.Errorf("search term is empty")
	}

	var jokes []string
	page := 1
	for {
		u, err := url.Parse(strings.TrimRight(baseURL, "/") + "/search")
		if err != nil {
			return nil, err
		}
		q := u.Query()
		q.Set("term", term)
		q.Set("limit", strconv.Itoa(searchPageSize))
		q.Set("page", strconv.Itoa(page))
		u.RawQuery = q.Encode()

		body, err := getJSON(client, u.String())
		if err != nil {
			return nil, err
		}

		var result searchResponse
		if err := json.Unmarshal(body, &result); err != nil {
			return nil, fmt.Errorf("Error decoding body: %v", err)
		}

		for _, item := range result.Results {
			if strings.TrimSpace(item.Joke) != "" {
				jokes = append(jokes, item.Joke)
			}
		}

		if result.TotalPages <= page || len(result.Results) == 0 {
			break
		}
		page++
	}

	if len(jokes) == 0 {
		return nil, fmt.Errorf("no jokes found for %q", term)
	}
	return jokes, nil
}

func getJSON(client *http.Client, rawURL string) ([]byte, error) {
	req, err := http.NewRequest("GET", rawURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ERROR :( %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	bodyBytes, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	return bodyBytes, nil
}
