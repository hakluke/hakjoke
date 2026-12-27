package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFetchJokeSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Accept") != "application/json" {
			t.Errorf("Accept header = %q, want application/json", r.Header.Get("Accept"))
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(Joke{ID: "abc", Joke: "Why did the chicken cross the road?", Status: 200})
	}))
	defer srv.Close()

	joke, err := fetchJoke(srv.Client(), srv.URL)
	if err != nil {
		t.Fatalf("fetchJoke returned error: %v", err)
	}
	if joke != "Why did the chicken cross the road?" {
		t.Fatalf("joke = %q", joke)
	}
}

func TestFetchJokeNonOKStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusInternalServerError)
	}))
	defer srv.Close()

	_, err := fetchJoke(srv.Client(), srv.URL)
	if err == nil {
		t.Fatal("expected error for non-200 status")
	}
	if !strings.Contains(err.Error(), "500") {
		t.Fatalf("error = %q, want status 500", err)
	}
}

func TestFetchJokeInvalidJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not-json"))
	}))
	defer srv.Close()

	_, err := fetchJoke(srv.Client(), srv.URL)
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestFetchJokeEmptyJoke(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(Joke{ID: "abc", Joke: "  ", Status: 200})
	}))
	defer srv.Close()

	_, err := fetchJoke(srv.Client(), srv.URL)
	if err == nil {
		t.Fatal("expected error for empty joke")
	}
}

func TestFetchJokeTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		json.NewEncoder(w).Encode(Joke{Joke: "too slow", Status: 200})
	}))
	defer srv.Close()

	client := srv.Client()
	client.Timeout = 50 * time.Millisecond

	_, err := fetchJoke(client, srv.URL)
	if err == nil {
		t.Fatal("expected timeout error")
	}
}

func TestSearchJokes(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search" {
			t.Errorf("path = %q, want /search", r.URL.Path)
		}
		if r.URL.Query().Get("term") != "hipster" {
			t.Errorf("term = %q, want hipster", r.URL.Query().Get("term"))
		}
		page := r.URL.Query().Get("page")
		w.Header().Set("Content-Type", "application/json")
		switch page {
		case "1", "":
			json.NewEncoder(w).Encode(searchResponse{
				CurrentPage: 1,
				Results:     []Joke{{ID: "1", Joke: "How much does a hipster weigh? An instagram."}},
				TotalPages:  2,
				Status:      200,
			})
		case "2":
			json.NewEncoder(w).Encode(searchResponse{
				CurrentPage: 2,
				Results:     []Joke{{ID: "2", Joke: "How did the hipster burn the roof of his mouth?"}},
				TotalPages:  2,
				Status:      200,
			})
		default:
			t.Errorf("unexpected page %q", page)
		}
	}))
	defer srv.Close()

	jokes, err := searchJokes(srv.Client(), srv.URL, "hipster")
	if err != nil {
		t.Fatalf("searchJokes returned error: %v", err)
	}
	if len(jokes) != 2 {
		t.Fatalf("got %d jokes, want 2: %v", len(jokes), jokes)
	}
}

func TestSearchJokesNoResults(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(searchResponse{Results: []Joke{}, TotalPages: 1, Status: 200})
	}))
	defer srv.Close()

	_, err := searchJokes(srv.Client(), srv.URL, "xyzzy")
	if err == nil {
		t.Fatal("expected error when search returns no jokes")
	}
}

func TestSearchJokesEmptyTerm(t *testing.T) {
	_, err := searchJokes(http.DefaultClient, defaultBaseURL, "  ")
	if err == nil {
		t.Fatal("expected error for empty search term")
	}
}
