package alphavantage

import (
	"encoding/json"
	"io"
)

type Match struct {
	Symbol      string `json:"1. symbol"`
	Name        string `json:"2. name"`
	Type        string `json:"3. type"`
	Region      string `json:"4. region"`
	MarketOpen  string `json:"5. marketOpen"`
	MarketClose string `json:"6. marketClose"`
	Timezone    string `json:"7. timezone"`
	Currency    string `json:"8. currency"`
	MatchScore  string `json:"9. matchScore"`
}

type BestMatches struct {
	BestMatches []Match `json:"bestMatches"`
}

func (c *Client) TyckerSearch(keywords string) (*BestMatches, error) {
	url := c.baseURL + "?function=SYMBOL_SEARCH&keywords=" + keywords + "&apikey=" + c.apiKey
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	err = checkAPIError(body)
	if err != nil {
		return nil, err
	}
	matches := BestMatches{}
	err = json.Unmarshal(body, &matches)
	if err != nil {
		return nil, err
	}
	return &matches, nil
}

func (bm BestMatches) MarshalBinary() ([]byte, error) {
	return json.Marshal(bm)
}
