package hasura

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"slices"

	"github.com/2024-25-FYP-DES6/simulated-backend/internal/config"
	"github.com/gertd/go-pluralize"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

type Service interface {
	AddDataSource(sourceName string) error
	GetSourceTables(sourceName string) ([]SourceTable, error)
	TrackTables(sourceName string, tables []TrackTable) error
	GetSuggestedRelationships(sourceName string) ([]SuggestedRelationship, error)
	AddRelationship(relationship SuggestedRelationship, sourceName string) error
	ExportMetadata() (*ExportedMetadata, error)
}

type JSON = map[string]interface{}

type HasuraService struct {
	client *http.Client
	config *config.HasuraConfig
}

func NewHasuraService(config *config.HasuraConfig) *HasuraService {
	httpClient := &http.Client{}
	return &HasuraService{
		client: httpClient,
		config: config,
	}
}

func (h *HasuraService) sendRequest(js JSON) (*http.Response, error) {
	data, err := json.Marshal(js)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest("POST", h.config.Endpoint+"/v1/metadata", bytes.NewBuffer(data))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Hasura-Admin-Secret", h.config.AdminSecret)
	resp, err := h.client.Do(req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (h *HasuraService) AddDataSource(sourceName string) error {
	js := JSON{
		"type": "pg_add_source",
		"args": JSON{
			"name": sourceName,
			"configuration": JSON{
				"connection_info": JSON{
					"database_url": JSON{
						"from_env": "HASURA_GRAPHQL_DATABASE_URL",
					},
				},
			},
		},
	}
	resp, err := h.sendRequest(js)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

type SourceTable struct {
	Name   string `json:"name"`
	Schema string `json:"schema"`
}

func (h *HasuraService) GetSourceTables(sourceName string) ([]SourceTable, error) {
	js := JSON{
		"type": "pg_get_source_tables",
		"args": JSON{
			"source": sourceName,
		},
	}
	resp, err := h.sendRequest(js)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var tables []SourceTable
	err = json.NewDecoder(resp.Body).Decode(&tables)
	if err != nil {
		return nil, err
	}
	return tables, nil
}

type TrackTable struct {
	Name string
}

func (h *HasuraService) TrackTables(sourceName string, tables []TrackTable) error {
	var trackTables []JSON
	for _, table := range tables {
		trackTables = append(trackTables, JSON{
			"source": sourceName,
			"name":   table.Name,
		})
	}
	js := JSON{
		"type": "pg_track_tables",
		"args": JSON{
			"tables": trackTables,
		},
	}
	resp, err := h.sendRequest(js)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

type SuggestedRelationship struct {
	Type string `json:"type"`
	From struct {
		Table struct {
			Name   string `json:"name"`
			Schema string `json:"schema"`
		} `json:"table"`
		Columns []string `json:"columns"`
	} `json:"from"`
	To struct {
		Table struct {
			Name   string `json:"name"`
			Schema string `json:"schema"`
		} `json:"table"`
		Columns []string `json:"columns"`
	} `json:"to"`
}

func (h *HasuraService) GetSuggestedRelationships(sourceName string) ([]SuggestedRelationship, error) {
	js := JSON{
		"type": "pg_suggest_relationships",
		"args": JSON{
			"source":       sourceName,
			"omit_tracked": true,
		},
	}
	resp, err := h.sendRequest(js)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var relationships struct {
		Relationships []SuggestedRelationship `json:"relationships"`
	}
	err = json.NewDecoder(resp.Body).Decode(&relationships)
	if err != nil {
		return nil, err
	}
	return relationships.Relationships, nil
}

func (h *HasuraService) AddRelationship(relationship SuggestedRelationship, sourceName string) error {
	pluralize := pluralize.NewClient()
	var js JSON
	name := relationship.To.Table.Name
	if relationship.Type == "object" {
		if slices.Contains(relationship.To.Columns, relationship.To.Table.Name) {
			name = name + "By" + cases.Title(language.English).String(name)
		}
		js = JSON{
			"type": "pg_create_object_relationship",
			"args": JSON{
				"name":   name,
				"source": sourceName,
				"table":  relationship.From.Table,
				"using": JSON{
					"foreign_key_constraint_on": relationship.From.Columns,
				},
			},
		}
	} else if relationship.Type == "array" {
		name = pluralize.Plural(name)
		if slices.Contains(relationship.To.Columns, name) {
			name = name + "By" + cases.Title(language.English).String(relationship.To.Table.Name)
		}
		js = JSON{
			"type": "pg_create_array_relationship",
			"args": JSON{
				"name":   name,
				"source": sourceName,
				"table":  relationship.From.Table,
				"using": JSON{
					"foreign_key_constraint_on": JSON{
						"table":   relationship.To.Table,
						"columns": relationship.To.Columns,
					},
				},
			},
		}
	} else {
		return errors.New("invalid relationship type")
	}
	resp, err := h.sendRequest(js)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

type ExportedMetadata struct {
	Version int `json:"version"`
	Sources []struct {
		Name   string `json:"name"`
		Kind   string `json:"kind"`
		Tables []struct {
			Table struct {
				Name   string `json:"name"`
				Schema string `json:"schema"`
			} `json:"table"`
			ObjectRelationships []interface{} `json:"object_relationships"`
			ArrayRelationships  []interface{} `json:"array_relationships"`
		} `json:"tables"`
	} `json:"sources"`
}

func (h *HasuraService) ExportMetadata() (*ExportedMetadata, error) {
	js := JSON{
		"type": "export_metadata",
		"args": JSON{},
	}
	resp, err := h.sendRequest(js)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var metadata ExportedMetadata
	err = json.NewDecoder(resp.Body).Decode(&metadata)
	if err != nil {
		return nil, err
	}
	return &metadata, nil
}
