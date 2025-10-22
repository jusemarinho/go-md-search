package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	elasticsearch8 "github.com/elastic/go-elasticsearch/v9"
)

const MediaTypeApplicationJson = "application/json"

type MarkdownDoc struct {
	Path    string `json:"path"`
	Name    string `json:"name"`
	Content string `json:"content"`
}

type MultiMatch struct {
	Query  string   `json:"query"`
	Fields []string `json:"fields"`
}

type Query struct {
	MultiMatch MultiMatch `json:"multi_match"`
}

type SearchQuery struct {
	Query Query `json:"query"`
}

var es *elasticsearch8.Client

func searchHandle(w http.ResponseWriter, r *http.Request) {
	term := r.URL.Query().Get("q")
	if term == "" {
		http.Error(w, "Informe o parâmetro 'q' para busca", http.StatusBadRequest)
		return
	}

	sq := SearchQuery{
		Query: Query{
			MultiMatch: MultiMatch{
				Query:  term,
				Fields: []string{"name", "content"},
			},
		},
	}

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(sq); err != nil {
		http.Error(w, "Erro ao codificar query", http.StatusInternalServerError)
		return
	}

	res, err := es.Search(
		es.Search.WithContext(context.Background()),
		es.Search.WithIndex("wiki"),
		es.Search.WithBody(&buf),
		es.Search.WithTrackTotalHits(true),
	)
	if err != nil {
		http.Error(w, fmt.Sprintf("Erro na busca: %s", err), http.StatusInternalServerError)
		return
	}
	defer res.Body.Close()

	var rJSON map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&rJSON); err != nil {
		http.Error(w, "Erro ao decodificar resposta do ElasticSearch", http.StatusInternalServerError)
		return
	}

	results := []MarkdownDoc{}
	for _, hit := range rJSON["hits"].(map[string]interface{})["hits"].([]interface{}) {
		source := hit.(map[string]interface{})["_source"].(map[string]interface{})
		doc := MarkdownDoc{
			Name:    source["name"].(string),
			Content: source["content"].(string),
			Path:    source["path"].(string),
		}
		results = append(results, doc)
	}

	w.Header().Set("Content-Type", MediaTypeApplicationJson)
	json.NewEncoder(w).Encode(results)
}

func main() {
	cfg := elasticsearch8.Config{
		Addresses: []string{"http://localhost:9200"},
		Username:  "username",
		Password:  "password",
	}

	var err error
	es, err = elasticsearch8.NewClient(cfg)
	if err != nil {
		log.Fatalf("Erro ao criar cliente: %s", err)
	}

	http.HandleFunc("/search", searchHandle)
	fmt.Println("API de busca rodando em http://localhost:8080/search?q=termo")
	log.Fatal(http.ListenAndServe("localhost:8080", nil))
}
