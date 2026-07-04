package file

import (
	"fmt"

	"github.com/proudynyu/request_store/utils"
)

type Methods string

const (
	GET    Methods = "GET"
	POST   Methods = "POST"
	PATCH  Methods = "PATCH"
	DELETE Methods = "DELETE"
)

type DbRequests struct {
	Id      string   `json:"id"`
	Title   string   `json:"title"`
	Method  Methods  `json:"method"`
	Url     string   `json:"url"`
	Params  []string `json:"params"`
	Headers []string `json:"headers"`
}

func NewRequest(title string) *DbRequests {
	id, err := utils.GenerateUUID()
	if err != nil {
		return nil
	}
	return &DbRequests{
		Title:  title,
		Id:     id,
		Method: GET,
	}
}

type DbCollection struct {
	Id		 string			`json:"id"`
	Title    string       `json:"title"`
	Requests []DbRequests `json:"requests"`
}

func (d *DbJson) NewCollection(title string) {
	id, err:= utils.GenerateUUID()
	if err != nil {
		return
	}
	collection := DbCollection{
		Id: id,
		Title:    title,
		Requests: nil,
	}

	d.Collections = append(d.Collections, collection)
}

func (d *DbCollection) AddRequest(title string) {
	r := d.Requests
	id, err := utils.GenerateUUID()
	if err != nil {
		return
	}
	newRequest := DbRequests{
		Id: id,
		Title: title,
		Method: GET,

	}
	d.Requests = append(r, newRequest)
}

func (d *DbCollection) UpdateRequest(id string, request DbRequests) {
	var reqIdx int = -1
	for idx, req := range d.Requests {
		if req.Id == id {
			reqIdx = idx
			break
		}
	}
	if reqIdx == -1 {
		return
	}
	d.Requests[reqIdx] = request
}

func (d *DbCollection) DeleteRequest(id string) {
	complete := make([]DbRequests, len(d.Requests))
	for _, v := range d.Requests {
		if v.Id == id {
			continue
		}
		complete = append(complete, v)
	}
	if len(complete) == len(d.Requests) {
		return
	}
	d.Requests = complete
}

type DbEnvironment struct {
	Title     string            `json:"title"`
	Variables map[string]string `json:"variables"`
}

type DbJson struct {
	Collections  []DbCollection  `json:"collections"`
	Environments []DbEnvironment `json:"environments"`
}

func (d DbJson) String() string {
	return fmt.Sprintf("collections: %v,\nenvironments: %v\n", d.Collections, d.Environments)
}
