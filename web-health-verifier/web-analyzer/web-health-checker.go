package web_analyzer

import (
	"fmt"
	"math/rand/v2"
	"net/http"
	"time"
)

type WebHealthChecker struct {
	urlToAnalyze string
	client       *http.Client
}

func NewWebHealthChecker(urlToAnalyze string) *WebHealthChecker {
	return &WebHealthChecker{
		urlToAnalyze: urlToAnalyze,
		client:       &http.Client{},
	}
}

func (whc *WebHealthChecker) ExecuteAnalysis(whcChannel chan string) {
	sleepTime := rand.IntN(6)

	var webStatusString string

	response, err := whc.client.Get(whc.urlToAnalyze)

	if err != nil {
		webStatusString = fmt.Sprintf("Page \"%v\" does not exist", whc.urlToAnalyze)
	} else {
		if response.StatusCode >= 200 && response.StatusCode < 300 {
			webStatusString = fmt.Sprintf("Page \"%v\" is up (%v)", whc.urlToAnalyze, response.Status)
		} else if response.StatusCode >= 300 && response.StatusCode < 400 {
			webStatusString = fmt.Sprintf("Request for page \"%v\" has been redirected (%v)", whc.urlToAnalyze, response.Status)
		} else if response.StatusCode >= 400 && response.StatusCode < 500 {
			webStatusString = fmt.Sprintf("Request for page \"%v\" has a problem (%v)", whc.urlToAnalyze, response.Status)
		} else {
			webStatusString = fmt.Sprintf("Page \"%v\" is down (%v)", whc.urlToAnalyze, response.Status)
		}
	}

	time.Sleep(time.Duration(sleepTime) * time.Second)
	whcChannel <- webStatusString
	// fmt.Println(webStatusString)
}
