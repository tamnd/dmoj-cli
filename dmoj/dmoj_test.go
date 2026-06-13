package dmoj_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/tamnd/dmoj-cli/dmoj"
)

func newTestClient(srv *httptest.Server) *dmoj.Client {
	cfg := dmoj.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	return dmoj.NewClient(cfg)
}

func TestGetSendsUserAgent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("request carried no User-Agent")
		}
		_, _ = w.Write([]byte(`{"api_version":"2.0","data":{"current_object_count":0,"objects_per_page":1000,"page_index":1,"has_more":false,"objects":[]}}`))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	_, err := c.Problems(context.Background(), 5)
	if err != nil {
		t.Fatal(err)
	}
}

func TestGetRetriesOn503(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(`{"api_version":"2.0","data":{"current_object_count":0,"objects_per_page":1000,"page_index":1,"has_more":false,"objects":[]}}`))
	}))
	defer srv.Close()

	cfg := dmoj.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	cfg.Retries = 5
	c := dmoj.NewClient(cfg)

	start := time.Now()
	_, err := c.Problems(context.Background(), 5)
	if err != nil {
		t.Fatal(err)
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
	if time.Since(start) < 500*time.Millisecond {
		t.Error("retries did not back off")
	}
}

func TestProblems(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("ordering") != "-points" {
			t.Errorf("ordering param = %q, want -points", r.URL.Query().Get("ordering"))
		}
		_, _ = w.Write([]byte(`{
			"api_version": "2.0",
			"data": {
				"current_object_count": 2,
				"objects_per_page": 1000,
				"page_index": 1,
				"has_more": false,
				"objects": [
					{"code":"helloworld","name":"Hello, World!","types":["Simple Math"],"group":"Uncategorized","points":3.0,"partial":false,"is_organization_private":false,"is_public":true},
					{"code":"fizzbuzz","name":"FizzBuzz","types":["String Algorithms"],"group":"Uncategorized","points":5.0,"partial":true,"is_organization_private":false,"is_public":true}
				]
			}
		}`))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	problems, err := c.Problems(context.Background(), 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 2 {
		t.Fatalf("got %d problems, want 2", len(problems))
	}
	if problems[0].Code != "helloworld" {
		t.Errorf("first code = %q, want helloworld", problems[0].Code)
	}
	if problems[0].URL == "" {
		t.Error("URL should not be empty")
	}
}

func TestSearch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("search") != "sort" {
			t.Errorf("search param = %q, want sort", r.URL.Query().Get("search"))
		}
		_, _ = w.Write([]byte(`{
			"api_version": "2.0",
			"data": {
				"current_object_count": 1,
				"objects_per_page": 1000,
				"page_index": 1,
				"has_more": false,
				"objects": [
					{"code":"sorting","name":"Sorting","types":["Sorting"],"group":"Uncategorized","points":10.0,"partial":false,"is_organization_private":false,"is_public":true}
				]
			}
		}`))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	results, err := c.Search(context.Background(), "sort", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("got %d results, want 1", len(results))
	}
	if results[0].Code != "sorting" {
		t.Errorf("code = %q, want sorting", results[0].Code)
	}
}

func TestContests(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{
			"api_version": "2.0",
			"data": {
				"current_object_count": 1,
				"objects_per_page": 1000,
				"page_index": 1,
				"has_more": false,
				"objects": [
					{"key":"dmopc14c1","name":"DMOPC '14 October Contest","start_time":"2014-10-14T19:30:00+00:00","end_time":"2014-10-14T21:45:00+00:00","time_limit":null,"is_rated":false,"rate_all":false,"tags":["dmopc"]}
				]
			}
		}`))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	contests, err := c.Contests(context.Background(), 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(contests) != 1 {
		t.Fatalf("got %d contests, want 1", len(contests))
	}
	if contests[0].Key != "dmopc14c1" {
		t.Errorf("key = %q, want dmopc14c1", contests[0].Key)
	}
	if contests[0].URL == "" {
		t.Error("URL should not be empty")
	}
}

func TestUsers(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{
			"api_version": "2.0",
			"data": {
				"current_object_count": 1,
				"objects_per_page": 1000,
				"page_index": 1,
				"has_more": false,
				"objects": [
					{"id":1,"username":"quantum","points":3661.16,"performance_points":510.03,"problem_count":499,"rank":"admin","rating":2574}
				]
			}
		}`))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	users, err := c.Users(context.Background(), 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(users) != 1 {
		t.Fatalf("got %d users, want 1", len(users))
	}
	if users[0].Username != "quantum" {
		t.Errorf("username = %q, want quantum", users[0].Username)
	}
}
