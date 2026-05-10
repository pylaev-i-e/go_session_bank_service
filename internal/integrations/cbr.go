package integrations

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/beevik/etree"
)

type CBRClient struct {
	Endpoint string
	Client   *http.Client
}

func NewCBRClient() *CBRClient {
	return &CBRClient{
		Endpoint: "https://www.cbr.ru/DailyInfoWebServ/DailyInfo.asmx",
		Client:   &http.Client{Timeout: 10 * time.Second},
	}
}

func (c *CBRClient) KeyRate(ctx context.Context) (float64, error) {
	payload := buildSOAPRequest()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Endpoint, bytes.NewBufferString(payload))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/soap+xml; charset=utf-8")
	req.Header.Set("SOAPAction", "http://web.cbr.ru/KeyRate")
	resp, err := c.Client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	rawBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, fmt.Errorf("failed to read cbr response: %w", err)
	}
	return parseXMLResponse(rawBody)
}

func buildSOAPRequest() string {
	fromDate := time.Now().AddDate(0, 0, -30).Format("2006-01-02")
	toDate := time.Now().Format("2006-01-02")
	return fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<soap12:Envelope xmlns:soap12="http://www.w3.org/2003/05/soap-envelope">
  <soap12:Body>
    <KeyRate xmlns="http://web.cbr.ru/">
      <fromDate>%s</fromDate>
      <ToDate>%s</ToDate>
    </KeyRate>
  </soap12:Body>
</soap12:Envelope>`, fromDate, toDate)
}

func parseXMLResponse(rawBody []byte) (float64, error) {
	doc := etree.NewDocument()
	if err := doc.ReadFromBytes(rawBody); err != nil {
		return 0, fmt.Errorf("failed to parse cbr xml: %w", err)
	}

	// Preferred path for KeyRate SOAP response.
	krElements := doc.FindElements("//diffgram/KeyRate/KR")
	if len(krElements) > 0 {
		rateElement := krElements[0].FindElement("./Rate")
		if rateElement == nil {
			return 0, errors.New("rate element not found")
		}
		v := strings.TrimSpace(strings.ReplaceAll(rateElement.Text(), ",", "."))
		rate, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return 0, fmt.Errorf("failed to parse cbr rate: %w", err)
		}
		return rate + 5, nil
	}

	// Fallback path for alternative SOAP shape.
	el := doc.FindElement("//KeyRateResult")
	if el == nil {
		return 0, errors.New("cbr rate not found")
	}
	v := strings.TrimSpace(strings.ReplaceAll(el.Text(), ",", "."))
	rate, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return 0, fmt.Errorf("failed to parse cbr rate: %w", err)
	}
	return rate, nil
}
