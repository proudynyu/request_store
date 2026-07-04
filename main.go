package main

import (
	"fmt"
	"os"

	"github.com/proudynyu/request_store/file"
)

func main() {
	b, err := file.ReadJsonDb(file.BASE_FILE)
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}
	content, err := file.ParseJsonBytes(b)
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}
	content.NewCollection("teste collection")
	content.NewCollection("teste collection 2")
	content.Collections[0].AddRequest("teste request")

	req:=content.Collections[0].Requests[0]
	r := file.DbRequests{
		Id: req.Id,
		Title: req.Title,
		Method: file.POST,
		Url: "https://test.com",
		Headers: []string{
			"Content-type: application/json",
		},
		Params: req.Params,
	}
	content.Collections[0].Requests[0] = r


	err = file.SaveDb(file.BASE_FILE, content)
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}
	fmt.Println("New collection created at database")
	os.Exit(0)
}
