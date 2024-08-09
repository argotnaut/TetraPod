package core

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"pod/pod/core/models"
	"strings"
)

const API = "https://itunes.apple.com/search?"

func SearchPodcasts(terms map[string]string) models.SearchResponse {
	var paramString []string
	for k, v := range terms {
		paramString = append(paramString, url.QueryEscape(k)+"="+url.QueryEscape(v))
	}
	fmt.Println(API + strings.Join(paramString, "&"))
	req, err := http.NewRequest(http.MethodPost, API+strings.Join(paramString, "&"), nil)
	if err != nil {
		fmt.Printf("client: could not create request: %s\n", err.Error())
		os.Exit(1)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Printf("client: error making http request: %s\n", err)
		os.Exit(1)
	}
	resBody, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Printf("client: could not read response body: %s\n", err)
	}
	var searchResponse models.SearchResponse
	err = json.Unmarshal(resBody, &searchResponse)
	if err != nil {
		fmt.Printf("there was an error when unmarshalling the API response: %s\n", err)
	}
	return searchResponse
}
